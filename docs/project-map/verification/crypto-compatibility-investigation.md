# X-Wing Inbound Message Compatibility Investigation

## Scope and classification

**Classification: incompatible for the inbound path that supplies `mailbox_xwing_pk`.** Static source tracing shows that the mail router supplies this key to the crypto worker, which wraps the ordinary stored-message content key using X-Wing. Message retrieval returns the wrapped bytes as an ordinary message body, and Webmail's ordinary body opener calls the X25519 HPKE opener. The Webmail X-Wing JSON opener is selected only for a separate stored-envelope field.

The code path is conditional on a mailbox record having a non-empty `mailbox_xwing_pk`. Source shows that this field is selected by the router and is updated during mailbox activation. No persistent database was queried, so this report does not claim that any particular current mailbox record takes that branch. This is a compatibility finding, not a vulnerability classification. No crypto code was changed.

## Data flow traced

1. The router reads `mailbox_xwing_pk` with mailbox routing data and includes its base64 form in the crypto-worker request when non-empty. `services/mail-router/main.go:949-958,1004-1021,732-743`.
2. `packages/crypto-core/src/lib.rs:812-829` selects `encrypt_message_xwing` when that field exists and sets `wrapped_key_algorithm` to `HPKE-XWing-AES256GCM-v1`. The X-Wing wrapper is produced by `xwing_hpke::seal` at `:693-702`.
3. The router persists the returned wrapped key, algorithm, ciphertext object reference, and encryption metadata in `message_metadata` (`services/mail-router/main.go:632`; response type at `:152-158`).
4. The API reads and allowlists the X-Wing algorithm at `services/api/messages.go:598-614`. It returns `xwing_envelope_json` only when the algorithm is X-Wing **and** the database `content_key_hpke_wrapped` value is empty (`:648-655`). For the normal X-Wing worker output, that wrapped value is non-empty, so the API returns it through the ordinary `content_key_hpke_wrapped` field.
5. Webmail's ordinary message path calls `decryptMessageEnvelope` (`apps/webmail/src/App.tsx:5600-5640`). That function calls `wasm_hpke_open` with the mailbox X25519 key (`apps/webmail/src/message_crypto.ts:230-255`; WASM binding in `packages/crypto-core/src/lib.rs:2488-2499`).
6. A separate branch calls `decryptPathAEnvelope` only when `xwing_envelope_json` is present (`apps/webmail/src/App.tsx:5573-5593`). This does not dispatch the ordinary `content_key_hpke_wrapped` binary X-Wing format to an X-Wing opener.

## Raw source evidence

Command: `Get-Content services/mail-router/main.go` (lines 732-755)

```text
func (a *App) encryptMessage(ctx context.Context, route mailboxRoute, messageSeq int64, storageObjectID string, rawMessage []byte) (cryptoEncryptResponse, error) {
	payload := cryptoEncryptRequest{
		MailboxID:        route.MailboxID,
		MessageSeq:       messageSeq,
		MailboxPublicKey: base64.StdEncoding.EncodeToString(route.MailboxPK),
		Plaintext:        base64.StdEncoding.EncodeToString(rawMessage),
		StorageObjectID:  storageObjectID,
		MailboxSKVersion: route.MailboxSKVersion,
	}
	if len(route.MailboxXWingPK) > 0 {
		payload.MailboxXWingPublicKey = base64.StdEncoding.EncodeToString(route.MailboxXWingPK)
	}
	var resp cryptoEncryptResponse
	var cryptoHeaders map[string]string
	if a.cfg.CryptoInternalKey != "" {
		cryptoHeaders = map[string]string{"X-Internal-Key": a.cfg.CryptoInternalKey}
	}
	if err := postJSON(ctx, a.httpClient, a.cfg.CryptoWorkerURL+"/v1/encrypt", payload, &resp, cryptoHeaders); err != nil {
		return cryptoEncryptResponse{}, fmt.Errorf("crypto-worker encrypt: %w", err)
	}
	if resp.Ciphertext == "" || resp.ContentKeyHPKEWrapped == "" || resp.EncryptionIV == "" || resp.BundleHash == "" {
		return cryptoEncryptResponse{}, fmt.Errorf("crypto-worker returned incomplete bundle")
	}
	return resp, nil
}
```

Command: `Get-Content packages/crypto-core/src/lib.rs` (lines 812-829)

```text
    let (content_key_hpke_wrapped, ciphertext, iv, aad, algorithm) =
        match request.mailbox_xwing_public_key.as_deref() {
            Some(key_b64) if !key_b64.is_empty() => {
                let xwing_pk = decode_xwing_public_key(key_b64)?;
                let (wrapped, ct, iv, aad) =
                    encrypt_message_xwing(&xwing_pk, &mailbox_id, request.message_seq, &request.storage_object_id, &plaintext)
                        .map_err(|e| EncryptError::Internal(e.to_string()))?;
                (wrapped, ct, iv, aad, "HPKE-XWing-AES256GCM-v1")
            }
            _ => {
                let mailbox_public_key =
                    decode_fixed_32_for_payload(&request.mailbox_public_key, "mailbox_public_key")?;
                let (content_key, ct, iv, aad) =
                    encrypt_message(&mailbox_id, request.message_seq, &plaintext)
                        .map_err(|e| EncryptError::Internal(e.to_string()))?;
                let wrapped = hpke_seal(&mailbox_public_key, &content_key, &aad)
                    .map_err(|e| EncryptError::Internal(e.to_string()))?;
                (wrapped, ct, iv, aad, "HPKE-X25519-AES256GCM-v1")
            }
        };
```

Command: `Get-Content services/api/messages.go` (lines 612-614 and 648-664)

```text
	if wrappedKeyAlg != "HPKE-XWing-AES256GCM-v1" && wrappedKeyAlg != "HPKE-X25519-AES256GCM-v1" && wrappedKeyAlg != "byos-draft-v1" && wrappedKeyAlg != "byos-imported-v1" {
		return nil, &messageBodyLoadError{status: http.StatusInternalServerError, msg: `{"error":"unknown_wrapped_key_algorithm"}`, err: fmt.Errorf("unknown wrapped_key_algorithm: %s", wrappedKeyAlg)}
	}
...
	if wrappedKeyAlg == "HPKE-XWing-AES256GCM-v1" && len(wrapped) == 0 {
		return &MessageBodyResponse{
			XWingEnvelopeJSON: string(rawBody),
			AADVersion:        aadVersion,
			EncryptionVersion: encryptionVersion,
			MessageSeq:        messageSeq,
		}, nil
	}

	return &MessageBodyResponse{
		EncryptedBody:         base64.StdEncoding.EncodeToString(rawBody),
		ContentKeyHPKEWrapped: base64.StdEncoding.EncodeToString(wrapped),
```

Command: `Get-Content apps/webmail/src/message_crypto.ts` (lines 240-255)

```text
  const aad: string = wasm.wasm_canonical_aad(
    mailboxIdHex(mailboxId),
    BigInt(input.message_seq),
    input.encryption_version
  );
  const contentKeyHex: string = wasm.wasm_hpke_open(
    bytesToHex(mailboxKey),
    bytesToHex(base64ToBytes(input.content_key_hpke_wrapped)),
    aad
  );
  const plaintextHex: string = wasm.wasm_aes_gcm_decrypt(
    contentKeyHex,
    bytesToHex(base64ToBytes(input.encrypted_body)),
    aad
  );
```

## Historical and test evidence

- `packages/crypto-core/src/lib.rs` contains a dedicated `decrypt_message_xwing` helper, and the Rust crypto test files contain X-Wing unit/worker-dispatch coverage. That proves the crypto library has an X-Wing operation; it does not prove that the Webmail ordinary stored-message route dispatches to it.
- `apps/webmail/src/path_a_read.test.ts` covers the separate `decryptPathAEnvelope` JSON path. `apps/webmail/src/attachment_crypto.test.ts` includes attachment-level X-Wing flows. Neither, from the current source trace, establishes compatibility of an ordinary inbound message whose `message_metadata.wrapped_key_algorithm` is `HPKE-XWing-AES256GCM-v1` and whose wrapped key is non-empty.
- `apps/webmail/src/historical_crypto_roundtrip.ts` is a database-backed manual script that uses a separate JSON X-Wing envelope shape and directly accesses a database. It was not run.
- Historical `packages/crypto-core/test_output.txt` is not treated as current execution evidence.

## Verification state and limitations

No runtime compatibility test was executed. The host inspection found `cargo` unavailable on PATH, and no existing database or service was accessed. Exact next steps for a safe functional reproduction:

1. Provide or install the Rust toolchain through the approved local workflow; do not start or connect to the existing BYOS database.
2. Add no production data: use the existing isolated unit-test boundary or an explicitly disposable synthetic fixture only.
3. Build a synthetic X-Wing mailbox keypair and produce the ordinary `encrypt_payload` result with `mailbox_xwing_public_key` set.
4. Pass that result through the current message-body response mapping and Webmail ordinary `decryptMessageEnvelope` call using the matching X25519 key path, recording the exact rejection or successful plaintext.
5. Separately run the existing X-Wing primitive and Path A tests to distinguish primitive coverage from stored-message integration coverage.

The static mismatch is enough to establish the incompatible boundary in the current source path; actual persisted mailbox state and a fresh end-to-end reproduction remain untested. No remediation is included in this audit.
