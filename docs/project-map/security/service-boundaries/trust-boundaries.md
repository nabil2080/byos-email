# Service and Storage Trust Boundaries

## Browser and applications

Webmail handles decrypted message/draft text, mailbox key bytes, attachment CEKs, and plaintext before send. It uses generated WASM and worker helpers for crypto. Control Panel handles account, organization, mailbox, storage, and authentication requests but is not evidence that it receives private key bytes. Public-site and Support CRM have distinct trust roles. Browser compromise, malicious extensions, or unsafe frontend code can affect data available to that browser.

## APIs and workers

- **API:** Authenticates users, enforces route/object policy, returns wrapped key/public metadata, stores queue and attachment metadata, and prepares outbound work. It is not one uniform plaintext-blind service: handlers and downstream paths vary.
- **Admin API:** Privileged support/admin operations use separate authentication/capability logic and audit records. Dev mock auth is a source-configured branch; runtime mode is unknown.
- **Mail router:** Receives inbound MIME from bridge, selects recipient mailbox, calls crypto-worker, stores ciphertext through storage-worker, and persists metadata. The raw inbound message is present in this service.
- **Inbound bridge:** Accepts external SMTP bytes, invokes filtering/router. SMTP starts outside the encrypted stored-object layer.
- **Crypto worker:** Receives raw MIME plus public key for inbound message encryption; it has outbound delivery secret key material in its runtime configuration for outbound operations. Do not call it “keyless” without narrowing which key/path is meant.
- **Outbound worker:** Has outbound delivery private key material and opens delivery-scoped payloads/attachments to build plaintext SMTP MIME.
- **Storage worker:** Handles object bytes and routing assignment/capability checks, with provider access and a dedicated DB identity design. It is intended to persist encrypted objects; no broad inability-to-access-plaintext claim is made for all service paths.

## Data services and providers

PostgreSQL stores account and authorization metadata, wrapped key material, message metadata, object references, and queues. Redis contains selected session-link/queue/cache state. MinIO and external S3-compatible/Google Drive provider adapters store object bytes. Provider credentials are operational secrets; no values were read. TLS, network access, cloud IAM, and actual provider isolation depend on deployment configuration that was not inspected.

## Email boundaries

External inbound SMTP can deliver plaintext to the inbound bridge. Filtering and mail-router process message content before the encrypted object is written. Outbound SMTP requires plaintext MIME at the outbound worker/relay handoff. TLS may protect transport hops where configured, but it does not change the message-level service plaintext boundary.

## Internal identity

The repository configures internal shared keys and signed storage capabilities. Storage-worker capability claims include issuer, audience, operation, mailbox, target key/prefix, expiry and JTI. The worker also uses its own database login design. Current signing-key distribution, replay behavior across replicas, database identity, and deployed network ACLs are not established by reading source alone; consult C6.9.7 reports and the [infrastructure map](../../infrastructure/infrastructure.md).

