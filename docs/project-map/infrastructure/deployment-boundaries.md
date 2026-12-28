# Deployment Boundaries and Production Readiness

## Deployment material present

The repository contains Dockerfiles for APIs, workers, and frontend apps; `infra/docker-compose.yml`; a disposable-test override; `apps/public-site/wrangler.toml`; public-site `_headers`/`_redirects`; and operational/migration runbooks. This is deployment material, not proof that a production deployment pipeline or target is operational.

`apps/public-site/wrangler.toml` identifies a Pages-style output directory and compatibility date; the public app also has static `_headers` and `_redirects` files. No account, project binding, credentials, or deployed site was inspected. No production Compose overlay, Kubernetes manifests, Terraform root, or centralized monitoring stack was established by the inspected infrastructure file list. Other infrastructure outside those paths may exist and is not inferred here.

## Local versus production

The main Compose file is development-oriented: it publishes local ports, configures local service discovery, defines a mail profile with Mailpit as the default relay target, and contains development defaults. The same source references external SMTP/SMS/backup choices and secret files, but those references do not configure a production environment by themselves. Several container images use mutable `latest` tags. The disposable-test override remaps ports and names and refers to an external test volume; it is not a production deployment description.

The service code and config include production/development branches and fail-closed startup checks, but production IAM, DNS/MX, TLS, cloud databases/storage, secret injection, service network policy, monitoring/alerting, retention, restore rehearsal, and deployment/rollback automation are not proven by local Compose. See [`deployment/deployment.md`](../deployment/deployment.md) and `docs/runbooks/deployment_and_migration.md` for the wider readiness context.

## Evidence boundary

Historical deployment/runtime reports are linked in [service inventory](service-inventory.md) and the deployment map. No deployment, rollback, cloud login, external credential access, compose startup, or production readiness exercise was performed here. Actual hosting, external provider state, DNS, and production operations remain outside repository-only inspection.
