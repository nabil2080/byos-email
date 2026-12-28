-- Read-only assertions for an isolated PostgreSQL 16 database after the
-- canonical migrations and dedicated login have been provisioned.
-- This script creates no roles and changes no privileges or data.
\set ON_ERROR_STOP on

DO $$
DECLARE
    worker_role oid;
    login_role oid;
    membership_count integer;
    relation_row record;
    column_row record;
    column_acl record;
    column_name text;
    allowed_columns text[];
    schema_row record;
    sequence_row record;
    function_row record;
    other_role oid;
    database_acl record;
    schema_acl record;
BEGIN
    SELECT oid INTO worker_role FROM pg_roles WHERE rolname = 'role_storage_worker';
    SELECT oid INTO login_role FROM pg_roles WHERE rolname = 'storage_worker_login';
    IF worker_role IS NULL OR login_role IS NULL THEN
        RAISE EXCEPTION 'required storage worker roles are absent';
    END IF;

    IF EXISTS (
        SELECT 1 FROM pg_roles
        WHERE oid IN (worker_role, login_role)
          AND (rolsuper OR rolcreatedb OR rolcreaterole OR rolreplication OR rolbypassrls)
    ) THEN
        RAISE EXCEPTION 'storage worker role has an elevated role attribute';
    END IF;
    IF (SELECT rolcanlogin FROM pg_roles WHERE oid = worker_role)
       OR NOT (SELECT rolcanlogin FROM pg_roles WHERE oid = login_role)
       OR (SELECT rolinherit FROM pg_roles WHERE oid = worker_role)
       OR (SELECT rolinherit FROM pg_roles WHERE oid = login_role) THEN
        RAISE EXCEPTION 'storage worker login or inheritance attributes are incorrect';
    END IF;

    SELECT count(*) INTO membership_count
    FROM pg_auth_members
    WHERE member = login_role;
    IF membership_count <> 1 OR NOT EXISTS (
        SELECT 1 FROM pg_auth_members
        WHERE member = login_role AND roleid = worker_role
          AND inherit_option AND NOT set_option AND NOT admin_option
    ) THEN
        RAISE EXCEPTION 'login must have only the explicit inherited, non-settable storage worker membership';
    END IF;
    IF EXISTS (SELECT 1 FROM pg_auth_members WHERE member = worker_role) THEN
        RAISE EXCEPTION 'storage worker group inherits another role';
    END IF;
    IF NOT pg_has_role(login_role, worker_role, 'MEMBER')
       OR NOT pg_has_role(login_role, worker_role, 'USAGE')
       OR pg_has_role(login_role, worker_role, 'SET') THEN
        RAISE EXCEPTION 'effective membership or SET ROLE behavior is incorrect';
    END IF;
    FOR other_role IN SELECT oid FROM pg_roles WHERE oid NOT IN (login_role, worker_role) LOOP
        IF pg_has_role(login_role, other_role, 'MEMBER') THEN
            RAISE EXCEPTION 'login has an unintended direct or indirect role membership';
        END IF;
    END LOOP;
    IF EXISTS (
        SELECT 1 FROM pg_class c
        JOIN pg_namespace n ON n.oid = c.relnamespace
        WHERE c.relowner IN (worker_role, login_role)
          AND n.nspname <> 'information_schema' AND n.nspname !~ '^pg_'
    ) OR EXISTS (
        SELECT 1 FROM pg_proc p
        JOIN pg_namespace n ON n.oid = p.pronamespace
        WHERE p.proowner IN (worker_role, login_role)
          AND n.nspname <> 'information_schema' AND n.nspname !~ '^pg_'
    ) OR EXISTS (
        SELECT 1 FROM pg_namespace
        WHERE nspowner IN (worker_role, login_role)
          AND nspname <> 'information_schema' AND nspname !~ '^pg_'
    ) OR EXISTS (
        SELECT 1 FROM pg_database WHERE datdba IN (worker_role, login_role)
    ) THEN
        RAISE EXCEPTION 'storage worker login or group owns an application object or database';
    END IF;

    IF NOT has_database_privilege(login_role, current_database(), 'CONNECT')
       OR has_database_privilege(login_role, current_database(), 'CREATE') THEN
        RAISE EXCEPTION 'database CONNECT or CREATE privilege is incorrect';
    END IF;
    FOR database_acl IN
        SELECT acl.grantee, acl.privilege_type, acl.is_grantable
        FROM pg_database d
        CROSS JOIN LATERAL aclexplode(d.datacl) acl
        WHERE d.datname = current_database()
          AND acl.grantee IN (worker_role, login_role)
    LOOP
        IF database_acl.grantee = login_role
           OR database_acl.privilege_type <> 'CONNECT'
           OR database_acl.is_grantable THEN
            RAISE EXCEPTION 'unexpected direct database privilege or grant option';
        END IF;
    END LOOP;
    IF has_database_privilege(login_role, current_database(), 'TEMPORARY') THEN
        RAISE EXCEPTION 'login has effective TEMPORARY privilege, including any PUBLIC-derived grant';
    END IF;
    IF EXISTS (
        SELECT 1 FROM pg_database d
        WHERE NOT d.datistemplate AND d.datname <> current_database()
          AND has_database_privilege(login_role, d.oid, 'CONNECT')
    ) THEN
        RAISE EXCEPTION 'login has CONNECT on an unrelated non-template database';
    END IF;
    IF NOT has_schema_privilege(login_role, 'public', 'USAGE')
       OR has_schema_privilege(login_role, 'public', 'CREATE') THEN
        RAISE EXCEPTION 'public schema privileges are incorrect';
    END IF;
    FOR schema_acl IN
        SELECT acl.grantee, acl.privilege_type, acl.is_grantable
        FROM pg_namespace n
        CROSS JOIN LATERAL aclexplode(n.nspacl) acl
        WHERE n.nspname = 'public' AND acl.grantee IN (worker_role, login_role)
    LOOP
        IF schema_acl.grantee = login_role
           OR schema_acl.privilege_type <> 'USAGE'
           OR schema_acl.is_grantable THEN
            RAISE EXCEPTION 'unexpected direct public-schema privilege or grant option';
        END IF;
    END LOOP;
    FOR schema_row IN
        SELECT nspname FROM pg_namespace
        WHERE nspname <> 'public' AND nspname <> 'information_schema' AND nspname !~ '^pg_'
    LOOP
        IF has_schema_privilege(login_role, schema_row.nspname, 'USAGE')
           OR has_schema_privilege(login_role, schema_row.nspname, 'CREATE') THEN
            RAISE EXCEPTION 'login has unexpected privileges on schema %', schema_row.nspname;
        END IF;
    END LOOP;

    FOR relation_row IN
        SELECT * FROM (VALUES
            ('storage_connections', ARRAY['id','org_id','mailbox_id','provider','provider_type','config','encrypted','bucket_name','status','is_active']::text[]),
            ('mailbox_storage', ARRAY['mailbox_id','storage_connection_id','status']::text[]),
            ('mailboxes', ARRAY['id','org_id']::text[])
        ) AS expected(table_name, columns_allowed)
    LOOP
        allowed_columns := relation_row.columns_allowed;
        IF to_regclass('public.' || relation_row.table_name) IS NULL THEN
            RAISE EXCEPTION 'required routing table public.% is absent', relation_row.table_name;
        END IF;
        FOREACH column_name IN ARRAY allowed_columns LOOP
            IF NOT has_column_privilege('storage_worker_login', 'public.' || relation_row.table_name, column_name, 'SELECT') THEN
                RAISE EXCEPTION 'required SELECT permission is absent on public.%.%', relation_row.table_name, column_name;
            END IF;
        END LOOP;
    END LOOP;

    FOR relation_row IN
        SELECT c.oid, c.relname, n.nspname
        FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
        WHERE n.nspname <> 'information_schema' AND n.nspname !~ '^pg_'
          AND c.relkind IN ('r','p','v','m','f')
    LOOP
        IF EXISTS (
            SELECT 1 FROM pg_class c
            CROSS JOIN LATERAL aclexplode(c.relacl) acl
            WHERE c.oid = relation_row.oid
              AND acl.grantee IN (0, worker_role, login_role)
        ) THEN
            RAISE EXCEPTION 'unexpected direct table grant on %.%', relation_row.nspname, relation_row.relname;
        END IF;
        IF has_table_privilege('storage_worker_login', relation_row.oid, 'INSERT')
           OR has_table_privilege('storage_worker_login', relation_row.oid, 'UPDATE')
           OR has_table_privilege('storage_worker_login', relation_row.oid, 'DELETE')
           OR has_table_privilege('storage_worker_login', relation_row.oid, 'TRUNCATE')
           OR has_table_privilege('storage_worker_login', relation_row.oid, 'REFERENCES')
           OR has_table_privilege('storage_worker_login', relation_row.oid, 'TRIGGER')
           OR has_any_column_privilege('storage_worker_login', relation_row.oid, 'INSERT')
           OR has_any_column_privilege('storage_worker_login', relation_row.oid, 'UPDATE')
           OR has_any_column_privilege('storage_worker_login', relation_row.oid, 'REFERENCES') THEN
            RAISE EXCEPTION 'storage worker login has write privileges on public.%', relation_row.relname;
        END IF;

        FOR column_row IN
            SELECT a.attname
            FROM pg_attribute a
            WHERE a.attrelid = relation_row.oid AND a.attnum > 0 AND NOT a.attisdropped
        LOOP
            FOR column_acl IN
                SELECT acl.grantee, acl.privilege_type, acl.is_grantable
                FROM pg_attribute a
                CROSS JOIN LATERAL aclexplode(a.attacl) acl
                WHERE a.attrelid = relation_row.oid AND a.attname = column_row.attname
            LOOP
                IF column_acl.grantee = 0 OR column_acl.grantee = login_role
                   OR (column_acl.grantee = worker_role AND (
                       column_acl.privilege_type <> 'SELECT' OR column_acl.is_grantable
                       OR NOT (
                           (relation_row.nspname = 'public' AND relation_row.relname = 'storage_connections' AND column_row.attname = ANY(ARRAY['id','org_id','mailbox_id','provider','provider_type','config','encrypted','bucket_name','status','is_active']))
                           OR (relation_row.nspname = 'public' AND relation_row.relname = 'mailbox_storage' AND column_row.attname = ANY(ARRAY['mailbox_id','storage_connection_id','status']))
                           OR (relation_row.nspname = 'public' AND relation_row.relname = 'mailboxes' AND column_row.attname = ANY(ARRAY['id','org_id']))
                       )
                   )) THEN
                    RAISE EXCEPTION 'unexpected direct column grant on %.%.%', relation_row.nspname, relation_row.relname, column_row.attname;
                END IF;
            END LOOP;
            IF has_column_privilege(login_role, relation_row.oid, column_row.attname, 'SELECT')
               AND NOT (
                   (relation_row.nspname = 'public' AND relation_row.relname = 'storage_connections' AND column_row.attname = ANY(ARRAY['id','org_id','mailbox_id','provider','provider_type','config','encrypted','bucket_name','status','is_active']))
                   OR (relation_row.nspname = 'public' AND relation_row.relname = 'mailbox_storage' AND column_row.attname = ANY(ARRAY['mailbox_id','storage_connection_id','status']))
                   OR (relation_row.nspname = 'public' AND relation_row.relname = 'mailboxes' AND column_row.attname = ANY(ARRAY['id','org_id']))
               ) THEN
                RAISE EXCEPTION 'unexpected SELECT permission on %.%.%', relation_row.nspname, relation_row.relname, column_row.attname;
            END IF;
        END LOOP;
    END LOOP;

    FOR sequence_row IN
        SELECT c.oid, n.nspname, c.relname
        FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
        WHERE c.relkind = 'S' AND n.nspname <> 'information_schema' AND n.nspname !~ '^pg_'
    LOOP
        IF has_sequence_privilege(login_role, sequence_row.oid, 'USAGE')
           OR has_sequence_privilege(login_role, sequence_row.oid, 'SELECT')
           OR has_sequence_privilege(login_role, sequence_row.oid, 'UPDATE') THEN
            RAISE EXCEPTION 'login has unexpected privileges on sequence %.%', sequence_row.nspname, sequence_row.relname;
        END IF;
    END LOOP;

    FOR function_row IN
        SELECT p.oid, n.nspname, p.proname, pg_get_function_identity_arguments(p.oid) AS identity_arguments
        FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
        WHERE n.nspname <> 'information_schema' AND n.nspname !~ '^pg_'
    LOOP
        IF has_function_privilege(login_role, function_row.oid, 'EXECUTE') THEN
            RAISE EXCEPTION 'login has unexpected EXECUTE on function %.%(%)', function_row.nspname, function_row.proname, function_row.identity_arguments;
        END IF;
    END LOOP;
END $$;

SELECT 'storage worker role assertions satisfied for current database' AS result;
