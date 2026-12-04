#[cfg(target_arch = "wasm32")]
fn main() {}

#[cfg(not(target_arch = "wasm32"))]
fn main() {
    imp::main();
}

#[cfg(not(target_arch = "wasm32"))]
mod imp {
use axum::{
    extract::{Request, State},
    http::StatusCode,
    middleware::{self, Next},
    response::Response,
    routing::{get, post},
    Json, Router,
};
use base64::{engine::general_purpose::STANDARD as BASE64, Engine as _};
use byos_crypto_core::{
    canonical_bundle_hash, encrypt_message, encrypt_outbound, hpke_seal, AAD_VERSION, ENCRYPTION_VERSION,
};
use serde::{Deserialize, Serialize};
use std::{env, net::SocketAddr};
use subtle::ConstantTimeEq;
use uuid::Uuid;

#[derive(Clone)]
struct AppState {
    internal_key: String,
    outbound_sk: [u8; 32],
}

#[derive(Deserialize)]
struct EncryptRequest {
    mailbox_id: String,
    message_seq: u64,
    mailbox_public_key: String,
    plaintext: String,
    storage_object_id: String,
    mailbox_sk_version: u32,
}

#[derive(Serialize)]
struct EncryptResponse {
    ciphertext: String,
    content_key_hpke_wrapped: String,
    encryption_iv: String,
    bundle_hash: String,
    encryption_version: u32,
    aad_version: u8,
}


#[derive(Deserialize)]
struct EncryptOutboundRequest {
    outbound_delivery_pk: String,
    mailbox_id: String,
    outbox_seq: u64,
    plaintext: String,
}

#[derive(Serialize)]
struct EncryptOutboundResponse {
    encrypted_message: String,
    send_token_hpke_wrapped: String,
    encryption_iv: String,
    encryption_version: u32,
    aad_version: u8,
}

#[derive(Serialize)]
struct HealthResponse {
    status: &'static str,
    service: &'static str,
    implementation: &'static str,
}

#[derive(Deserialize)]
struct DecryptOutboundRequest {
    send_token_wrapped: String,
    mailbox_id: String,
    message_seq: u64,
    ciphertext: String,
}

#[derive(Serialize)]
struct DecryptOutboundResponse {
    plaintext: String,
}

type ApiResult<T> = Result<Json<T>, (StatusCode, String)>;

fn load_internal_key_from_env() -> Result<String, String> {
    if let Ok(val) = env::var("CRYPTO_WORKER_INTERNAL_KEY") {
        let trimmed = val.trim().to_owned();
        if !trimmed.is_empty() {
            return Ok(trimmed);
        }
    }
    let path = env::var("CRYPTO_WORKER_INTERNAL_KEY_FILE")
        .ok()
        .map(|s| s.trim().to_owned())
        .filter(|s| !s.is_empty())
        .unwrap_or_else(|| "/run/secrets/crypto_worker_internal_key".to_owned());
    let content = std::fs::read_to_string(&path).map_err(|e| {
        format!("CRYPTO_WORKER_INTERNAL_KEY_FILE ({path}) could not be read: {e}")
    })?;
    let trimmed = content.trim().to_owned();
    if trimmed.is_empty() {
        return Err(format!("CRYPTO_WORKER_INTERNAL_KEY_FILE ({path}) is empty"));
    }
    Ok(trimmed)
}

fn load_outbound_sk_from_env() -> Result<[u8; 32], String> {
    let sk_b64 = if let Ok(path) = env::var("OUTBOUND_DELIVERY_SK_FILE") {
        std::fs::read_to_string(&path)
            .map_err(|e| format!("OUTBOUND_DELIVERY_SK_FILE ({path}) could not be read: {e}"))?
    } else if let Ok(p) = env::var("OUTBOUND_DELIVERY_SK") {
        p
    } else {
        std::fs::read_to_string("/run/secrets/outbound_delivery_sk")
            .map_err(|e| format!("/run/secrets/outbound_delivery_sk could not be read: {e}"))?
    };
    let sk_b64 = sk_b64.trim();
    if sk_b64.is_empty() {
        return Err("OUTBOUND_DELIVERY_SK is empty".to_owned());
    }
    let sk = decode_fixed_32(sk_b64, "outbound_delivery_sk").map_err(|(_, msg)| msg)?;
    if sk == [0u8; 32] {
        return Err("OUTBOUND_DELIVERY_SK must not be all-zero".to_owned());
    }
    Ok(sk)
}

fn build_router(state: AppState) -> Router {
    let protected = Router::new()
        .route("/v1/encrypt", post(encrypt))
        .route("/v1/encrypt-outbound", post(encrypt_outbound_handler))
        .route("/v1/outbound/decrypt", post(decrypt_outbound_handler))
        .route_layer(middleware::from_fn_with_state(
            state.clone(),
            require_internal_key,
        ));

    Router::new()
        .route("/health", get(health))
        .merge(protected)
        .with_state(state)
}

async fn require_internal_key(
    State(state): State<AppState>,
    req: Request,
    next: Next,
) -> Result<Response, (StatusCode, String)> {
    if state.internal_key.is_empty() {
        return Err((
            StatusCode::INTERNAL_SERVER_ERROR,
            "CRYPTO_WORKER_INTERNAL_KEY_FILE not configured or empty".to_owned(),
        ));
    }
    let provided = req
        .headers()
        .get("x-internal-key")
        .and_then(|v| v.to_str().ok())
        .unwrap_or("");
    if provided.as_bytes().ct_eq(state.internal_key.as_bytes()).unwrap_u8() == 0 {
        return Err((StatusCode::UNAUTHORIZED, "invalid internal key".to_owned()));
    }
    Ok(next.run(req).await)
}

#[tokio::main]
pub(crate) async fn main() {
    let internal_key = load_internal_key_from_env()
        .expect("crypto-worker startup failed: internal key required");
    let outbound_sk = load_outbound_sk_from_env()
        .expect("crypto-worker startup failed: outbound delivery secret key required");
    let state = AppState {
        internal_key,
        outbound_sk,
    };

    let port = env::var("CRYPTO_WORKER_PORT").unwrap_or_else(|_| "8084".to_owned());
    let addr: SocketAddr = format!("0.0.0.0:{port}")
        .parse()
        .expect("CRYPTO_WORKER_PORT must be a valid TCP port");

    let app = build_router(state);

    println!("BYOS crypto worker using Rust crypto core on {addr}");
    let listener = tokio::net::TcpListener::bind(addr)
        .await
        .expect("bind crypto worker");
    axum::serve(listener, app)
        .await
        .expect("serve crypto worker");
}

async fn health(State(_state): State<AppState>) -> Json<HealthResponse> {
    Json(HealthResponse {
        status: "healthy",
        service: "crypto-worker",
        implementation: "byos-crypto-core-native",
    })
}

async fn encrypt(
    State(_state): State<AppState>,
    Json(request): Json<EncryptRequest>,
) -> ApiResult<EncryptResponse> {
    let mailbox_id = parse_mailbox_id(&request.mailbox_id)?;
    let mailbox_public_key = decode_fixed_32(&request.mailbox_public_key, "mailbox_public_key")?;
    let plaintext = decode(&request.plaintext, "plaintext")?;

    if request.storage_object_id.is_empty() {
        return Err((
            StatusCode::BAD_REQUEST,
            "storage_object_id is required".to_owned(),
        ));
    }

    let (content_key, ciphertext, iv, aad) =
        encrypt_message(&mailbox_id, request.message_seq, &plaintext).map_err(crypto_error)?;
    let content_key_hpke_wrapped =
        hpke_seal(&mailbox_public_key, &content_key, &aad).map_err(crypto_error)?;
    let bundle_hash = canonical_bundle_hash(
        request.storage_object_id.as_bytes(),
        &ciphertext,
        &content_key_hpke_wrapped,
        ENCRYPTION_VERSION,
        request.mailbox_sk_version,
        &iv,
        AAD_VERSION,
    );

    Ok(Json(EncryptResponse {
        ciphertext: BASE64.encode(ciphertext),
        content_key_hpke_wrapped: BASE64.encode(content_key_hpke_wrapped),
        encryption_iv: BASE64.encode(iv),
        bundle_hash: BASE64.encode(bundle_hash),
        encryption_version: ENCRYPTION_VERSION,
        aad_version: AAD_VERSION,
    }))
}


async fn encrypt_outbound_handler(
    State(_state): State<AppState>,
    Json(request): Json<EncryptOutboundRequest>,
) -> ApiResult<EncryptOutboundResponse> {
    let pk = decode_fixed_32(&request.outbound_delivery_pk, "outbound_delivery_pk")?;
    let mailbox_id = parse_mailbox_id(&request.mailbox_id)?;
    let plaintext = decode(&request.plaintext, "plaintext")?;

    let (ciphertext, send_token_wrapped, iv, _aad, _content_key) =
        encrypt_outbound(&pk, &mailbox_id, request.outbox_seq, &plaintext).map_err(crypto_error)?;

    Ok(Json(EncryptOutboundResponse {
        encrypted_message: BASE64.encode(ciphertext),
        send_token_hpke_wrapped: BASE64.encode(send_token_wrapped),
        encryption_iv: BASE64.encode(iv),
        encryption_version: ENCRYPTION_VERSION,
        aad_version: AAD_VERSION,
    }))
}



async fn decrypt_outbound_handler(
    State(state): State<AppState>,
    Json(request): Json<DecryptOutboundRequest>,
) -> ApiResult<DecryptOutboundResponse> {
    let sk = state.outbound_sk;
    if sk == [0u8; 32] {
        return Err((StatusCode::INTERNAL_SERVER_ERROR, "OUTBOUND_DELIVERY_SK not set".to_owned()));
    }
    let mailbox_id = parse_mailbox_id(&request.mailbox_id)?;
    let send_token_wrapped = decode(&request.send_token_wrapped, "send_token_wrapped")?;
    let ciphertext = decode(&request.ciphertext, "ciphertext")?;

    let plaintext = byos_crypto_core::decrypt_outbound(&sk, &send_token_wrapped, &mailbox_id, request.message_seq, &ciphertext).map_err(crypto_error)?;

    Ok(Json(DecryptOutboundResponse {
        plaintext: BASE64.encode(plaintext),
    }))
}

fn parse_mailbox_id(value: &str) -> Result<[u8; 16], (StatusCode, String)> {
    Uuid::parse_str(value).map(Uuid::into_bytes).map_err(|_| {
        (
            StatusCode::BAD_REQUEST,
            "mailbox_id must be a UUID".to_owned(),
        )
    })
}

fn decode(value: &str, field: &str) -> Result<Vec<u8>, (StatusCode, String)> {
    BASE64
        .decode(value)
        .map_err(|_| (StatusCode::BAD_REQUEST, format!("{field} must be base64")))
}

fn decode_fixed_32(value: &str, field: &str) -> Result<[u8; 32], (StatusCode, String)> {
    let bytes = decode(value, field)?;
    bytes.try_into().map_err(|_| {
        (
            StatusCode::BAD_REQUEST,
            format!("{field} must decode to 32 bytes"),
        )
    })
}

fn crypto_error(error: byos_crypto_core::CryptoError) -> (StatusCode, String) {
    (StatusCode::INTERNAL_SERVER_ERROR, error.to_string())
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::io::{Read, Write};
    use std::net::TcpStream;

    async fn send_http_request(
        addr: SocketAddr,
        method: &str,
        path: &str,
        internal_key: Option<&str>,
        body: &str,
    ) -> (u16, String) {
        let method = method.to_owned();
        let path = path.to_owned();
        let internal_key = internal_key.map(str::to_owned);
        let body = body.to_owned();
        tokio::task::spawn_blocking(move || {
            let mut stream = TcpStream::connect(addr).expect("connect test server");
            let mut req = format!(
                "{method} {path} HTTP/1.1\r\nHost: 127.0.0.1\r\nContent-Type: application/json\r\nContent-Length: {}\r\nConnection: close\r\n",
                body.len()
            );
            if let Some(k) = internal_key {
                req.push_str(&format!("X-Internal-Key: {k}\r\n"));
            }
            req.push_str("\r\n");
            req.push_str(&body);
            stream.write_all(req.as_bytes()).expect("write request");

            let mut resp_bytes = Vec::new();
            stream.read_to_end(&mut resp_bytes).expect("read response");
            let resp_str = String::from_utf8_lossy(&resp_bytes).to_string();
            let status = resp_str
                .lines()
                .next()
                .and_then(|l| l.split_whitespace().nth(1))
                .and_then(|c| c.parse::<u16>().ok())
                .unwrap_or(0);
            (status, resp_str)
        })
        .await
        .expect("blocking http request")
    }

    #[tokio::test]
    async fn c697_crypto_worker_internal_auth_enforced_on_all_sensitive_routes() {
        let state = AppState {
            internal_key: "c697-super-secret-internal-key".to_owned(),
            outbound_sk: [7u8; 32],
        };
        let listener = tokio::net::TcpListener::bind("127.0.0.1:0")
            .await
            .expect("bind ephemeral port");
        let addr = listener.local_addr().expect("local_addr");
        let app = build_router(state);
        let server = tokio::spawn(async move {
            axum::serve(listener, app).await.expect("serve test app");
        });

        let (status, _) = send_http_request(addr, "GET", "/health", None, "").await;
        assert_eq!(status, 200, "/health must stay 200");

        for route in ["/v1/encrypt", "/v1/encrypt-outbound", "/v1/outbound/decrypt"] {
            let (status_missing, _) = send_http_request(addr, "POST", route, None, "{}").await;
            assert_eq!(status_missing, 401, "{route} without key must return 401");

            let (status_wrong, _) =
                send_http_request(addr, "POST", route, Some("wrong-key"), "{}").await;
            assert_eq!(status_wrong, 401, "{route} with wrong key must return 401");

            let (status_valid, _) = send_http_request(
                addr,
                "POST",
                route,
                Some("c697-super-secret-internal-key"),
                "{}",
            )
            .await;
            assert_ne!(
                status_valid, 401,
                "{route} with valid key must pass auth middleware"
            );
        }

        server.abort();
    }

    #[test]
    fn c697_crypto_worker_missing_keys_fail_closed() {
        env::remove_var("CRYPTO_WORKER_INTERNAL_KEY");
        env::set_var("CRYPTO_WORKER_INTERNAL_KEY_FILE", "/nonexistent/c697/key");
        assert!(load_internal_key_from_env().is_err());

        env::remove_var("OUTBOUND_DELIVERY_SK");
        env::set_var("OUTBOUND_DELIVERY_SK_FILE", "/nonexistent/c697/sk");
        assert!(load_outbound_sk_from_env().is_err());

        env::remove_var("OUTBOUND_DELIVERY_SK_FILE");
        env::set_var("OUTBOUND_DELIVERY_SK", BASE64.encode([0u8; 32]));
        assert!(load_outbound_sk_from_env().is_err());
        env::remove_var("OUTBOUND_DELIVERY_SK");
    }
}
}
