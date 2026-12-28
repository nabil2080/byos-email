# Mailbox Ownership

## Owner identity and organization membership

Mailbox rows retain both `org_id` and `user_id`. The organization owns business-level domain, billing, membership, and administrative relationships. Current API mailbox creation accepts only `mode=private` and requires client-supplied mailbox public and wrapped key fields (`services/api/mailboxes.go:232-276`). Invitation claiming activates an individual mailbox and stores the claimed key material (`services/api/invitations.go:475-561`). API auth responses include mailbox wrapped-key fields for authenticated account flows (`services/api/auth.go:754-783,835-886`).

This is a private mailbox direction in current handlers, but the repository retains org-managed compatibility branches, historical migration fields, fallback defaults, and recovery code. “Private” therefore describes the current supported create mode; it is not proof that every historical mailbox row, query, or deployed database has completed the transition.

## Public key directory

`services/api/keys.go:30-149` requires an authenticated user and returns mailbox X-Wing and Ed25519 public keys for eligible directory entries, with status and epoch metadata. The directory endpoint does not return private keys. The source does not establish a user-verifiable, out-of-band trust ceremony for those public keys; transport and API integrity remain in the trust model.

## Access versus cryptographic control

Organization administrators may have business access and can administer some mailboxes/routes, while private mailbox cryptographic access depends on having the relevant client-unwrapped private key. These are different controls. Source-level authorization to see a mailbox record does not demonstrate ability to decrypt its content, and possession of key material does not bypass API object authorization.

## Owner questions

- Are all active mailbox rows expected to have `mode='private'` and non-null user owner/key material?
- Is a user password/passphrase-wrapped key the canonical persistent unlock representation, or should root-secret wrapping remain canonical?
- What is the supported multi-device key transfer/enrollment story?
- What user-visible recovery promise applies if the user loses both password access and all unlocked/device-held key material?
- How should legacy org-managed rows, if any remain in a deployment, be handled without destructive cleanup?

The migration and residual-reference inventory is in [historical/open findings](../historical-and-open-findings.md).

