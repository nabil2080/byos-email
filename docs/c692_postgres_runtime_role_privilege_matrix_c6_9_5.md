# C6.9.5 PostgreSQL Runtime Role & Effective Privilege Matrix

## 1. PostgreSQL Role Architecture

| Database Role | Superuser | CreateRole | CreateDB | BypassRLS | Login | Purpose |
|---|---|---|---|---|---|---|
| `byos` | `t` | `t` | `t` | `t` | `t` | Bootstrap/Admin & `byos-migrate` schema owner (must NOT be used by normal API runtime). |
| `role_api_runtime` | `f` | `f` | `f` | `f` | `f` (`NOLOGIN PASSWORD NULL` at Gate A; `LOGIN` enabled at Gate B) | **C6.9.5 least-privilege `services/api` runtime role** (`NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS`). |
| `role_support_agent` | `f` | `f` | `f` | `f` | `t` | `services/admin-api` support/CRM role (column-scoped read on non-secret metadata + audit/queue reconciliation). |
| `outbound_worker` | `f` | `f` | `f` | `f` | `f` | NOLOGIN group role for `services/outbound-worker`. |
| `outbound_worker_login` | `f` | `f` | `f` | `f` | `t` | Login member of `outbound_worker`. |

---

## 2. `storage_connections` Effective ACL Matrix (Before vs. After Migration `076`)

### Root Cause in Migration `030` (`infra/postgres/migrations/030_support_crm.sql:45-46`)
```sql
GRANT SELECT ON storage_connections TO role_support_agent;
REVOKE SELECT (credentials_enc) ON storage_connections FROM role_support_agent;
```
In PostgreSQL, a column-level `REVOKE` does **not** cancel a table-level `GRANT SELECT`. As a result, `role_support_agent` retained `SELECT` on **all** 18 columns of `storage_connections`, including `credentials_enc` and `config` (`{"ciphertext": ...}`).

### Effective Privileges After Migration `076` (`076_c695_storage_acl_and_api_runtime_role.sql`)

| Database Role | Table `SELECT` | `credentials_enc` | `config` | Safe Metadata Columns (`id`, `org_id`, `mailbox_id`, `provider`, `bucket_name`, `status`, ...) | `INSERT` | `UPDATE` | `DELETE` | Purpose |
|---|---|---|---|---|---|---|---|---|
| `PUBLIC` | `f` | `f` | `f` | `f` | `f` | `f` | `f` | Defense-in-depth default deny. |
| `role_support_agent` | `f` | `f` | `f` | `t` (16 explicit columns) | `f` | `f` | `f` | Support CRM metadata visibility without secrets/ciphertext. |
| `outbound_worker` / `outbound_worker_login` | `f` | `f` | `f` | `f` | `f` | `f` | `f` | Explicitly revoked in Migrations `002`/`003`. |
| `role_api_runtime` | `t` | `t` | `t` | `t` | `t` | `t` | `t` | Core API storage connection CRUD & encrypted config handling. |
| `byos` | `t` (owner/super) | `t` | `t` | `t` | `t` | `t` | `t` | Migration & DBA role only. |

Verified on `byos_disposable_c692z` via `has_column_privilege(...)`:
```text
 id_sel | prov_sel | cred_sel | cfg_sel 
--------+----------+----------+---------
 t      | t        | f        | f
```

---

## 3. `role_api_runtime` Scope & Denied Privileges

- **Granted:**
  - `CONNECT` on current database
  - `USAGE` on `schema public` (`CREATE` on `schema public` explicitly revoked)
  - `SELECT, INSERT, UPDATE, DELETE` on application tables in `schema public` (and `ALTER DEFAULT PRIVILEGES`)
  - `USAGE, SELECT` on sequences in `schema public`
- **Explicitly Revoked / Denied:**
  - DDL (`CREATE TABLE`, `ALTER TABLE`, `DROP TABLE`, etc.)
  - `schema_migrations` (`REVOKE ALL`)
  - `support_audit_logs` (`REVOKE ALL`)
  - `outbound_delivery_operator_audit` (`REVOKE ALL`)
  - `delivery_operator_idempotency` (`REVOKE ALL`)
  - `rolsuper`, `rolcreaterole`, `rolcreatedb`, `rolreplication`, `rolbypassrls` (all `false`)
