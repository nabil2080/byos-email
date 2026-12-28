-- C6.9.7.13: storage-worker routing identity.
-- This group role intentionally cannot log in. Provision a dedicated login
-- principal outside this migration, grant it membership in role_storage_worker,
-- and provide its DSN through the storage-worker database URL secret.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'role_storage_worker') THEN
        CREATE ROLE role_storage_worker WITH
            NOLOGIN
            NOSUPERUSER
            NOCREATEDB
            NOCREATEROLE
            NOREPLICATION
            NOBYPASSRLS
            NOINHERIT
            PASSWORD NULL;
    ELSE
        ALTER ROLE role_storage_worker WITH
            NOLOGIN
            NOSUPERUSER
            NOCREATEDB
            NOCREATEROLE
            NOREPLICATION
            NOBYPASSRLS
            NOINHERIT
            PASSWORD NULL;
    END IF;
END $$;

DO $$
BEGIN
    EXECUTE format('REVOKE ALL PRIVILEGES ON DATABASE %I FROM role_storage_worker', current_database());
    EXECUTE format('GRANT CONNECT ON DATABASE %I TO role_storage_worker', current_database());
END $$;

REVOKE ALL PRIVILEGES ON SCHEMA public FROM role_storage_worker;
GRANT USAGE ON SCHEMA public TO role_storage_worker;

REVOKE ALL PRIVILEGES ON TABLE public.storage_connections FROM role_storage_worker;
REVOKE ALL PRIVILEGES ON TABLE public.mailbox_storage FROM role_storage_worker;
REVOKE ALL PRIVILEGES ON TABLE public.mailboxes FROM role_storage_worker;

GRANT SELECT (id, org_id, mailbox_id, provider, provider_type, config, encrypted, bucket_name, status, is_active)
    ON TABLE public.storage_connections TO role_storage_worker;
GRANT SELECT (mailbox_id, storage_connection_id, status)
    ON TABLE public.mailbox_storage TO role_storage_worker;
GRANT SELECT (id, org_id)
    ON TABLE public.mailboxes TO role_storage_worker;
