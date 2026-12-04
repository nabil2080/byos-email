-- Migration 076: C6.9.5 Storage Connections ACL Fix & Least-Privilege API Runtime Role
--
-- 1. Fixes Migration 030 (030_support_crm.sql lines 45-46) where a table-level
--    GRANT SELECT ON storage_connections TO role_support_agent defeated
--    REVOKE SELECT (credentials_enc) ON storage_connections FROM role_support_agent.
--    Replaces it with explicit non-sensitive column-level SELECT grants
--    (excluding credentials_enc and config).
--
-- 2. Creates non-superuser role_api_runtime (NOLOGIN PASSWORD NULL,
--    NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS) with
--    least-privilege DML/sequence grants for services/api, explicitly excluding
--    schema_migrations, support_audit_logs, and DDL (REVOKE CREATE ON SCHEMA public).

-- Part 1: Fix storage_connections privileges for role_support_agent and PUBLIC
REVOKE ALL ON TABLE public.storage_connections FROM PUBLIC;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'role_support_agent') THEN
        REVOKE ALL ON TABLE public.storage_connections FROM role_support_agent;
        GRANT SELECT (
            id,
            org_id,
            mailbox_id,
            provider,
            provider_type,
            bucket_name,
            endpoint,
            region,
            encrypted,
            is_active,
            status,
            used_bytes,
            last_checked,
            error_message,
            created_at,
            updated_at
        ) ON TABLE public.storage_connections TO role_support_agent;
    END IF;
END $$;

-- Part 2: Create non-superuser API runtime role (NOLOGIN PASSWORD NULL; login/secret enabled separately at Gate B)
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'role_api_runtime') THEN
        CREATE ROLE role_api_runtime WITH
            NOLOGIN
            NOSUPERUSER
            NOCREATEDB
            NOCREATEROLE
            NOREPLICATION
            NOBYPASSRLS
            PASSWORD NULL;
    ELSE
        ALTER ROLE role_api_runtime WITH
            NOLOGIN
            NOSUPERUSER
            NOCREATEDB
            NOCREATEROLE
            NOREPLICATION
            NOBYPASSRLS
            PASSWORD NULL;
    END IF;
END $$;

DO $$
BEGIN
    EXECUTE format('GRANT CONNECT ON DATABASE %I TO role_api_runtime', current_database());
END $$;

REVOKE CREATE ON SCHEMA public FROM role_api_runtime;
GRANT USAGE ON SCHEMA public TO role_api_runtime;

GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO role_api_runtime;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO role_api_runtime;

ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO role_api_runtime;
ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT USAGE, SELECT ON SEQUENCES TO role_api_runtime;

-- Explicitly exclude migration history and admin/support-only audit/idempotency tables
DO $$
BEGIN
    IF to_regclass('public.schema_migrations') IS NOT NULL THEN
        REVOKE ALL ON TABLE public.schema_migrations FROM role_api_runtime;
    END IF;
    IF to_regclass('public.support_audit_logs') IS NOT NULL THEN
        REVOKE ALL ON TABLE public.support_audit_logs FROM role_api_runtime;
    END IF;
    IF to_regclass('public.outbound_delivery_operator_audit') IS NOT NULL THEN
        REVOKE ALL ON TABLE public.outbound_delivery_operator_audit FROM role_api_runtime;
    END IF;
    IF to_regclass('public.delivery_operator_idempotency') IS NOT NULL THEN
        REVOKE ALL ON TABLE public.delivery_operator_idempotency FROM role_api_runtime;
    END IF;
END $$;
