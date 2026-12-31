-- +goose Up
-- The whole Cartulary schema for PostgreSQL 18.6.
--
-- A published migration is never edited. Add the next change as a new file,
-- 00002_<durable_change>.sql, and so on.
--
-- Each section creates the objects of its owners. A table comes with its keys,
-- its grants and its indexes, a routine with its grants, and a trigger after both.
-- The migration runner checks the target before this file runs, and records the
-- crypto format after it commits.

-- ==========================================================================
-- 1. Foundation
-- ==========================================================================

-- ---- Infrastructure ----

-- The administrator installs the extensions and the roles before this file runs.
-- +goose StatementBegin
DO $$
DECLARE
    pgcrypto_version text;
    pgcrypto_schema text;
    citext_version text;
    citext_schema text;
BEGIN
    SELECT extension.extversion, namespace.nspname
    INTO pgcrypto_version, pgcrypto_schema
    FROM pg_catalog.pg_extension AS extension
    JOIN pg_catalog.pg_namespace AS namespace
      ON namespace.oid = extension.extnamespace
    WHERE extension.extname = 'pgcrypto';

    SELECT extension.extversion, namespace.nspname
    INTO citext_version, citext_schema
    FROM pg_catalog.pg_extension AS extension
    JOIN pg_catalog.pg_namespace AS namespace
      ON namespace.oid = extension.extnamespace
    WHERE extension.extname = 'citext';

    IF pgcrypto_version IS DISTINCT FROM '1.3'
       OR pgcrypto_schema IS DISTINCT FROM 'public'
       OR citext_version IS DISTINCT FROM '1.6'
       OR citext_schema IS DISTINCT FROM 'public' THEN
        RAISE EXCEPTION USING
            ERRCODE = '55000',
            MESSAGE = 'schema_extension_prerequisite_invalid';
    END IF;
END;
$$;
-- +goose StatementEnd

-- Nothing is granted by default, now or for objects of a later migration.
ALTER DEFAULT PRIVILEGES FOR ROLE cartulary_schema_owner IN SCHEMA public REVOKE ALL ON TABLES FROM PUBLIC;
ALTER DEFAULT PRIVILEGES FOR ROLE cartulary_schema_owner IN SCHEMA public REVOKE ALL ON SEQUENCES FROM PUBLIC;
ALTER DEFAULT PRIVILEGES FOR ROLE cartulary_schema_owner REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC;
ALTER DEFAULT PRIVILEGES FOR ROLE cartulary_schema_owner REVOKE USAGE ON TYPES FROM PUBLIC;

REVOKE USAGE ON TYPE public.goose_db_version FROM PUBLIC;
GRANT SELECT ON TABLE public.goose_db_version TO cartulary_runtime, cartulary_recovery;

CREATE TABLE public.application_crypto_format (
    singleton boolean NOT NULL,
    format_id text NOT NULL,
    CONSTRAINT application_crypto_format_pkey PRIMARY KEY (singleton),
    CONSTRAINT application_crypto_format_singleton_check CHECK (singleton)
);
REVOKE ALL ON TABLE public.application_crypto_format FROM PUBLIC;
GRANT SELECT ON TABLE public.application_crypto_format TO cartulary_runtime, cartulary_recovery;
REVOKE ALL ON TYPE public.application_crypto_format FROM PUBLIC;

CREATE TABLE public.schema_migration_lineage (
    lineage_id text NOT NULL,
    applied_at timestamp with time zone DEFAULT now() NOT NULL,
    description text NOT NULL,
    CONSTRAINT schema_migration_lineage_pkey PRIMARY KEY (lineage_id)
);
REVOKE ALL ON TABLE public.schema_migration_lineage FROM PUBLIC;
GRANT SELECT ON TABLE public.schema_migration_lineage TO cartulary_runtime, cartulary_recovery;
REVOKE ALL ON TYPE public.schema_migration_lineage FROM PUBLIC;
INSERT INTO public.schema_migration_lineage (lineage_id, description) VALUES ('cartulary.prod_ddl_rebaseline.v6', 'PostgreSQL 18.6 initial schema.');

-- The comparison key of an alias and of a tag label: NFC, then full case folding.
-- The server derives the same key. The two alphabets bridge the Unicode 16 fold
-- of PostgreSQL 18 to Unicode 17.
-- +goose StatementBegin
CREATE FUNCTION public.cartulary_text_fold_key_v1(value text) RETURNS text
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
    SET search_path = pg_catalog, public
AS $key$
    SELECT casefold(translate(normalize(value, NFC),
        U&'\A7CE\A7D2\A7D4\+016EA0\+016EA1\+016EA2\+016EA3\+016EA4\+016EA5\+016EA6\+016EA7\+016EA8\+016EA9\+016EAA\+016EAB\+016EAC\+016EAD\+016EAE\+016EAF\+016EB0\+016EB1\+016EB2\+016EB3\+016EB4\+016EB5\+016EB6\+016EB7\+016EB8',
        U&'\A7CF\A7D3\A7D5\+016EBB\+016EBC\+016EBD\+016EBE\+016EBF\+016EC0\+016EC1\+016EC2\+016EC3\+016EC4\+016EC5\+016EC6\+016EC7\+016EC8\+016EC9\+016ECA\+016ECB\+016ECC\+016ECD\+016ECE\+016ECF\+016ED0\+016ED1\+016ED2\+016ED3')
        COLLATE pg_catalog.pg_unicode_fast) COLLATE "C"
$key$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.cartulary_text_fold_key_v1(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.cartulary_text_fold_key_v1(text) TO cartulary_runtime, cartulary_recovery;

-- ---- Authentication ----

CREATE TABLE public.enterprise_auth_providers (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    provider_key text NOT NULL,
    provider_type text NOT NULL,
    display_name text NOT NULL,
    is_enabled boolean DEFAULT true NOT NULL,
    is_interactive boolean DEFAULT true NOT NULL,
    authorization_endpoint text,
    issuer text,
    audience text,
    token_endpoint text,
    jwks_uri text,
    client_id text,
    client_secret_ref_kind text,
    client_secret_ref_name text,
    additional_scopes jsonb DEFAULT '[]'::jsonb NOT NULL,
    saml_idp_entity_id text,
    saml_sso_url text,
    saml_idp_signing_certificates jsonb DEFAULT '[]'::jsonb NOT NULL,
    saml_sp_entity_id text,
    saml_subject_source jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT enterprise_auth_providers_pkey PRIMARY KEY (id),
    CONSTRAINT enterprise_auth_providers_provider_key_key UNIQUE (provider_key),
    CONSTRAINT enterprise_auth_providers_display_name_check CHECK (char_length(display_name) >= 1 AND char_length(display_name) <= 256),
    CONSTRAINT enterprise_auth_providers_provider_key_check CHECK (provider_key ~ '^[a-z0-9][a-z0-9._-]{1,126}[a-z0-9]$'::text),
    CONSTRAINT enterprise_auth_providers_provider_type_check CHECK (provider_type = ANY (ARRAY['oidc'::text, 'saml'::text]))
);
REVOKE ALL ON TABLE public.enterprise_auth_providers FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.enterprise_auth_providers TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.enterprise_auth_providers TO cartulary_recovery;
REVOKE ALL ON TYPE public.enterprise_auth_providers FROM PUBLIC;
CREATE INDEX enterprise_auth_providers_discovery_idx ON public.enterprise_auth_providers USING btree (display_name, provider_key) WHERE ((is_enabled = true) AND (is_interactive = true));

CREATE TABLE public.enterprise_auth_transactions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    provider_id uuid NOT NULL,
    provider_key text NOT NULL,
    provider_type text NOT NULL,
    return_to text NOT NULL,
    state text,
    nonce text,
    pkce_verifier_hash bytea,
    relay_state text,
    saml_request_id text,
    browser_binding_hash bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    consumed_at timestamp with time zone,
    saml_completion_hash bytea,
    saml_subject text,
    saml_staged_at timestamp with time zone,
    pkce_verifier_envelope bytea,
    CONSTRAINT enterprise_auth_transactions_pkey PRIMARY KEY (id),
    CONSTRAINT enterprise_auth_transactions_provider_id_fkey FOREIGN KEY (provider_id) REFERENCES public.enterprise_auth_providers(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT enterprise_auth_transactions_correlation_ck CHECK (provider_type = 'oidc'::text AND state IS NOT NULL AND nonce IS NOT NULL AND relay_state IS NULL OR provider_type = 'saml'::text AND relay_state IS NOT NULL AND state IS NULL AND nonce IS NULL),
    CONSTRAINT enterprise_auth_transactions_provider_type_check CHECK (provider_type = ANY (ARRAY['oidc'::text, 'saml'::text])),
    CONSTRAINT enterprise_auth_transactions_saml_staging_ck CHECK (provider_type <> 'saml'::text AND saml_completion_hash IS NULL AND saml_subject IS NULL AND saml_staged_at IS NULL OR provider_type = 'saml'::text AND (saml_completion_hash IS NULL AND saml_subject IS NULL AND saml_staged_at IS NULL OR saml_completion_hash IS NOT NULL AND saml_subject IS NOT NULL AND saml_subject <> ''::text AND saml_staged_at IS NOT NULL)),
    CONSTRAINT enterprise_pkce_envelope_check CHECK (provider_type = 'saml'::text AND pkce_verifier_envelope IS NULL OR provider_type = 'oidc'::text AND pkce_verifier_envelope IS NOT NULL AND octet_length(pkce_verifier_envelope) = 104 AND get_byte(pkce_verifier_envelope, 0) = 1)
);
REVOKE ALL ON TABLE public.enterprise_auth_transactions FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.enterprise_auth_transactions TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.enterprise_auth_transactions TO cartulary_recovery;
REVOKE ALL ON TYPE public.enterprise_auth_transactions FROM PUBLIC;
CREATE INDEX enterprise_auth_transactions_provider_expiry_idx ON public.enterprise_auth_transactions USING btree (provider_id, expires_at, consumed_at);
CREATE UNIQUE INDEX enterprise_auth_transactions_relay_state_idx ON public.enterprise_auth_transactions USING btree (relay_state) WHERE (relay_state IS NOT NULL);
CREATE UNIQUE INDEX enterprise_auth_transactions_saml_completion_hash_idx ON public.enterprise_auth_transactions USING btree (saml_completion_hash) WHERE (saml_completion_hash IS NOT NULL);
CREATE UNIQUE INDEX enterprise_auth_transactions_state_idx ON public.enterprise_auth_transactions USING btree (state) WHERE (state IS NOT NULL);

CREATE TABLE public.users (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    email text NOT NULL,
    display_name text NOT NULL,
    password_hash text NOT NULL,
    password_changed_at timestamp with time zone DEFAULT now() NOT NULL,
    mfa_required boolean DEFAULT true NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    is_deployment_admin boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    last_login_at timestamp with time zone,
    user_version bigint DEFAULT 1 NOT NULL,
    updated_by_user_id uuid,
    totp_enrolled_at timestamp with time zone,
    totp_secret_envelope bytea,
    CONSTRAINT users_pkey PRIMARY KEY (id),
    CONSTRAINT users_updated_by_user_id_fkey FOREIGN KEY (updated_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT users_display_name_check CHECK (char_length(display_name) <= 256),
    CONSTRAINT users_totp_secret_envelope_check CHECK (totp_enrolled_at IS NULL AND totp_secret_envelope IS NULL OR totp_enrolled_at IS NOT NULL AND totp_secret_envelope IS NOT NULL AND octet_length(totp_secret_envelope) = 93 AND get_byte(totp_secret_envelope, 0) = 1)
);
REVOKE ALL ON TABLE public.users FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.users TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.users TO cartulary_recovery;
REVOKE ALL ON TYPE public.users FROM PUBLIC;
CREATE INDEX users_updated_by_user_id_fk_idx ON public.users USING btree (updated_by_user_id);
-- Two email addresses are one when they differ only in the case of A to Z. The
-- stored value keeps its own letter case.
CREATE UNIQUE INDEX users_email_unique_idx ON public.users USING btree (lower(email COLLATE "C"));

CREATE TABLE public.account_preferences (
    user_id uuid NOT NULL,
    density_mode text,
    preferences_version bigint DEFAULT 1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT account_preferences_pkey PRIMARY KEY (user_id),
    CONSTRAINT account_preferences_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT account_preferences_density_mode_check CHECK (density_mode = ANY (ARRAY['compact'::text, 'default'::text, 'comfortable'::text]))
);
REVOKE ALL ON TABLE public.account_preferences FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.account_preferences TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.account_preferences TO cartulary_recovery;
REVOKE ALL ON TYPE public.account_preferences FROM PUBLIC;

CREATE TABLE public.bootstrap_tokens (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    token_fingerprint bytea NOT NULL,
    issued_at timestamp with time zone NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    consumed_at timestamp with time zone,
    superseded_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT bootstrap_tokens_pkey PRIMARY KEY (id),
    CONSTRAINT bootstrap_tokens_token_fingerprint_key UNIQUE (token_fingerprint),
    CONSTRAINT bootstrap_tokens_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE ON UPDATE NO ACTION
);
REVOKE ALL ON TABLE public.bootstrap_tokens FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.bootstrap_tokens TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.bootstrap_tokens TO cartulary_recovery;
REVOKE ALL ON TYPE public.bootstrap_tokens FROM PUBLIC;
CREATE INDEX bootstrap_tokens_user_lookup_idx ON public.bootstrap_tokens USING btree (user_id, consumed_at, superseded_at, expires_at);

CREATE TABLE public.enterprise_auth_bindings (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    provider_id uuid NOT NULL,
    provider_key text NOT NULL,
    provider_type text NOT NULL,
    provider_subject text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_user_id uuid NOT NULL,
    last_auth_at timestamp with time zone,
    retired_at timestamp with time zone,
    retired_by_user_id uuid,
    retire_reason text,
    replaced_by_auth_binding_id uuid,
    CONSTRAINT enterprise_auth_bindings_pkey PRIMARY KEY (id),
    CONSTRAINT enterprise_auth_bindings_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT enterprise_auth_bindings_provider_id_fkey FOREIGN KEY (provider_id) REFERENCES public.enterprise_auth_providers(id) ON DELETE RESTRICT ON UPDATE NO ACTION,
    CONSTRAINT enterprise_auth_bindings_replaced_by_auth_binding_id_fkey FOREIGN KEY (replaced_by_auth_binding_id) REFERENCES public.enterprise_auth_bindings(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT enterprise_auth_bindings_retired_by_user_id_fkey FOREIGN KEY (retired_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT enterprise_auth_bindings_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT enterprise_auth_bindings_provider_subject_check CHECK (provider_subject <> ''::text),
    CONSTRAINT enterprise_auth_bindings_provider_type_check CHECK (provider_type = ANY (ARRAY['oidc'::text, 'saml'::text]))
);
REVOKE ALL ON TABLE public.enterprise_auth_bindings FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.enterprise_auth_bindings TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.enterprise_auth_bindings TO cartulary_recovery;
REVOKE ALL ON TYPE public.enterprise_auth_bindings FROM PUBLIC;
CREATE UNIQUE INDEX enterprise_auth_bindings_active_provider_subject_idx ON public.enterprise_auth_bindings USING btree (provider_id, provider_subject) WHERE (retired_at IS NULL);
CREATE UNIQUE INDEX enterprise_auth_bindings_active_user_provider_idx ON public.enterprise_auth_bindings USING btree (user_id, provider_id) WHERE (retired_at IS NULL);
CREATE INDEX enterprise_auth_bindings_created_by_user_id_fk_idx ON public.enterprise_auth_bindings USING btree (created_by_user_id);
CREATE INDEX enterprise_auth_bindings_provider_id_fk_idx ON public.enterprise_auth_bindings USING btree (provider_id);
CREATE INDEX enterprise_auth_bindings_replaced_by_auth_binding_id_fk_idx ON public.enterprise_auth_bindings USING btree (replaced_by_auth_binding_id);
CREATE INDEX enterprise_auth_bindings_retired_by_user_id_fk_idx ON public.enterprise_auth_bindings USING btree (retired_by_user_id);
CREATE INDEX enterprise_auth_bindings_user_active_idx ON public.enterprise_auth_bindings USING btree (user_id, provider_type, provider_key, created_at) WHERE (retired_at IS NULL);
CREATE INDEX enterprise_auth_bindings_user_id_fk_idx ON public.enterprise_auth_bindings USING btree (user_id);

CREATE TABLE public.route_idempotency (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    route_key text NOT NULL,
    scope_key text NOT NULL,
    client_txn_id text NOT NULL,
    actor_user_id uuid NOT NULL,
    target_user_id uuid,
    request_hash bytea NOT NULL,
    status_code integer NOT NULL,
    response_json jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT route_idempotency_pkey PRIMARY KEY (id),
    CONSTRAINT route_idempotency_actor_user_id_fkey FOREIGN KEY (actor_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT route_idempotency_target_user_id_fkey FOREIGN KEY (target_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION
);
REVOKE ALL ON TABLE public.route_idempotency FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.route_idempotency TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.route_idempotency TO cartulary_recovery;
REVOKE ALL ON TYPE public.route_idempotency FROM PUBLIC;
CREATE INDEX route_idempotency_actor_lookup_idx ON public.route_idempotency USING btree (actor_user_id, created_at DESC);
CREATE UNIQUE INDEX route_idempotency_route_actor_scope_client_txn_idx ON public.route_idempotency USING btree (route_key, actor_user_id, scope_key, client_txn_id);
CREATE INDEX route_idempotency_target_user_id_fk_idx ON public.route_idempotency USING btree (target_user_id);

CREATE TABLE public.user_sessions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    token_fingerprint bytea NOT NULL,
    authenticated_at timestamp with time zone NOT NULL,
    last_qualifying_activity_at timestamp with time zone NOT NULL,
    idle_expires_at timestamp with time zone NOT NULL,
    absolute_expires_at timestamp with time zone NOT NULL,
    session_expires_at timestamp with time zone NOT NULL,
    revoked_at timestamp with time zone,
    revoke_reason_code text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    provider_type text DEFAULT 'local'::text NOT NULL,
    auth_binding_id uuid,
    CONSTRAINT user_sessions_pkey PRIMARY KEY (id),
    CONSTRAINT user_sessions_token_fingerprint_key UNIQUE (token_fingerprint),
    CONSTRAINT user_sessions_auth_binding_id_fkey FOREIGN KEY (auth_binding_id) REFERENCES public.enterprise_auth_bindings(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT user_sessions_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT user_sessions_provider_type_check CHECK (provider_type = ANY (ARRAY['local'::text, 'oidc'::text, 'saml'::text]))
);
REVOKE ALL ON TABLE public.user_sessions FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.user_sessions TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.user_sessions TO cartulary_recovery;
REVOKE ALL ON TYPE public.user_sessions FROM PUBLIC;
CREATE INDEX user_sessions_auth_binding_id_fk_idx ON public.user_sessions USING btree (auth_binding_id);
CREATE INDEX user_sessions_user_lookup_idx ON public.user_sessions USING btree (user_id, revoked_at, session_expires_at, last_qualifying_activity_at);

CREATE TABLE public.pending_totp_enrollments (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    auth_scope_kind text NOT NULL,
    auth_scope_session_id uuid,
    auth_scope_bootstrap_token_id uuid,
    client_txn_id text NOT NULL,
    replaces_active boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    consumed_at timestamp with time zone,
    secret_envelope bytea NOT NULL,
    CONSTRAINT pending_totp_enrollments_pkey PRIMARY KEY (id),
    CONSTRAINT pending_totp_enrollments_auth_scope_bootstrap_token_id_fkey FOREIGN KEY (auth_scope_bootstrap_token_id) REFERENCES public.bootstrap_tokens(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT pending_totp_enrollments_auth_scope_session_id_fkey FOREIGN KEY (auth_scope_session_id) REFERENCES public.user_sessions(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT pending_totp_enrollments_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT pending_totp_enrollments_auth_scope_ck CHECK (auth_scope_kind = 'session'::text AND auth_scope_session_id IS NOT NULL AND auth_scope_bootstrap_token_id IS NULL OR auth_scope_kind = 'bootstrap_token'::text AND auth_scope_bootstrap_token_id IS NOT NULL AND auth_scope_session_id IS NULL),
    CONSTRAINT pending_totp_enrollments_auth_scope_kind_check CHECK (auth_scope_kind = ANY (ARRAY['session'::text, 'bootstrap_token'::text])),
    CONSTRAINT pending_totp_secret_envelope_check CHECK (octet_length(secret_envelope) = 93 AND get_byte(secret_envelope, 0) = 1)
);
REVOKE ALL ON TABLE public.pending_totp_enrollments FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.pending_totp_enrollments TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.pending_totp_enrollments TO cartulary_recovery;
REVOKE ALL ON TYPE public.pending_totp_enrollments FROM PUBLIC;
CREATE INDEX pending_totp_enrollments_auth_scope_bootstrap_token_id_fk_idx ON public.pending_totp_enrollments USING btree (auth_scope_bootstrap_token_id);
CREATE INDEX pending_totp_enrollments_auth_scope_session_id_fk_idx ON public.pending_totp_enrollments USING btree (auth_scope_session_id);
CREATE UNIQUE INDEX pending_totp_enrollments_one_current_per_user_idx ON public.pending_totp_enrollments USING btree (user_id) WHERE (consumed_at IS NULL);
CREATE INDEX pending_totp_enrollments_scope_lookup_idx ON public.pending_totp_enrollments USING btree (auth_scope_kind, auth_scope_session_id, auth_scope_bootstrap_token_id, client_txn_id);
CREATE INDEX pending_totp_enrollments_user_id_fk_idx ON public.pending_totp_enrollments USING btree (user_id);

-- ---- Incidents ----

CREATE TABLE public.incidents (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_key text NOT NULL,
    incident_key_canonical text NOT NULL,
    title text NOT NULL,
    description text,
    status text NOT NULL,
    severity text,
    tlp text,
    current_phase text,
    primary_external_case_ref text,
    created_by_user_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_by_user_id uuid NOT NULL,
    incident_version bigint DEFAULT 1 NOT NULL,
    closed_at timestamp with time zone,
    CONSTRAINT incidents_pkey PRIMARY KEY (id),
    CONSTRAINT incidents_incident_key_canonical_key UNIQUE (incident_key_canonical),
    CONSTRAINT incidents_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT incidents_updated_by_user_id_fkey FOREIGN KEY (updated_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT incidents_closed_at_status_ck CHECK (status = 'active'::text AND closed_at IS NULL OR status = 'closed'::text AND closed_at IS NOT NULL),
    CONSTRAINT incidents_current_phase_contract_ck CHECK (current_phase IS NULL OR char_length(current_phase) >= 1 AND char_length(current_phase) <= 128 AND current_phase !~ '[[:cntrl:]]'::text),
    CONSTRAINT incidents_description_contract_ck CHECK (description IS NULL OR char_length(description) >= 1 AND char_length(description) <= 16384 AND regexp_replace(description, '[\n\t]'::text, ''::text, 'g'::text) !~ '[[:cntrl:]]'::text),
    CONSTRAINT incidents_primary_external_case_ref_contract_ck CHECK (primary_external_case_ref IS NULL OR char_length(primary_external_case_ref) >= 1 AND char_length(primary_external_case_ref) <= 128 AND primary_external_case_ref !~ '[[:cntrl:]]'::text),
    CONSTRAINT incidents_severity_contract_ck CHECK (severity IS NULL OR char_length(severity) >= 1 AND char_length(severity) <= 128 AND severity !~ '[[:cntrl:]]'::text),
    CONSTRAINT incidents_status_ck CHECK (status = ANY (ARRAY['active'::text, 'closed'::text])),
    CONSTRAINT incidents_tlp_ck CHECK (tlp IS NULL OR (tlp = ANY (ARRAY['TLP:CLEAR'::text, 'TLP:GREEN'::text, 'TLP:AMBER'::text, 'TLP:AMBER+STRICT'::text, 'TLP:RED'::text])))
);
REVOKE ALL ON TABLE public.incidents FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.incidents TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.incidents TO cartulary_recovery;
REVOKE ALL ON TYPE public.incidents FROM PUBLIC;
CREATE INDEX incidents_created_by_user_id_fk_idx ON public.incidents USING btree (created_by_user_id);
CREATE INDEX incidents_status_updated_lookup_idx ON public.incidents USING btree (status, updated_at DESC, id);
CREATE INDEX incidents_updated_by_user_id_fk_idx ON public.incidents USING btree (updated_by_user_id);
CREATE INDEX incidents_updated_lookup_idx ON public.incidents USING btree (updated_at DESC, id);

CREATE TABLE public.incident_workbook_preferences (
    incident_id uuid NOT NULL,
    default_sheet_ref jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_by_user_id uuid NOT NULL,
    CONSTRAINT incident_workbook_preferences_pkey PRIMARY KEY (incident_id),
    CONSTRAINT incident_workbook_preferences_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT incident_workbook_preferences_updated_by_user_id_fkey FOREIGN KEY (updated_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION
);
REVOKE ALL ON TABLE public.incident_workbook_preferences FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.incident_workbook_preferences TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.incident_workbook_preferences TO cartulary_recovery;
REVOKE ALL ON TYPE public.incident_workbook_preferences FROM PUBLIC;
CREATE INDEX incident_workbook_preferences_updated_by_user_id_fk_idx ON public.incident_workbook_preferences USING btree (updated_by_user_id);

CREATE TABLE public.incident_membership_versions (
    incident_id uuid NOT NULL,
    user_id uuid NOT NULL,
    last_version bigint NOT NULL,
    CONSTRAINT incident_membership_versions_pkey PRIMARY KEY (incident_id, user_id),
    CONSTRAINT incident_membership_versions_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON UPDATE NO ACTION ON DELETE CASCADE,
    CONSTRAINT incident_membership_versions_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT incident_membership_versions_version_ck CHECK (last_version BETWEEN 1 AND 9007199254740991)
);
REVOKE ALL ON TABLE public.incident_membership_versions FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.incident_membership_versions TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.incident_membership_versions TO cartulary_recovery;
REVOKE ALL ON TYPE public.incident_membership_versions FROM PUBLIC;
CREATE INDEX incident_membership_versions_user_id_fk_idx ON public.incident_membership_versions USING btree (user_id);

CREATE TABLE public.incident_memberships (
    incident_id uuid NOT NULL,
    user_id uuid NOT NULL,
    role text NOT NULL,
    joined_at timestamp with time zone DEFAULT now() NOT NULL,
    added_by_user_id uuid NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_by_user_id uuid NOT NULL,
    membership_version bigint DEFAULT 1 NOT NULL,
    CONSTRAINT incident_memberships_pkey PRIMARY KEY (incident_id, user_id),
    CONSTRAINT incident_memberships_version_history_fkey FOREIGN KEY (incident_id, user_id) REFERENCES public.incident_membership_versions(incident_id, user_id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT incident_memberships_added_by_user_id_fkey FOREIGN KEY (added_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT incident_memberships_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT incident_memberships_updated_by_user_id_fkey FOREIGN KEY (updated_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT incident_memberships_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT incident_memberships_role_check CHECK (role = ANY (ARRAY['viewer'::text, 'editor'::text, 'reviewer'::text, 'admin'::text])),
    CONSTRAINT incident_memberships_version_safe_ck CHECK (membership_version <= 9007199254740991)
);
REVOKE ALL ON TABLE public.incident_memberships FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.incident_memberships TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.incident_memberships TO cartulary_recovery;
REVOKE ALL ON TYPE public.incident_memberships FROM PUBLIC;
CREATE INDEX incident_memberships_added_by_user_id_fk_idx ON public.incident_memberships USING btree (added_by_user_id);
CREATE INDEX incident_memberships_incident_lookup_idx ON public.incident_memberships USING btree (incident_id, joined_at, user_id);
CREATE INDEX incident_memberships_updated_by_user_id_fk_idx ON public.incident_memberships USING btree (updated_by_user_id);
CREATE INDEX incident_memberships_user_lookup_idx ON public.incident_memberships USING btree (user_id, incident_id);

CREATE TABLE public.user_workbook_preferences (
    incident_id uuid NOT NULL,
    user_id uuid NOT NULL,
    home_sheet_ref jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT user_workbook_preferences_pkey PRIMARY KEY (incident_id, user_id),
    CONSTRAINT user_workbook_preferences_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT user_workbook_preferences_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE ON UPDATE NO ACTION
);
REVOKE ALL ON TABLE public.user_workbook_preferences FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.user_workbook_preferences TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.user_workbook_preferences TO cartulary_recovery;
REVOKE ALL ON TYPE public.user_workbook_preferences FROM PUBLIC;
CREATE INDEX user_workbook_preferences_user_id_fk_idx ON public.user_workbook_preferences USING btree (user_id);

-- ==========================================================================
-- 2. Recovery, administration and jobs
-- ==========================================================================

-- ---- Recovery ----

-- The operator journal is deployment-local. Backup capture leaves it out, and
-- restore and verification reset never read or write it. Its rows are only added.
CREATE TABLE public.operator_recovery_journal (
    operator_recovery_journal_id uuid DEFAULT gen_random_uuid() NOT NULL,
    operation_id uuid NOT NULL,
    operation text NOT NULL,
    result text NOT NULL,
    backup_set_id uuid,
    error_code text,
    reason_code text,
    envelope_schema_id text NOT NULL,
    encryption_mode text NOT NULL,
    key_fingerprint_sha256 text NOT NULL,
    payload_sha256 text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    sealed_payload bytea NOT NULL,
    CONSTRAINT operator_recovery_journal_pkey PRIMARY KEY (operator_recovery_journal_id),
    CONSTRAINT operator_recovery_journal_encryption_mode_check CHECK (encryption_mode = 'aes-256-gcm-envelope'::text),
    CONSTRAINT operator_recovery_journal_envelope_schema_id_check CHECK (envelope_schema_id = 'cartulary.operator_recovery_journal_envelope.v2'::text),
    CONSTRAINT operator_recovery_journal_key_fingerprint_sha256_check CHECK (key_fingerprint_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT operator_recovery_journal_payload_sha256_check CHECK (payload_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT operator_recovery_journal_result_check CHECK (result = ANY (ARRAY['started'::text, 'succeeded'::text, 'failed'::text, 'no_op'::text])),
    CONSTRAINT operator_recovery_journal_sealed_payload_check CHECK (octet_length(sealed_payload) >= 62 AND octet_length(sealed_payload) <= 16777277 AND get_byte(sealed_payload, 0) = 1),
    CONSTRAINT operator_recovery_journal_operation_check CHECK (operation = ANY (ARRAY['backup_create'::text, 'backup_prune'::text, 'backup_export_latest'::text, 'restore_latest'::text, 'restore_bundle'::text, 'restore_verify_latest'::text, 'restore_verify_due'::text]))
);
REVOKE ALL ON TABLE public.operator_recovery_journal FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.operator_recovery_journal TO cartulary_recovery;
REVOKE ALL ON TYPE public.operator_recovery_journal FROM PUBLIC;
CREATE INDEX operator_recovery_journal_backup_set_idx ON public.operator_recovery_journal USING btree (backup_set_id, created_at DESC) WHERE (backup_set_id IS NOT NULL);
CREATE INDEX operator_recovery_journal_operation_created_idx ON public.operator_recovery_journal USING btree (operation, created_at DESC, operation_id);

CREATE TABLE public.recovery_target_state (
    singleton boolean NOT NULL DEFAULT true,
    schema_id text NOT NULL,
    state text NOT NULL,
    revision bigint NOT NULL,
    target_generation_id uuid,
    purpose text,
    operation text,
    operation_id uuid,
    attempt_id text,
    backup_set_id uuid,
    recovery_state_catalog_sha256 text,
    codec_registry_sha256 text,
    database_sha256 text,
    object_store_sha256 text,
    reference_pack_storage_sha256 text,
    export_outputs_sha256 text,
    completion_evidence_sha256 text,
    CONSTRAINT recovery_target_state_pkey PRIMARY KEY (singleton),
    CONSTRAINT recovery_target_state_singleton_check CHECK (singleton),
    CONSTRAINT recovery_target_state_schema_check CHECK (schema_id = 'cartulary.recovery_target_state.v1'),
    CONSTRAINT recovery_target_state_revision_check CHECK (revision > 0),
    CONSTRAINT recovery_target_state_state_check CHECK (
        state IN ('unproven', 'initialized', 'verification_ready', 'restoring', 'complete', 'resetting')
    ),
    CONSTRAINT recovery_target_state_purpose_check CHECK (
        purpose IS NULL OR purpose IN ('restore_target', 'restore_verification_target')
    ),
    CONSTRAINT recovery_target_state_operation_check CHECK (
        operation IS NULL OR operation IN ('restore_latest', 'restore_bundle', 'restore_verify_latest', 'restore_verify_due')
    ),
    CONSTRAINT recovery_target_state_uuid_check CHECK (
        (target_generation_id IS NULL OR target_generation_id <> '00000000-0000-0000-0000-000000000000'::uuid)
        AND (operation_id IS NULL OR operation_id <> '00000000-0000-0000-0000-000000000000'::uuid)
        AND (backup_set_id IS NULL OR backup_set_id <> '00000000-0000-0000-0000-000000000000'::uuid)
    ),
    CONSTRAINT recovery_target_state_hash_check CHECK (
        (recovery_state_catalog_sha256 IS NULL OR recovery_state_catalog_sha256 ~ '^[0-9a-f]{64}$')
        AND (codec_registry_sha256 IS NULL OR codec_registry_sha256 ~ '^[0-9a-f]{64}$')
        AND (database_sha256 IS NULL OR database_sha256 ~ '^[0-9a-f]{64}$')
        AND (object_store_sha256 IS NULL OR object_store_sha256 ~ '^[0-9a-f]{64}$')
        AND (reference_pack_storage_sha256 IS NULL OR reference_pack_storage_sha256 ~ '^[0-9a-f]{64}$')
        AND (export_outputs_sha256 IS NULL OR export_outputs_sha256 ~ '^[0-9a-f]{64}$')
        AND (completion_evidence_sha256 IS NULL OR completion_evidence_sha256 ~ '^[0-9a-f]{64}$')
    ),
    CONSTRAINT recovery_target_state_attempt_check CHECK (
        attempt_id IS NULL OR (length(attempt_id) <= 160 AND attempt_id ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]*$')
    ),
    CONSTRAINT recovery_target_state_phase_check CHECK (
        (
            state IN ('unproven', 'initialized')
            AND target_generation_id IS NULL AND purpose IS NULL AND operation IS NULL
            AND operation_id IS NULL AND attempt_id IS NULL AND backup_set_id IS NULL
            AND recovery_state_catalog_sha256 IS NULL AND codec_registry_sha256 IS NULL
            AND database_sha256 IS NULL AND object_store_sha256 IS NULL
            AND reference_pack_storage_sha256 IS NULL AND export_outputs_sha256 IS NULL
            AND completion_evidence_sha256 IS NULL
        ) OR (
            state IN ('verification_ready', 'resetting')
            AND target_generation_id IS NOT NULL AND purpose IS NOT NULL
            AND purpose = 'restore_verification_target'
            AND database_sha256 IS NOT NULL AND object_store_sha256 IS NOT NULL
            AND reference_pack_storage_sha256 IS NOT NULL AND export_outputs_sha256 IS NOT NULL
            AND operation IS NULL AND operation_id IS NULL AND attempt_id IS NULL AND backup_set_id IS NULL
            AND recovery_state_catalog_sha256 IS NULL AND codec_registry_sha256 IS NULL
            AND completion_evidence_sha256 IS NULL
        ) OR (
            state IN ('restoring', 'complete')
            AND target_generation_id IS NOT NULL AND purpose IS NOT NULL
            AND operation IS NOT NULL AND operation_id IS NOT NULL AND backup_set_id IS NOT NULL
            AND recovery_state_catalog_sha256 IS NOT NULL AND codec_registry_sha256 IS NOT NULL
            AND database_sha256 IS NOT NULL AND object_store_sha256 IS NOT NULL
            AND reference_pack_storage_sha256 IS NOT NULL AND export_outputs_sha256 IS NOT NULL
            AND (
                (purpose = 'restore_target' AND operation IN ('restore_latest', 'restore_bundle') AND attempt_id IS NULL)
                OR (purpose = 'restore_verification_target' AND operation = 'restore_verify_latest' AND attempt_id IS NULL)
                OR (purpose = 'restore_verification_target' AND operation = 'restore_verify_due' AND attempt_id IS NOT NULL)
            )
            AND (
                (state = 'restoring' AND completion_evidence_sha256 IS NULL)
                OR (state = 'complete' AND completion_evidence_sha256 IS NOT NULL)
            )
        )
    )
);
REVOKE ALL ON TABLE public.recovery_target_state FROM PUBLIC;
GRANT SELECT ON TABLE public.recovery_target_state TO cartulary_runtime;
GRANT SELECT, UPDATE ON TABLE public.recovery_target_state TO cartulary_recovery;
REVOKE ALL ON TYPE public.recovery_target_state FROM PUBLIC;

-- The one row holds the restore target marker and its target generation, and is
-- seeded unissued. Restore, verification reset and capture never use this table.
CREATE TABLE public.recovery_target_marker (
    singleton boolean DEFAULT true NOT NULL,
    target_generation_id uuid,
    marker_body bytea,
    CONSTRAINT recovery_target_marker_pkey PRIMARY KEY (singleton),
    CONSTRAINT recovery_target_marker_singleton_check CHECK (singleton),
    CONSTRAINT recovery_target_marker_issued_check CHECK (
        (target_generation_id IS NULL AND marker_body IS NULL)
        OR (
            target_generation_id IS NOT NULL
            AND target_generation_id <> '00000000-0000-0000-0000-000000000000'::uuid
            AND marker_body IS NOT NULL
            AND octet_length(marker_body) BETWEEN 2 AND 65536
        )
    )
);
REVOKE ALL ON TABLE public.recovery_target_marker FROM PUBLIC;
GRANT SELECT, UPDATE ON TABLE public.recovery_target_marker TO cartulary_recovery;
REVOKE ALL ON TYPE public.recovery_target_marker FROM PUBLIC;

-- The portable journal holds the sealed intent and the terminal record of each
-- portable restore, once each. Its rows are only added.
CREATE TABLE public.recovery_portable_journal (
    recovery_portable_journal_id uuid NOT NULL,
    operation_id uuid NOT NULL,
    record_kind text NOT NULL,
    envelope_schema_id text NOT NULL,
    encryption_mode text NOT NULL,
    key_fingerprint_sha256 text NOT NULL,
    payload_sha256 text NOT NULL,
    sealed_payload bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT recovery_portable_journal_pkey PRIMARY KEY (recovery_portable_journal_id),
    CONSTRAINT recovery_portable_journal_record_key UNIQUE (operation_id, record_kind),
    CONSTRAINT recovery_portable_journal_uuid_check CHECK (
        recovery_portable_journal_id <> '00000000-0000-0000-0000-000000000000'::uuid
        AND operation_id <> '00000000-0000-0000-0000-000000000000'::uuid
    ),
    CONSTRAINT recovery_portable_journal_record_kind_check CHECK (record_kind = ANY (ARRAY['intent'::text, 'completion'::text])),
    CONSTRAINT recovery_portable_journal_envelope_schema_id_check CHECK (envelope_schema_id = 'cartulary.operator_recovery_journal_envelope.v2'::text),
    CONSTRAINT recovery_portable_journal_encryption_mode_check CHECK (encryption_mode = 'aes-256-gcm-envelope'::text),
    CONSTRAINT recovery_portable_journal_key_fingerprint_sha256_check CHECK (key_fingerprint_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT recovery_portable_journal_payload_sha256_check CHECK (payload_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT recovery_portable_journal_sealed_payload_check CHECK (octet_length(sealed_payload) >= 62 AND octet_length(sealed_payload) <= 16777277 AND get_byte(sealed_payload, 0) = 1)
);
REVOKE ALL ON TABLE public.recovery_portable_journal FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.recovery_portable_journal TO cartulary_recovery;
REVOKE ALL ON TYPE public.recovery_portable_journal FROM PUBLIC;

-- The candidate register holds each backup_set_id that backup_create allocates
-- in this database, written in the transaction that admits the operation. Prune
-- removes unpublished artifacts only under an ID in this register. Capture,
-- restore and verification reset never read or write it, so a restored database
-- never inherits the candidates of another one. Its rows are only added.
CREATE TABLE public.recovery_backup_candidates (
    backup_set_id uuid NOT NULL,
    operation_id uuid NOT NULL,
    allocated_at timestamp with time zone NOT NULL,
    CONSTRAINT recovery_backup_candidates_pkey PRIMARY KEY (backup_set_id),
    CONSTRAINT recovery_backup_candidates_operation_key UNIQUE (operation_id),
    CONSTRAINT recovery_backup_candidates_uuid_check CHECK (
        backup_set_id <> '00000000-0000-0000-0000-000000000000'::uuid
        AND operation_id <> '00000000-0000-0000-0000-000000000000'::uuid
    )
);
REVOKE ALL ON TABLE public.recovery_backup_candidates FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.recovery_backup_candidates TO cartulary_recovery;
REVOKE ALL ON TYPE public.recovery_backup_candidates FROM PUBLIC;

INSERT INTO public.recovery_target_state (schema_id, state, revision) VALUES ('cartulary.recovery_target_state.v1', 'initialized', 1);

INSERT INTO public.recovery_target_marker (singleton) VALUES (true);

-- ---- Deployment administration ----

-- A published backup set names an ID from the candidate register, which proves
-- that this database owns the artifacts of the set.
CREATE TABLE public.backup_sets (
    backup_set_id uuid DEFAULT gen_random_uuid() NOT NULL,
    consistency_point_at timestamp with time zone NOT NULL,
    postgres_restore_anchor text NOT NULL,
    object_store_restore_anchor text NOT NULL,
    postgres_artifact_key text NOT NULL,
    postgres_artifact_sha256 text NOT NULL,
    postgres_artifact_size_bytes bigint NOT NULL,
    object_store_artifact_key text NOT NULL,
    object_store_artifact_sha256 text NOT NULL,
    object_store_artifact_size_bytes bigint NOT NULL,
    integrity_manifest_key text NOT NULL,
    integrity_manifest_sha256 text NOT NULL,
    integrity_manifest_size_bytes bigint NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    retained_until timestamp with time zone NOT NULL,
    postgres_restore_anchor_retained_until timestamp with time zone NOT NULL,
    object_store_restore_anchor_retained_until timestamp with time zone NOT NULL,
    verification_state text DEFAULT 'unverified'::text NOT NULL,
    last_verified_restore_at timestamp with time zone,
    last_verification_basis_sha256 text,
    CONSTRAINT backup_sets_pkey PRIMARY KEY (backup_set_id),
    CONSTRAINT backup_sets_backup_set_id_candidate_fkey
    FOREIGN KEY (backup_set_id) REFERENCES public.recovery_backup_candidates (backup_set_id)
    ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT backup_sets_integrity_manifest_key_non_empty CHECK (btrim(integrity_manifest_key) <> ''::text),
    CONSTRAINT backup_sets_integrity_manifest_sha256_check CHECK (integrity_manifest_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT backup_sets_integrity_manifest_size_check CHECK (integrity_manifest_size_bytes > 0),
    CONSTRAINT backup_sets_last_verification_basis_sha256_check CHECK (last_verification_basis_sha256 IS NULL OR last_verification_basis_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT backup_sets_object_store_anchor_retained_until_floor_check CHECK (object_store_restore_anchor_retained_until >= (created_at + '30 days'::interval)),
    CONSTRAINT backup_sets_object_store_artifact_key_non_empty CHECK (btrim(object_store_artifact_key) <> ''::text),
    CONSTRAINT backup_sets_object_store_artifact_sha256_check CHECK (object_store_artifact_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT backup_sets_object_store_artifact_size_check CHECK (object_store_artifact_size_bytes > 0),
    CONSTRAINT backup_sets_object_store_restore_anchor_non_empty CHECK (btrim(object_store_restore_anchor) <> ''::text),
    CONSTRAINT backup_sets_postgres_anchor_retained_until_floor_check CHECK (postgres_restore_anchor_retained_until >= (created_at + '30 days'::interval)),
    CONSTRAINT backup_sets_postgres_artifact_key_non_empty CHECK (btrim(postgres_artifact_key) <> ''::text),
    CONSTRAINT backup_sets_postgres_artifact_sha256_check CHECK (postgres_artifact_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT backup_sets_postgres_artifact_size_check CHECK (postgres_artifact_size_bytes > 0),
    CONSTRAINT backup_sets_postgres_restore_anchor_non_empty CHECK (btrim(postgres_restore_anchor) <> ''::text),
    CONSTRAINT backup_sets_retained_until_floor_check CHECK (retained_until >= (created_at + '30 days'::interval)),
    CONSTRAINT backup_sets_verification_state_check CHECK (verification_state = ANY (ARRAY['unverified'::text, 'verified'::text, 'failed'::text])),
    CONSTRAINT backup_sets_verification_timestamp_check CHECK (verification_state = 'unverified'::text AND last_verified_restore_at IS NULL OR (verification_state = ANY (ARRAY['verified'::text, 'failed'::text])) AND last_verified_restore_at IS NOT NULL)
);
REVOKE ALL ON TABLE public.backup_sets FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.backup_sets TO cartulary_recovery;
REVOKE ALL ON TYPE public.backup_sets FROM PUBLIC;
CREATE INDEX backup_sets_latest_retained_idx ON public.backup_sets USING btree (consistency_point_at DESC, backup_set_id, retained_until);

CREATE TABLE public.deployment_admin_audit_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    actor_user_id uuid,
    target_user_id uuid,
    event_source text NOT NULL,
    event_kind text NOT NULL,
    before_json jsonb,
    after_json jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    reason_code text,
    client_txn_id text,
    request_id text,
    incident_id uuid,
    CONSTRAINT deployment_admin_audit_events_pkey PRIMARY KEY (id),
    CONSTRAINT deployment_admin_audit_events_actor_user_id_fkey FOREIGN KEY (actor_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT deployment_admin_audit_events_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT deployment_admin_audit_events_target_user_id_fkey FOREIGN KEY (target_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION
);
REVOKE ALL ON TABLE public.deployment_admin_audit_events FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.deployment_admin_audit_events TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.deployment_admin_audit_events TO cartulary_recovery;
REVOKE ALL ON TYPE public.deployment_admin_audit_events FROM PUBLIC;
CREATE INDEX deployment_admin_audit_events_actor_user_id_fk_idx ON public.deployment_admin_audit_events USING btree (actor_user_id);
CREATE INDEX deployment_admin_audit_events_incident_lookup_idx ON public.deployment_admin_audit_events USING btree (incident_id, created_at DESC);
CREATE INDEX deployment_admin_audit_events_target_user_id_fk_idx ON public.deployment_admin_audit_events USING btree (target_user_id);

CREATE TABLE public.deployment_bootstrap_state (
    slot text NOT NULL,
    bootstrap_schema_id text NOT NULL,
    bootstrap_artifact_id uuid NOT NULL,
    artifact_sha256 bytea NOT NULL,
    created_user_id uuid NOT NULL,
    consumed_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT deployment_bootstrap_state_pkey PRIMARY KEY (slot),
    CONSTRAINT deployment_bootstrap_state_bootstrap_artifact_id_key UNIQUE (bootstrap_artifact_id),
    CONSTRAINT deployment_bootstrap_state_created_user_id_fkey FOREIGN KEY (created_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT deployment_bootstrap_state_bootstrap_schema_id_check CHECK (bootstrap_schema_id = 'cartulary.bootstrap_admin.v1'::text),
    CONSTRAINT deployment_bootstrap_state_slot_check CHECK (slot = 'first_deployment_admin'::text)
);
REVOKE ALL ON TABLE public.deployment_bootstrap_state FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.deployment_bootstrap_state TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.deployment_bootstrap_state TO cartulary_recovery;
REVOKE ALL ON TYPE public.deployment_bootstrap_state FROM PUBLIC;
CREATE INDEX deployment_bootstrap_state_created_user_id_fk_idx ON public.deployment_bootstrap_state USING btree (created_user_id);

CREATE TABLE public.restore_verification_runs (
    restore_verification_run_id uuid DEFAULT gen_random_uuid() NOT NULL,
    backup_set_id uuid NOT NULL,
    started_at timestamp with time zone NOT NULL,
    completed_at timestamp with time zone NOT NULL,
    verification_state text NOT NULL,
    verification_basis_sha256 text NOT NULL,
    failure_reason text,
    failure_message text,
    CONSTRAINT restore_verification_runs_pkey PRIMARY KEY (restore_verification_run_id),
    CONSTRAINT restore_verification_runs_backup_set_id_fkey FOREIGN KEY (backup_set_id) REFERENCES public.backup_sets(backup_set_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT restore_verification_runs_basis_sha256_check CHECK (verification_basis_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT restore_verification_runs_completed_after_started_check CHECK (completed_at >= started_at),
    CONSTRAINT restore_verification_runs_failure_shape_check CHECK (verification_state = 'failed'::text AND failure_reason IS NOT NULL AND failure_message IS NOT NULL OR verification_state = 'verified'::text AND failure_reason IS NULL AND failure_message IS NULL),
    CONSTRAINT restore_verification_runs_state_check CHECK (verification_state = ANY (ARRAY['verified'::text, 'failed'::text]))
);
REVOKE ALL ON TABLE public.restore_verification_runs FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.restore_verification_runs TO cartulary_recovery;
REVOKE ALL ON TYPE public.restore_verification_runs FROM PUBLIC;
CREATE INDEX restore_verification_runs_backup_set_started_idx ON public.restore_verification_runs USING btree (backup_set_id, started_at DESC, restore_verification_run_id);

-- ---- Jobs ----

CREATE TABLE public.jobs (
    job_id uuid DEFAULT gen_random_uuid() NOT NULL,
    scope_kind text NOT NULL,
    incident_id uuid,
    status text NOT NULL,
    cancelable boolean NOT NULL,
    submitted_by_user_id uuid,
    submitted_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    progress_completed integer NOT NULL,
    progress_total integer,
    started_at timestamp with time zone,
    finished_at timestamp with time zone,
    retained_until timestamp with time zone,
    result_summary_json jsonb,
    error_summary_json jsonb,
    message text,
    auth_policy text DEFAULT 'submitter_or_deployment_admin'::text NOT NULL,
    handler_name text NOT NULL,
    handler_payload_json jsonb,
    handler_lease_expires_at timestamp with time zone,
    handler_last_attempted_at timestamp with time zone,
    handler_last_error text,
    extension_owner_profile_id text,
    job_kind text NOT NULL,
    extension_idempotency_identity jsonb,
    extension_idempotency_route_key text,
    extension_idempotency_scope_key text,
    extension_normalized_request_sha256 text,
    progress_unit_id text NOT NULL,
    handler_attempt_id uuid,
    handler_failure_count integer DEFAULT 0 NOT NULL,
    handler_next_attempt_at timestamp with time zone,
    expired_at timestamp with time zone,
    submitting_operator_operation_id uuid,
    CONSTRAINT jobs_pkey PRIMARY KEY (job_id),
    CONSTRAINT jobs_incident_identity_key UNIQUE (incident_id, job_id),
    CONSTRAINT jobs_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT jobs_submitted_by_user_id_fkey FOREIGN KEY (submitted_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT jobs_auth_policy_ck CHECK (scope_kind = 'incident'::text AND (auth_policy = ANY (ARRAY['incident_membership'::text, 'deployment_admin_incident_membership'::text])) OR scope_kind = 'deployment'::text AND (auth_policy = ANY (ARRAY['submitter_or_deployment_admin'::text, 'deployment_admin'::text]))),
    CONSTRAINT jobs_definition_pair_ck CHECK (job_kind IS NULL AND progress_unit_id IS NULL OR job_kind IS NOT NULL AND progress_unit_id IS NOT NULL),
    CONSTRAINT jobs_expiry_tombstone_ck CHECK (expired_at IS NULL OR (status = ANY (ARRAY['succeeded'::text, 'failed'::text, 'canceled'::text])) AND expired_at >= retained_until AND handler_payload_json IS NULL AND handler_attempt_id IS NULL AND handler_lease_expires_at IS NULL AND handler_failure_count = 0 AND handler_next_attempt_at IS NULL AND handler_last_attempted_at IS NULL AND handler_last_error IS NULL AND message IS NULL AND result_summary_json IS NULL AND error_summary_json IS NULL AND extension_idempotency_identity IS NULL AND extension_idempotency_route_key IS NULL AND extension_idempotency_scope_key IS NULL AND extension_normalized_request_sha256 IS NULL),
    CONSTRAINT jobs_extension_ownership_ck CHECK ((
        (extension_owner_profile_id IS NULL AND extension_idempotency_identity IS NULL AND extension_idempotency_route_key IS NULL AND extension_idempotency_scope_key IS NULL AND extension_normalized_request_sha256 IS NULL)
        OR (extension_owner_profile_id ~ '^[a-z][a-z0-9_]{0,127}$' AND expired_at IS NULL AND extension_normalized_request_sha256 ~ '^[0-9a-f]{64}$' AND (
            (jsonb_typeof(extension_idempotency_identity) = 'object' AND octet_length(extension_idempotency_route_key) BETWEEN 1 AND 256 AND octet_length(extension_idempotency_scope_key) BETWEEN 1 AND 512)
            OR (extension_idempotency_identity = 'null'::jsonb AND extension_idempotency_route_key IS NULL AND extension_idempotency_scope_key IS NULL)
        ))
        OR (extension_owner_profile_id ~ '^[a-z][a-z0-9_]{0,127}$' AND expired_at IS NOT NULL AND extension_idempotency_identity IS NULL AND extension_idempotency_route_key IS NULL AND extension_idempotency_scope_key IS NULL AND extension_normalized_request_sha256 IS NULL)
    ) IS TRUE),
    CONSTRAINT jobs_handler_attempt_eligibility_ck CHECK (handler_attempt_id IS NULL OR handler_next_attempt_at IS NULL),
    CONSTRAINT jobs_handler_failure_count_ck CHECK (handler_failure_count >= 0 AND handler_failure_count <= 3),
    CONSTRAINT jobs_handler_live_attempt_ck CHECK (handler_attempt_id IS NULL AND handler_lease_expires_at IS NULL OR handler_attempt_id IS NOT NULL AND handler_lease_expires_at IS NOT NULL),
    CONSTRAINT jobs_handler_name_nonempty_ck CHECK (handler_name <> ''::text),
    CONSTRAINT jobs_handler_retry_state_ck CHECK (handler_next_attempt_at IS NULL OR (status = ANY (ARRAY['running'::text, 'cancel_requested'::text]))),
    CONSTRAINT jobs_handler_terminal_attempt_ck CHECK ((status <> ALL (ARRAY['succeeded'::text, 'failed'::text, 'canceled'::text])) OR handler_attempt_id IS NULL AND handler_lease_expires_at IS NULL AND handler_next_attempt_at IS NULL),
    CONSTRAINT jobs_job_kind_nonempty_ck CHECK (job_kind <> ''::text AND length(job_kind) <= 191),
    CONSTRAINT jobs_nonterminal_definition_ck CHECK ((status = ANY (ARRAY['succeeded'::text, 'failed'::text, 'canceled'::text])) OR job_kind IS NOT NULL AND progress_unit_id IS NOT NULL),
    CONSTRAINT jobs_progress_completed_check CHECK (progress_completed >= 0),
    CONSTRAINT jobs_progress_total_check CHECK (progress_total IS NULL OR progress_total > 0),
    CONSTRAINT jobs_progress_total_ck CHECK (progress_total IS NULL OR progress_completed <= progress_total),
    CONSTRAINT jobs_progress_unit_id_shape_ck CHECK (progress_unit_id ~ '^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*){2,}\.v[1-9][0-9]*$'::text),
    CONSTRAINT jobs_scope_incident_ck CHECK (scope_kind = 'incident'::text AND incident_id IS NOT NULL OR scope_kind = 'deployment'::text AND incident_id IS NULL),
    CONSTRAINT jobs_scope_kind_check CHECK (scope_kind = ANY (ARRAY['incident'::text, 'deployment'::text])),
    CONSTRAINT jobs_status_check CHECK (status = ANY (ARRAY['queued'::text, 'running'::text, 'cancel_requested'::text, 'succeeded'::text, 'failed'::text, 'canceled'::text])),
    CONSTRAINT jobs_submitting_actor_ck CHECK (submitted_by_user_id IS NOT NULL AND submitting_operator_operation_id IS NULL OR (submitted_by_user_id IS NULL AND submitting_operator_operation_id IS NOT NULL AND submitting_operator_operation_id <> '00000000-0000-0000-0000-000000000000'::uuid AND scope_kind = 'deployment'::text AND incident_id IS NULL AND auth_policy = 'deployment_admin'::text AND extension_owner_profile_id IS NOT NULL AND (expired_at IS NOT NULL OR extension_idempotency_identity = 'null'::jsonb OR (extension_idempotency_identity ->> 'schema_id'::text) = 'cartulary.route_scoped_idempotency_identity.v2'::text AND (extension_idempotency_identity ->> 'actor_kind'::text) = 'local_operator'::text AND (extension_idempotency_identity -> 'actor_user_id'::text) = 'null'::jsonb AND (extension_idempotency_identity ->> 'operator_operation_id'::text) = submitting_operator_operation_id::text AND (extension_idempotency_identity ->> 'client_txn_id'::text) = submitting_operator_operation_id::text)) IS TRUE),
    CONSTRAINT jobs_succeeded_progress_ck CHECK (status <> 'succeeded'::text OR progress_total IS NULL OR progress_completed = progress_total),
    CONSTRAINT jobs_terminal_cancelable_ck CHECK ((status = ANY (ARRAY['cancel_requested'::text, 'succeeded'::text, 'failed'::text, 'canceled'::text])) AND cancelable = false OR (status = ANY (ARRAY['queued'::text, 'running'::text]))),
    CONSTRAINT jobs_terminal_summary_ck CHECK ((status = ANY (ARRAY['queued'::text, 'running'::text, 'cancel_requested'::text])) AND finished_at IS NULL AND retained_until IS NULL AND expired_at IS NULL AND result_summary_json IS NULL AND error_summary_json IS NULL OR (status = ANY (ARRAY['succeeded'::text, 'canceled'::text])) AND finished_at IS NOT NULL AND retained_until IS NOT NULL AND expired_at IS NULL AND result_summary_json IS NOT NULL AND error_summary_json IS NULL OR status = 'failed'::text AND finished_at IS NOT NULL AND retained_until IS NOT NULL AND expired_at IS NULL AND result_summary_json IS NULL AND error_summary_json IS NOT NULL OR (status = ANY (ARRAY['succeeded'::text, 'failed'::text, 'canceled'::text])) AND finished_at IS NOT NULL AND retained_until IS NOT NULL AND expired_at IS NOT NULL AND result_summary_json IS NULL AND error_summary_json IS NULL)
);
REVOKE ALL ON TABLE public.jobs FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.jobs TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.jobs TO cartulary_recovery;
REVOKE ALL ON TYPE public.jobs FROM PUBLIC;
CREATE INDEX jobs_expiry_candidates_idx ON public.jobs USING btree (retained_until, job_id) WHERE ((retained_until IS NOT NULL) AND (expired_at IS NULL));
CREATE INDEX jobs_extension_nonterminal_idx ON public.jobs USING btree (extension_owner_profile_id, submitted_at, job_id) WHERE ((extension_owner_profile_id IS NOT NULL) AND (status = ANY (ARRAY['queued'::text, 'running'::text, 'cancel_requested'::text])));
CREATE INDEX jobs_handler_recovery_idx ON public.jobs USING btree (handler_next_attempt_at, submitted_at, job_id) WHERE ((status = ANY (ARRAY['queued'::text, 'running'::text, 'cancel_requested'::text])) AND (handler_attempt_id IS NULL));
CREATE INDEX jobs_incident_lookup_idx ON public.jobs USING btree (incident_id, submitted_at DESC, job_id) WHERE (incident_id IS NOT NULL);
CREATE INDEX jobs_restored_nonterminal_order_idx ON public.jobs USING btree (extension_owner_profile_id, job_kind, job_id) WHERE (status = ANY (ARRAY['queued'::text, 'running'::text, 'cancel_requested'::text]));
CREATE INDEX jobs_submitted_by_lookup_idx ON public.jobs USING btree (submitted_by_user_id, submitted_at DESC, job_id);

-- ==========================================================================
-- 3. Records and revisions
-- ==========================================================================

-- ---- Records ----

CREATE TABLE public.records (
    record_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    record_type text NOT NULL,
    created_by_user_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_by_user_id uuid NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    row_version bigint DEFAULT 1 NOT NULL,
    deleted_at timestamp with time zone,
    deleted_by_user_id uuid,
    CONSTRAINT records_pkey PRIMARY KEY (record_id),
    CONSTRAINT records_incident_id_record_id_key UNIQUE (incident_id, record_id),
    CONSTRAINT records_incident_record_type_key UNIQUE (incident_id, record_id, record_type),
    CONSTRAINT records_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT records_deleted_by_user_id_fkey FOREIGN KEY (deleted_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT records_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT records_updated_by_user_id_fkey FOREIGN KEY (updated_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT records_delete_state_ck CHECK (deleted_at IS NULL AND deleted_by_user_id IS NULL OR deleted_at IS NOT NULL AND deleted_by_user_id IS NOT NULL),
    CONSTRAINT records_record_type_check CHECK (record_type = ANY (ARRAY['timeline_event'::text, 'host'::text, 'identity'::text, 'party'::text, 'indicator'::text, 'artifact'::text, 'task_request'::text, 'decision'::text, 'evidence'::text, 'assessment'::text])),
    CONSTRAINT records_row_version_check CHECK (row_version >= 1)
);
REVOKE ALL ON TABLE public.records FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.records TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.records TO cartulary_recovery;
REVOKE ALL ON TYPE public.records FROM PUBLIC;
CREATE INDEX records_active_incident_type_idx ON public.records USING btree (incident_id, record_type, updated_at DESC, record_id) WHERE (deleted_at IS NULL);
CREATE INDEX records_created_by_user_id_fk_idx ON public.records USING btree (created_by_user_id);
CREATE INDEX records_deleted_by_user_id_fk_idx ON public.records USING btree (deleted_by_user_id);
CREATE INDEX records_updated_by_user_id_fk_idx ON public.records USING btree (updated_by_user_id);

-- ---- Revisions ----

CREATE TABLE public.change_sets (
    change_set_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    actor_user_id uuid NOT NULL,
    source text NOT NULL,
    reason text,
    client_txn_id text,
    request_id text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    actor_import_contexts jsonb DEFAULT '[]'::jsonb NOT NULL,
    history_order bigint,
    CONSTRAINT change_sets_pkey PRIMARY KEY (change_set_id),
    CONSTRAINT change_sets_incident_history_order_key UNIQUE (incident_id, history_order),
    CONSTRAINT change_sets_actor_user_id_fkey FOREIGN KEY (actor_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT change_sets_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT change_sets_actor_import_contexts_array_ck
        CHECK (jsonb_typeof(actor_import_contexts) = 'array'),
    CONSTRAINT change_sets_history_order_positive_ck CHECK (history_order > 0)
);
REVOKE ALL ON TABLE public.change_sets FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.change_sets TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.change_sets TO cartulary_recovery;
REVOKE ALL ON TYPE public.change_sets FROM PUBLIC;
CREATE INDEX change_sets_actor_user_id_fk_idx ON public.change_sets USING btree (actor_user_id);
CREATE INDEX change_sets_incident_lookup_idx ON public.change_sets USING btree (incident_id, created_at DESC, change_set_id DESC);

CREATE TABLE public.revision_history_orders (
    incident_id uuid NOT NULL,
    last_order bigint NOT NULL,
    CONSTRAINT revision_history_orders_pkey PRIMARY KEY (incident_id),
    CONSTRAINT revision_history_orders_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT revision_history_orders_positive_ck CHECK (last_order > 0)
);
REVOKE ALL ON TABLE public.revision_history_orders FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.revision_history_orders TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.revision_history_orders TO cartulary_recovery;
REVOKE ALL ON TYPE public.revision_history_orders FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.change_set_mutations_history_ids_are_canonical(candidate uuid[])
 RETURNS boolean
 LANGUAGE sql
 IMMUTABLE PARALLEL SAFE STRICT
 SET search_path = pg_catalog, public
AS $$
    SELECT
        COALESCE(array_ndims(candidate), 1) = 1
        AND array_position(candidate, NULL::uuid) IS NULL
        AND array_position(candidate, '00000000-0000-0000-0000-000000000000'::uuid) IS NULL
        AND candidate = ARRAY(
            SELECT DISTINCT member
              FROM unnest(candidate) AS values_row(member)
             ORDER BY member
        );
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.change_set_mutations_history_ids_are_canonical(candidate uuid[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.change_set_mutations_history_ids_are_canonical(candidate uuid[]) TO cartulary_runtime, cartulary_recovery;

CREATE TABLE public.change_set_mutations (
    change_set_id uuid NOT NULL,
    sequence_no integer NOT NULL,
    target_kind text NOT NULL,
    target_id text NOT NULL,
    operation_kind text NOT NULL,
    before_version_id text,
    after_version_id text,
    before_value jsonb,
    after_value jsonb,
    history_record_ids uuid[] NOT NULL,
    history_entry_record_ids uuid[] NOT NULL,
    CONSTRAINT change_set_mutations_pkey PRIMARY KEY (change_set_id, sequence_no),
    CONSTRAINT change_set_mutations_change_set_id_fkey FOREIGN KEY (change_set_id) REFERENCES public.change_sets(change_set_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT change_set_mutations_history_entry_record_ids_ck CHECK (public.change_set_mutations_history_ids_are_canonical(history_entry_record_ids)),
    CONSTRAINT change_set_mutations_history_entry_subset_ck CHECK (history_entry_record_ids <@ history_record_ids),
    CONSTRAINT change_set_mutations_history_record_ids_ck CHECK (public.change_set_mutations_history_ids_are_canonical(history_record_ids))
);
REVOKE ALL ON TABLE public.change_set_mutations FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.change_set_mutations TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.change_set_mutations TO cartulary_recovery;
REVOKE ALL ON TYPE public.change_set_mutations FROM PUBLIC;
CREATE INDEX change_set_mutations_history_record_ids_idx ON public.change_set_mutations USING gin (history_record_ids);
CREATE INDEX change_set_mutations_target_lookup_idx ON public.change_set_mutations USING btree (target_kind, target_id);

CREATE TABLE public.record_history_entry_refs (
    history_entry_ref text NOT NULL,
    record_id uuid NOT NULL,
    change_set_id uuid NOT NULL,
    mutation_sequence_no integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT record_history_entry_refs_pkey PRIMARY KEY (history_entry_ref),
    CONSTRAINT record_history_entry_refs_record_id_change_set_id_mutation__key UNIQUE (record_id, change_set_id, mutation_sequence_no),
    CONSTRAINT record_history_entry_refs_change_set_id_fkey FOREIGN KEY (change_set_id) REFERENCES public.change_sets(change_set_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT record_history_entry_refs_change_set_id_mutation_sequence__fkey FOREIGN KEY (change_set_id, mutation_sequence_no) REFERENCES public.change_set_mutations(change_set_id, sequence_no) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT record_history_entry_refs_record_id_fkey FOREIGN KEY (record_id) REFERENCES public.records(record_id) ON DELETE CASCADE ON UPDATE NO ACTION
);
REVOKE ALL ON TABLE public.record_history_entry_refs FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.record_history_entry_refs TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.record_history_entry_refs TO cartulary_recovery;
REVOKE ALL ON TYPE public.record_history_entry_refs FROM PUBLIC;
CREATE INDEX record_history_entry_refs_change_set_id_mutation_seque_824b16fa ON public.record_history_entry_refs USING btree (change_set_id, mutation_sequence_no);

CREATE SEQUENCE public.record_revisions_revision_id_seq AS bigint START WITH 1 INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 CACHE 1 NO CYCLE;
REVOKE ALL ON SEQUENCE public.record_revisions_revision_id_seq FROM PUBLIC;
GRANT USAGE ON SEQUENCE public.record_revisions_revision_id_seq TO cartulary_runtime;
GRANT SELECT, UPDATE, USAGE ON SEQUENCE public.record_revisions_revision_id_seq TO cartulary_recovery;

CREATE TABLE public.record_revisions (
    revision_id bigint DEFAULT nextval('record_revisions_revision_id_seq'::regclass) NOT NULL,
    change_set_id uuid NOT NULL,
    record_id uuid NOT NULL,
    row_version bigint NOT NULL,
    before_json jsonb,
    after_json jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT record_revisions_pkey PRIMARY KEY (revision_id),
    CONSTRAINT record_revisions_record_id_row_version_key UNIQUE (record_id, row_version),
    CONSTRAINT record_revisions_change_set_id_fkey FOREIGN KEY (change_set_id) REFERENCES public.change_sets(change_set_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT record_revisions_record_id_fkey FOREIGN KEY (record_id) REFERENCES public.records(record_id) ON DELETE CASCADE ON UPDATE NO ACTION
);
ALTER SEQUENCE public.record_revisions_revision_id_seq OWNED BY public.record_revisions.revision_id;
REVOKE ALL ON TABLE public.record_revisions FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.record_revisions TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.record_revisions TO cartulary_recovery;
REVOKE ALL ON TYPE public.record_revisions FROM PUBLIC;
CREATE INDEX record_revisions_change_set_id_fk_idx ON public.record_revisions USING btree (change_set_id);
CREATE INDEX record_revisions_record_lookup_idx ON public.record_revisions USING btree (record_id, row_version DESC);

CREATE TABLE public.record_revision_conflict_facts (
    revision_id bigint NOT NULL,
    field_key text NOT NULL,
    before_present boolean NOT NULL,
    before_value jsonb,
    after_present boolean NOT NULL,
    after_value jsonb,
    CONSTRAINT record_revision_conflict_facts_pkey PRIMARY KEY (revision_id, field_key),
    CONSTRAINT record_revision_conflict_facts_revision_id_fkey FOREIGN KEY (revision_id) REFERENCES public.record_revisions(revision_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT record_revision_conflict_facts_after_value_ck CHECK (after_present = (after_value IS NOT NULL)),
    CONSTRAINT record_revision_conflict_facts_before_value_ck CHECK (before_present = (before_value IS NOT NULL)),
    CONSTRAINT record_revision_conflict_facts_field_key_ck CHECK (field_key = btrim(field_key) AND field_key <> ''::text),
    CONSTRAINT record_revision_conflict_facts_presence_ck CHECK (before_present OR after_present)
);
REVOKE ALL ON TABLE public.record_revision_conflict_facts FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.record_revision_conflict_facts TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.record_revision_conflict_facts TO cartulary_recovery;
REVOKE ALL ON TYPE public.record_revision_conflict_facts FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.revisions_incident_bundle_sequence_begin_v1()
 RETURNS bigint
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
DECLARE
    original_next bigint;
BEGIN
    SELECT sequence_state.last_value +
           CASE WHEN sequence_state.is_called THEN sequence_catalog.seqincrement ELSE 0 END
      INTO STRICT original_next
      FROM public.record_revisions_revision_id_seq AS sequence_state
      JOIN pg_catalog.pg_sequence AS sequence_catalog
        ON sequence_catalog.seqrelid =
           'public.record_revisions_revision_id_seq'::pg_catalog.regclass;

    IF original_next < 1 THEN
        RAISE EXCEPTION USING
            ERRCODE = '22003',
            MESSAGE = 'record revision sequence has an invalid next value';
    END IF;

    EXECUTE pg_catalog.format(
        'ALTER SEQUENCE public.record_revisions_revision_id_seq RESTART WITH %s',
        original_next
    );
    RETURN original_next;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.revisions_incident_bundle_sequence_begin_v1() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.revisions_incident_bundle_sequence_begin_v1() TO cartulary_runtime, cartulary_recovery;

-- +goose StatementBegin
CREATE FUNCTION public.revisions_incident_bundle_sequence_finish_v1(original_next bigint)
 RETURNS bigint
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
DECLARE
    imported_max bigint;
    repaired_next bigint;
BEGIN
    IF original_next < 1 THEN
        RAISE EXCEPTION USING
            ERRCODE = '22003',
            MESSAGE = 'record revision sequence original next value is invalid';
    END IF;

    SELECT max(revision_id)
      INTO imported_max
      FROM public.record_revisions;

    IF imported_max = 9223372036854775807 THEN
        RAISE EXCEPTION USING
            ERRCODE = '22003',
            MESSAGE = 'record revision sequence is exhausted';
    END IF;

    repaired_next := greatest(
        original_next,
        CASE WHEN imported_max IS NULL THEN 1::bigint ELSE imported_max + 1 END
    );
    EXECUTE pg_catalog.format(
        'ALTER SEQUENCE public.record_revisions_revision_id_seq RESTART WITH %s',
        repaired_next
    );
    RETURN repaired_next;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.revisions_incident_bundle_sequence_finish_v1(original_next bigint) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.revisions_incident_bundle_sequence_finish_v1(original_next bigint) TO cartulary_runtime, cartulary_recovery;

-- One deferred event per inserted change set. The allocator upsert takes the
-- incident's row lock at commit and holds it until transaction end. A row
-- removed earlier in the transaction allocates nothing. An explicit portable
-- order only raises the high water. Exhaustion fails the commit; never wrap.
-- +goose StatementBegin
CREATE FUNCTION public.revisions_allocate_history_order_v2() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog, public AS $$
DECLARE
    assigned bigint;
    allocated bigint;
BEGIN
    SELECT history_order INTO assigned
      FROM public.change_sets
     WHERE change_set_id = NEW.change_set_id;
    IF NOT FOUND THEN
        RETURN NULL;
    END IF;
    IF assigned IS NOT NULL THEN
        INSERT INTO public.revision_history_orders AS allocator (incident_id, last_order)
        VALUES (NEW.incident_id, assigned)
        ON CONFLICT (incident_id) DO UPDATE
          SET last_order = GREATEST(allocator.last_order, EXCLUDED.last_order);
        RETURN NULL;
    END IF;
    INSERT INTO public.revision_history_orders AS allocator (incident_id, last_order)
    VALUES (NEW.incident_id, 1)
    ON CONFLICT (incident_id) DO UPDATE
      SET last_order = allocator.last_order + 1
      WHERE allocator.last_order < 9223372036854775807
    RETURNING allocator.last_order INTO allocated;
    IF allocated IS NULL THEN
        RAISE EXCEPTION 'revision history order is exhausted'
            USING ERRCODE = 'numeric_value_out_of_range';
    END IF;
    UPDATE public.change_sets
       SET history_order = allocated
     WHERE change_set_id = NEW.change_set_id;
    RETURN NULL;
END $$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.revisions_allocate_history_order_v2() FROM PUBLIC;

-- Recovery loads change sets with triggers disabled, so the commit-time
-- allocator never runs for restored rows. This Revisions-owned predicate lets
-- Recovery prove the restored chronology before commit: every change set has a
-- history order, and each incident's allocator covers its greatest order.
-- +goose StatementBegin
CREATE FUNCTION public.revisions_history_order_is_valid_v1()
RETURNS boolean LANGUAGE sql STABLE SET search_path = pg_catalog, public AS $$
 SELECT NOT EXISTS (SELECT 1 FROM public.change_sets WHERE history_order IS NULL)
 AND NOT EXISTS (
   SELECT 1
     FROM (SELECT incident_id, max(history_order) AS high_water
             FROM public.change_sets
            GROUP BY incident_id) AS restored
     LEFT JOIN public.revision_history_orders AS allocator USING (incident_id)
    WHERE allocator.last_order IS NULL OR allocator.last_order < restored.high_water
 );
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.revisions_history_order_is_valid_v1() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.revisions_history_order_is_valid_v1() TO cartulary_recovery;

CREATE CONSTRAINT TRIGGER change_sets_allocate_history_order
AFTER INSERT ON public.change_sets
DEFERRABLE INITIALLY DEFERRED FOR EACH ROW
EXECUTE FUNCTION public.revisions_allocate_history_order_v2();

-- ==========================================================================
-- 4. Parties, timeline and entities
-- ==========================================================================

-- ---- Parties ----

-- +goose StatementBegin
CREATE FUNCTION public.parties_normalize_active_key_v1(key_kind text, raw_value text)
 RETURNS text
 LANGUAGE plpgsql
 IMMUTABLE PARALLEL SAFE
 SET search_path = pg_catalog, public
AS $$
DECLARE
    candidate text;
    codepoint integer;
    character_ordinal integer;
BEGIN
    IF raw_value IS NULL OR key_kind NOT IN ('primary_email', 'external_ref') THEN
        RETURN NULL;
    END IF;
    candidate := normalize(public.parties_trim_unicode_space_v1(raw_value), NFC);
    IF candidate = '' THEN
        RETURN NULL;
    END IF;
    IF (key_kind = 'primary_email' AND char_length(candidate) > 320)
        OR (key_kind = 'external_ref' AND char_length(candidate) > 1024) THEN
        RETURN NULL;
    END IF;
    FOR character_ordinal IN 1..char_length(candidate) LOOP
        codepoint := ascii(substring(candidate FROM character_ordinal FOR 1));
        IF codepoint BETWEEN 0 AND 31 OR codepoint BETWEEN 127 AND 159 THEN
            RETURN NULL;
        END IF;
    END LOOP;
    IF key_kind = 'primary_email' THEN
        IF candidate !~ '^[^[:space:]@]+@[^[:space:]@]+$' THEN
            RETURN NULL;
        END IF;
        RETURN lower(candidate COLLATE "C");
    END IF;
    RETURN candidate;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.parties_normalize_active_key_v1(key_kind text, raw_value text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.parties_normalize_active_key_v1(key_kind text, raw_value text) TO cartulary_runtime, cartulary_recovery;

CREATE TABLE public.parties (
    record_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    display_name text,
    party_kind text,
    organization_name text,
    role_title text,
    primary_email text,
    timezone_name text,
    external_ref text,
    notes text,
    CONSTRAINT parties_pkey PRIMARY KEY (record_id),
    CONSTRAINT parties_incident_identity_key UNIQUE (incident_id, record_id),
    CONSTRAINT parties_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT parties_record_envelope_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT parties_external_ref_claim_value_ck CHECK (external_ref IS NULL OR public.parties_normalize_active_key_v1('external_ref'::text, external_ref) IS NOT NULL),
    CONSTRAINT parties_primary_email_claim_value_ck CHECK (primary_email IS NULL OR public.parties_normalize_active_key_v1('primary_email'::text, primary_email) IS NOT NULL)
);
REVOKE ALL ON TABLE public.parties FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.parties TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.parties TO cartulary_recovery;
REVOKE ALL ON TYPE public.parties FROM PUBLIC;
CREATE INDEX parties_incident_display_name_idx ON public.parties USING btree (incident_id, display_name, record_id);

CREATE TABLE public.party_active_key_claims (
    incident_id uuid NOT NULL,
    key_kind text NOT NULL,
    normalized_value text NOT NULL,
    party_record_id uuid NOT NULL,
    CONSTRAINT party_active_key_claims_pkey PRIMARY KEY (incident_id, key_kind, normalized_value),
    CONSTRAINT party_active_key_claims_record_key_unique UNIQUE (incident_id, party_record_id, key_kind),
    CONSTRAINT party_active_key_claims_record_envelope_fkey FOREIGN KEY (incident_id, party_record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT party_active_key_claims_key_kind_ck CHECK (key_kind = ANY (ARRAY['primary_email'::text, 'external_ref'::text])),
    CONSTRAINT party_active_key_claims_value_ck CHECK (normalized_value <> ''::text AND public.parties_normalize_active_key_v1(key_kind, normalized_value) = normalized_value)
);
REVOKE ALL ON TABLE public.party_active_key_claims FROM PUBLIC;
GRANT SELECT ON TABLE public.party_active_key_claims TO cartulary_runtime;
GRANT SELECT, TRUNCATE ON TABLE public.party_active_key_claims TO cartulary_recovery;
REVOKE ALL ON TYPE public.party_active_key_claims FROM PUBLIC;
CREATE INDEX party_active_key_claims_record_lookup_idx ON public.party_active_key_claims USING btree (party_record_id, key_kind, normalized_value);

-- +goose StatementBegin
CREATE FUNCTION public.parties_trim_unicode_space_v1(candidate text)
 RETURNS text
 LANGUAGE sql
 IMMUTABLE PARALLEL SAFE STRICT
 SET search_path = pg_catalog, public
RETURN btrim(candidate, ((((((((((((((((((((((((chr(9) || chr(10)) || chr(11)) || chr(12)) || chr(13)) || chr(32)) || chr(133)) || chr(160)) || chr(5760)) || chr(8192)) || chr(8193)) || chr(8194)) || chr(8195)) || chr(8196)) || chr(8197)) || chr(8198)) || chr(8199)) || chr(8200)) || chr(8201)) || chr(8202)) || chr(8232)) || chr(8233)) || chr(8239)) || chr(8287)) || chr(12288)));
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.parties_trim_unicode_space_v1(candidate text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.parties_trim_unicode_space_v1(candidate text) TO cartulary_runtime, cartulary_recovery;

-- +goose StatementBegin
CREATE FUNCTION public.parties_sync_active_key_claims_v1()
 RETURNS trigger
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
BEGIN
    IF pg_catalog.current_setting(
        'cartulary.parties_defer_active_key_claims',
        true
    ) = 'on' THEN
        RETURN COALESCE(NEW, OLD);
    END IF;
    IF TG_OP = 'DELETE' THEN
        PERFORM public.parties_refresh_active_key_claims_v1(OLD.record_id);
        RETURN OLD;
    END IF;
    IF TG_OP = 'UPDATE' AND OLD.record_id IS DISTINCT FROM NEW.record_id THEN
        PERFORM public.parties_refresh_active_key_claims_v1(OLD.record_id);
    END IF;
    PERFORM public.parties_refresh_active_key_claims_v1(NEW.record_id);
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.parties_sync_active_key_claims_v1() FROM PUBLIC;

-- Key claims are kept for a set of Parties with one statement. Each helper takes
-- a record array and matches it with = ANY, so no plan reads a Party outside the
-- set. The refresh for one record passes a set of one.
-- +goose StatementBegin
CREATE FUNCTION public.parties_expected_active_key_claims_v2(target_party_record_ids uuid[])
 RETURNS TABLE(incident_id uuid, key_kind text, normalized_value text, party_record_id uuid)
 LANGUAGE sql
 STABLE
 SET search_path = pg_catalog, public
AS $$
    SELECT p.incident_id,
           candidate.key_kind,
           public.parties_normalize_active_key_v1(
               candidate.key_kind,
               candidate.raw_value
           ) AS normalized_value,
           p.record_id AS party_record_id
      FROM public.parties p
      JOIN public.records r
        ON r.record_id = p.record_id
       AND r.incident_id = p.incident_id
       AND r.record_type = 'party'
      CROSS JOIN LATERAL (VALUES
          ('primary_email'::text, p.primary_email),
          ('external_ref'::text, p.external_ref)
      ) AS candidate(key_kind, raw_value)
     WHERE r.deleted_at IS NULL
       AND candidate.raw_value IS NOT NULL
       AND p.record_id = ANY(target_party_record_ids)
     ORDER BY p.incident_id,
              candidate.key_kind COLLATE "C",
              public.parties_normalize_active_key_v1(
                  candidate.key_kind,
                  candidate.raw_value
              ) COLLATE "C",
              p.record_id
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.parties_expected_active_key_claims_v2(target_party_record_ids uuid[]) FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.parties_release_active_key_claims_v2(target_party_record_ids uuid[])
 RETURNS bigint
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
DECLARE
    released_count bigint;
BEGIN
    DELETE FROM public.party_active_key_claims
     WHERE party_record_id = ANY(target_party_record_ids);
    GET DIAGNOSTICS released_count = ROW_COUNT;
    RETURN released_count;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.parties_release_active_key_claims_v2(target_party_record_ids uuid[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.parties_release_active_key_claims_v2(target_party_record_ids uuid[]) TO cartulary_runtime;

-- +goose StatementBegin
CREATE FUNCTION public.parties_refresh_active_key_claims_v2(target_party_record_ids uuid[])
 RETURNS bigint
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
DECLARE
    refreshed_count bigint;
BEGIN
    DELETE FROM public.party_active_key_claims
     WHERE party_record_id = ANY(target_party_record_ids);
    INSERT INTO public.party_active_key_claims (
        incident_id,
        key_kind,
        normalized_value,
        party_record_id
    )
    SELECT expected.incident_id,
           expected.key_kind,
           expected.normalized_value,
           expected.party_record_id
      FROM public.parties_expected_active_key_claims_v2(
          target_party_record_ids
      ) expected
     ORDER BY expected.incident_id, expected.key_kind COLLATE "C",
              expected.normalized_value COLLATE "C";
    GET DIAGNOSTICS refreshed_count = ROW_COUNT;
    RETURN refreshed_count;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.parties_refresh_active_key_claims_v2(target_party_record_ids uuid[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.parties_refresh_active_key_claims_v2(target_party_record_ids uuid[]) TO cartulary_runtime;

-- +goose StatementBegin
CREATE FUNCTION public.parties_refresh_active_key_claims_v1(target_party_record_id uuid)
 RETURNS bigint
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
    SELECT public.parties_refresh_active_key_claims_v2(ARRAY[target_party_record_id])
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.parties_refresh_active_key_claims_v1(target_party_record_id uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.parties_refresh_active_key_claims_v1(target_party_record_id uuid) TO cartulary_runtime;

-- +goose StatementBegin
CREATE FUNCTION public.parties_rebuild_active_key_claims_v1()
 RETURNS bigint
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
DECLARE
    rebuilt_count bigint;
BEGIN
    LOCK TABLE public.records IN SHARE MODE;
    LOCK TABLE public.parties IN SHARE MODE;
    LOCK TABLE public.party_active_key_claims IN EXCLUSIVE MODE;
    DELETE FROM public.party_active_key_claims;
    INSERT INTO public.party_active_key_claims (
        incident_id,
        key_kind,
        normalized_value,
        party_record_id
    )
    SELECT incident_id, key_kind, normalized_value, party_record_id
      FROM public.parties_expected_active_key_claims_v2(ARRAY(SELECT record_id FROM public.parties))
     ORDER BY incident_id, key_kind COLLATE "C", normalized_value COLLATE "C";
    GET DIAGNOSTICS rebuilt_count = ROW_COUNT;
    RETURN rebuilt_count;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.parties_rebuild_active_key_claims_v1() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.parties_rebuild_active_key_claims_v1() TO cartulary_recovery;

-- +goose StatementBegin
CREATE FUNCTION public.parties_active_key_claims_are_valid_v1()
 RETURNS boolean
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
    WITH expected AS (
        SELECT *
          FROM public.parties_expected_active_key_claims_v2(ARRAY(SELECT record_id FROM public.parties))
    ), difference AS (
        (SELECT * FROM expected
         EXCEPT
         SELECT incident_id, key_kind, normalized_value, party_record_id
           FROM public.party_active_key_claims)
        UNION ALL
        (SELECT incident_id, key_kind, normalized_value, party_record_id
           FROM public.party_active_key_claims
         EXCEPT
         SELECT * FROM expected)
    )
    SELECT NOT EXISTS (SELECT 1 FROM difference)
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.parties_active_key_claims_are_valid_v1() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.parties_active_key_claims_are_valid_v1() TO cartulary_recovery;

CREATE TRIGGER parties_sync_active_key_claims AFTER INSERT OR DELETE OR UPDATE OF record_id, incident_id, primary_email, external_ref ON public.parties FOR EACH ROW EXECUTE FUNCTION public.parties_sync_active_key_claims_v1();
ALTER TABLE public.parties ENABLE ALWAYS TRIGGER parties_sync_active_key_claims;

CREATE TRIGGER records_sync_party_active_key_claims AFTER INSERT OR DELETE OR UPDATE OF record_id, incident_id, record_type, deleted_at ON public.records FOR EACH ROW EXECUTE FUNCTION public.parties_sync_active_key_claims_v1();
ALTER TABLE public.records ENABLE ALWAYS TRIGGER records_sync_party_active_key_claims;

-- ---- Timeline ----

CREATE TABLE public.timeline_events (
    record_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    capture_state text NOT NULL,
    row_version bigint DEFAULT 1 NOT NULL,
    recorded_at timestamp with time zone DEFAULT now() NOT NULL,
    edited_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_user_id uuid NOT NULL,
    updated_by_user_id uuid NOT NULL,
    reviewed_by_user_id uuid,
    reviewed_at timestamp with time zone,
    superseded_by_user_id uuid,
    superseded_at timestamp with time zone,
    date_entered_text text,
    analyst_text text,
    mitre_stage_text text,
    device_object_text text,
    ip_address_text text,
    activity_utc_text text,
    activity_local_text text,
    raw_activity_text text,
    activity_synopsis_text text,
    data_source_text text,
    activity_utc_generated boolean DEFAULT false NOT NULL,
    activity_local_generated boolean DEFAULT false NOT NULL,
    activity_time_pair_state text DEFAULT 'disabled'::text NOT NULL,
    CONSTRAINT timeline_events_pkey PRIMARY KEY (record_id),
    CONSTRAINT timeline_events_incident_identity_key UNIQUE (incident_id, record_id),
    CONSTRAINT timeline_events_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT timeline_events_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT timeline_events_record_envelope_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT timeline_events_reviewed_by_user_id_fkey FOREIGN KEY (reviewed_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT timeline_events_superseded_by_user_id_fkey FOREIGN KEY (superseded_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT timeline_events_updated_by_user_id_fkey FOREIGN KEY (updated_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT timeline_events_activity_time_pair_state_check CHECK (activity_time_pair_state = ANY (ARRAY['disabled'::text, 'empty'::text, 'paired_generated'::text, 'paired_user_preserved'::text, 'paired_mismatch'::text, 'conversion_unavailable'::text])),
    CONSTRAINT timeline_events_capture_state_check CHECK (capture_state = ANY (ARRAY['rough'::text, 'enriched'::text, 'reviewed'::text, 'superseded'::text]))
);
REVOKE ALL ON TABLE public.timeline_events FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.timeline_events TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.timeline_events TO cartulary_recovery;
REVOKE ALL ON TYPE public.timeline_events FROM PUBLIC;
CREATE INDEX timeline_events_created_by_user_id_fk_idx ON public.timeline_events USING btree (created_by_user_id);
CREATE INDEX timeline_events_incident_lookup_idx ON public.timeline_events USING btree (incident_id, edited_at DESC, record_id);
CREATE INDEX timeline_events_reviewed_by_user_id_fk_idx ON public.timeline_events USING btree (reviewed_by_user_id);
CREATE INDEX timeline_events_superseded_by_user_id_fk_idx ON public.timeline_events USING btree (superseded_by_user_id);
CREATE INDEX timeline_events_updated_by_user_id_fk_idx ON public.timeline_events USING btree (updated_by_user_id);

CREATE TABLE public.timeline_source_provenance (
    record_id uuid NOT NULL,
    source_identity_hash bytea NOT NULL,
    source_row_ordinal integer NOT NULL,
    source_column_ordinal integer NOT NULL,
    source_kind text NOT NULL,
    source_metadata jsonb NOT NULL,
    source_header_json jsonb NOT NULL,
    raw_value text NOT NULL,
    cell_kind text,
    created_at timestamp with time zone NOT NULL,
    CONSTRAINT timeline_source_provenance_pkey PRIMARY KEY (record_id, source_identity_hash, source_row_ordinal, source_column_ordinal),
    CONSTRAINT timeline_source_provenance_record_id_fkey FOREIGN KEY (record_id) REFERENCES public.timeline_events(record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT timeline_source_provenance_cell_kind_ck CHECK (cell_kind IS NULL OR octet_length(cell_kind) >= 1 AND octet_length(cell_kind) <= 64 AND cell_kind !~ '[[:cntrl:]]'::text),
    CONSTRAINT timeline_source_provenance_header_ck CHECK (octet_length(source_header_json::text) <= 65536),
    CONSTRAINT timeline_source_provenance_identity_hash_ck CHECK (octet_length(source_identity_hash) = 32),
    CONSTRAINT timeline_source_provenance_metadata_ck CHECK (jsonb_typeof(source_metadata) = 'object'::text AND octet_length(source_metadata::text) <= 65536),
    CONSTRAINT timeline_source_provenance_ordinals_ck CHECK (source_row_ordinal >= 0 AND source_column_ordinal >= 0),
    CONSTRAINT timeline_source_provenance_raw_value_ck CHECK (octet_length(raw_value) <= 65536),
    CONSTRAINT timeline_source_provenance_source_kind_ck CHECK (octet_length(source_kind) >= 1 AND octet_length(source_kind) <= 64 AND source_kind !~ '[[:cntrl:]]'::text)
);
REVOKE ALL ON TABLE public.timeline_source_provenance FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.timeline_source_provenance TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.timeline_source_provenance TO cartulary_recovery;
REVOKE ALL ON TYPE public.timeline_source_provenance FROM PUBLIC;
CREATE INDEX idx_timeline_source_provenance_record ON public.timeline_source_provenance USING btree (record_id, source_row_ordinal, source_column_ordinal, source_identity_hash);

CREATE TABLE public.timeline_time_conversion_profiles (
    incident_id uuid NOT NULL,
    enabled boolean DEFAULT false NOT NULL,
    local_offset_minutes integer,
    local_label text,
    profile_version bigint DEFAULT 1 NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_by_user_id uuid,
    CONSTRAINT timeline_time_conversion_profiles_pkey PRIMARY KEY (incident_id),
    CONSTRAINT timeline_time_conversion_profiles_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT timeline_time_conversion_profiles_updated_by_user_id_fkey FOREIGN KEY (updated_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT timeline_time_conversion_profiles_enabled_offset_ck CHECK (enabled = false OR local_offset_minutes IS NOT NULL),
    CONSTRAINT timeline_time_conversion_profiles_local_offset_minutes_check CHECK (local_offset_minutes IS NULL OR local_offset_minutes >= '-840'::integer AND local_offset_minutes <= 840)
);
REVOKE ALL ON TABLE public.timeline_time_conversion_profiles FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.timeline_time_conversion_profiles TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.timeline_time_conversion_profiles TO cartulary_recovery;
REVOKE ALL ON TYPE public.timeline_time_conversion_profiles FROM PUBLIC;
CREATE INDEX timeline_time_conversion_profiles_updated_by_user_id_fk_idx ON public.timeline_time_conversion_profiles USING btree (updated_by_user_id);

-- ---- Entities ----

CREATE TABLE public.entity_aliases (
    entity_alias_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    record_id uuid NOT NULL,
    entity_type text NOT NULL,
    raw_text text NOT NULL,
    normalized_text text NOT NULL,
    classification text NOT NULL,
    created_by_user_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT entity_aliases_pkey PRIMARY KEY (entity_alias_id),
    CONSTRAINT entity_aliases_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT entity_aliases_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT entity_aliases_typed_record_fkey FOREIGN KEY (incident_id, record_id, entity_type) REFERENCES public.records(incident_id, record_id, record_type) ON UPDATE NO ACTION ON DELETE CASCADE DEFERRABLE INITIALLY DEFERRED,
    CONSTRAINT entity_aliases_alias_text_controls_ck CHECK (normalized_text::text !~ '[[:cntrl:]]'::text),
    CONSTRAINT entity_aliases_alias_text_length_ck CHECK (char_length(normalized_text::text) <= 256),
    CONSTRAINT entity_aliases_alias_text_nonempty_ck CHECK (normalized_text::text <> ''::text),
    CONSTRAINT entity_aliases_alias_text_storage_ck CHECK (raw_text = normalized_text::text),
    CONSTRAINT entity_aliases_classification_check CHECK (classification = 'suggestion_only'::text),
    CONSTRAINT entity_aliases_entity_type_check CHECK (entity_type = ANY (ARRAY['host'::text, 'identity'::text]))
);
REVOKE ALL ON TABLE public.entity_aliases FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.entity_aliases TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.entity_aliases TO cartulary_recovery;
REVOKE ALL ON TYPE public.entity_aliases FROM PUBLIC;
CREATE INDEX entity_aliases_created_by_user_id_fk_idx ON public.entity_aliases USING btree (created_by_user_id);
CREATE INDEX entity_aliases_typed_record_idx ON public.entity_aliases (incident_id, record_id, entity_type);
CREATE INDEX entity_aliases_lookup_idx ON public.entity_aliases USING btree
    (incident_id, entity_type, (public.cartulary_text_fold_key_v1(normalized_text) COLLATE "C"), record_id) WHERE (deleted_at IS NULL);
CREATE UNIQUE INDEX entity_aliases_record_unique_idx ON public.entity_aliases USING btree
    (record_id, entity_type, (public.cartulary_text_fold_key_v1(normalized_text) COLLATE "C")) WHERE (deleted_at IS NULL);

CREATE TABLE public.entity_mentions (
    entity_mention_id uuid DEFAULT gen_random_uuid() NOT NULL,
    source_record_id uuid NOT NULL,
    entity_type text NOT NULL,
    source_field_key text NOT NULL,
    origin_kind text NOT NULL,
    origin_locator text NOT NULL,
    raw_text text NOT NULL,
    normalized_text text NOT NULL,
    resolution_status text NOT NULL,
    row_version bigint DEFAULT 1 NOT NULL,
    ordinal integer NOT NULL,
    created_by_user_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    resolved_record_id uuid,
    resolved_by_user_id uuid,
    resolved_at timestamp with time zone,
    resolution_method text,
    CONSTRAINT entity_mentions_pkey PRIMARY KEY (entity_mention_id),
    CONSTRAINT entity_mentions_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT entity_mentions_resolved_by_user_id_fkey FOREIGN KEY (resolved_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT entity_mentions_source_record_envelope_fkey FOREIGN KEY (source_record_id) REFERENCES public.records(record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT entity_mentions_entity_type_check CHECK (entity_type = ANY (ARRAY['host'::text, 'identity'::text])),
    CONSTRAINT entity_mentions_ordinal_check CHECK (ordinal > 0),
    CONSTRAINT entity_mentions_origin_kind_ck CHECK (origin_kind = ANY (ARRAY['manual_entry'::text, 'clipboard_paste'::text, 'csv_import'::text, 'xlsx_import'::text, 'api_import'::text, 'extraction'::text, 'system'::text])),
    CONSTRAINT entity_mentions_required_text_ck CHECK (btrim(source_field_key) <> ''::text AND btrim(origin_locator) <> ''::text AND btrim(raw_text) <> ''::text AND btrim(normalized_text) <> ''::text),
    CONSTRAINT entity_mentions_resolution_status_check CHECK (resolution_status = ANY (ARRAY['unresolved'::text, 'resolved'::text, 'dismissed'::text])),
    CONSTRAINT entity_mentions_resolution_tuple_ck CHECK (resolution_status = 'resolved'::text AND resolved_record_id IS NOT NULL AND resolved_by_user_id IS NOT NULL AND resolved_at IS NOT NULL AND btrim(COALESCE(resolution_method, ''::text)) <> ''::text OR (resolution_status = ANY (ARRAY['unresolved'::text, 'dismissed'::text])) AND resolved_record_id IS NULL AND resolved_by_user_id IS NULL AND resolved_at IS NULL AND resolution_method IS NULL),
    CONSTRAINT entity_mentions_row_version_ck CHECK (row_version >= 1)
);
REVOKE ALL ON TABLE public.entity_mentions FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.entity_mentions TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.entity_mentions TO cartulary_recovery;
REVOKE ALL ON TYPE public.entity_mentions FROM PUBLIC;
CREATE INDEX entity_mentions_created_by_user_id_fk_idx ON public.entity_mentions USING btree (created_by_user_id);
CREATE INDEX entity_mentions_resolved_by_user_id_fk_idx ON public.entity_mentions USING btree (resolved_by_user_id);
CREATE INDEX entity_mentions_source_lookup_idx ON public.entity_mentions USING btree (source_record_id, source_field_key, ordinal, entity_mention_id);
CREATE INDEX entity_mentions_unresolved_lookup_idx ON public.entity_mentions USING btree (source_record_id, resolution_status, entity_type);

CREATE TABLE public.entity_preserved_identifiers (
    entity_preserved_identifier_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    record_id uuid NOT NULL,
    entity_type text NOT NULL,
    identifier_type text NOT NULL,
    raw_value text NOT NULL,
    normalized_value text NOT NULL,
    classification text NOT NULL,
    created_by_user_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT entity_preserved_identifiers_pkey PRIMARY KEY (entity_preserved_identifier_id),
    CONSTRAINT entity_preserved_identifiers_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT entity_preserved_identifiers_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT entity_preserved_identifiers_typed_record_fkey FOREIGN KEY (incident_id, record_id, entity_type) REFERENCES public.records(incident_id, record_id, record_type) ON UPDATE NO ACTION ON DELETE CASCADE DEFERRABLE INITIALLY DEFERRED,
    CONSTRAINT entity_preserved_identifiers_classification_check CHECK (classification = ANY (ARRAY['exact_match_reuse'::text, 'suggestion_only'::text, 'provenance_only'::text])),
    CONSTRAINT entity_preserved_identifiers_entity_type_check CHECK (entity_type = ANY (ARRAY['host'::text, 'identity'::text])),
    CONSTRAINT entity_preserved_identifiers_identifier_class_ck CHECK (entity_type = 'host'::text AND (identifier_type = ANY (ARRAY['aad_device_id'::text, 'fqdn'::text, 'hostname'::text])) OR entity_type = 'identity'::text AND (identifier_type = ANY (ARRAY['aad_object_id'::text, 'sid'::text, 'upn'::text, 'email'::text, 'sam_account_name'::text]))),
    CONSTRAINT entity_preserved_identifiers_value_nonempty_ck CHECK (btrim(raw_value) <> ''::text AND btrim(normalized_value) <> ''::text)
);
REVOKE ALL ON TABLE public.entity_preserved_identifiers FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.entity_preserved_identifiers TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.entity_preserved_identifiers TO cartulary_recovery;
REVOKE ALL ON TYPE public.entity_preserved_identifiers FROM PUBLIC;
CREATE INDEX entity_preserved_identifiers_created_by_user_id_fk_idx ON public.entity_preserved_identifiers USING btree (created_by_user_id);
CREATE UNIQUE INDEX entity_preserved_identifiers_record_unique_idx ON public.entity_preserved_identifiers USING btree (record_id, entity_type, identifier_type, normalized_value, classification) WHERE (deleted_at IS NULL);
CREATE INDEX entity_preserved_identifiers_typed_record_idx ON public.entity_preserved_identifiers (incident_id, record_id, entity_type);

CREATE TABLE public.hosts (
    record_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    display_name text NOT NULL,
    hostname text,
    aad_device_id text,
    fqdn text,
    entity_origin text DEFAULT 'entity_sheet'::text NOT NULL,
    seed_entity_mention_id uuid,
    host_state text NOT NULL,
    merged_into_record_id uuid,
    row_version bigint DEFAULT 1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_user_id uuid NOT NULL,
    updated_by_user_id uuid NOT NULL,
    location text,
    os_platform text,
    business_owner text,
    criticality text,
    containment_status text,
    CONSTRAINT hosts_pkey PRIMARY KEY (record_id),
    CONSTRAINT hosts_incident_identity_key UNIQUE (incident_id, record_id),
    CONSTRAINT hosts_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT hosts_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT hosts_merged_into_record_id_fkey FOREIGN KEY (incident_id, merged_into_record_id) REFERENCES public.hosts(incident_id, record_id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT hosts_record_envelope_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT hosts_seed_entity_mention_id_fkey FOREIGN KEY (seed_entity_mention_id) REFERENCES public.entity_mentions(entity_mention_id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT hosts_updated_by_user_id_fkey FOREIGN KEY (updated_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT hosts_entity_origin_core02_ck CHECK (entity_origin = ANY (ARRAY['entity_sheet'::text, 'entity_import'::text, 'created_from_mention'::text, 'system_upsert'::text])),
    CONSTRAINT hosts_host_state_check CHECK (host_state = ANY (ARRAY['stub'::text, 'canonical'::text, 'merged'::text])),
    CONSTRAINT hosts_merge_lineage_ck CHECK ((host_state = ANY (ARRAY['stub'::text, 'canonical'::text])) AND merged_into_record_id IS NULL OR host_state = 'merged'::text AND merged_into_record_id IS NOT NULL)
);
REVOKE ALL ON TABLE public.hosts FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.hosts TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.hosts TO cartulary_recovery;
REVOKE ALL ON TYPE public.hosts FROM PUBLIC;
CREATE INDEX hosts_created_by_user_id_fk_idx ON public.hosts USING btree (created_by_user_id);
CREATE INDEX hosts_incident_display_name_idx ON public.hosts USING btree (incident_id, display_name, record_id);
CREATE INDEX hosts_incident_merged_into_idx ON public.hosts USING btree (incident_id, merged_into_record_id, record_id) WHERE (merged_into_record_id IS NOT NULL);
CREATE INDEX hosts_merged_into_record_id_fk_idx ON public.hosts USING btree (merged_into_record_id);
CREATE INDEX hosts_merged_into_record_id_scope_idx ON public.hosts (incident_id, merged_into_record_id);
CREATE INDEX hosts_seed_entity_mention_id_fk_idx ON public.hosts USING btree (seed_entity_mention_id);
CREATE INDEX hosts_updated_by_user_id_fk_idx ON public.hosts USING btree (updated_by_user_id);

CREATE TABLE public.identities (
    record_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    display_name text NOT NULL,
    upn text,
    email public.citext,
    sam_account_name text,
    aad_object_id text,
    sid text,
    entity_origin text DEFAULT 'entity_sheet'::text NOT NULL,
    seed_entity_mention_id uuid,
    identity_state text NOT NULL,
    merged_into_record_id uuid,
    row_version bigint DEFAULT 1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_user_id uuid NOT NULL,
    updated_by_user_id uuid NOT NULL,
    privilege_level text,
    mfa_state text,
    reset_status text,
    CONSTRAINT identities_pkey PRIMARY KEY (record_id),
    CONSTRAINT identities_incident_identity_key UNIQUE (incident_id, record_id),
    CONSTRAINT identities_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT identities_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT identities_merged_into_record_id_fkey FOREIGN KEY (incident_id, merged_into_record_id) REFERENCES public.identities(incident_id, record_id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT identities_record_envelope_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT identities_seed_entity_mention_id_fkey FOREIGN KEY (seed_entity_mention_id) REFERENCES public.entity_mentions(entity_mention_id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT identities_updated_by_user_id_fkey FOREIGN KEY (updated_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT identities_entity_origin_core02_ck CHECK (entity_origin = ANY (ARRAY['entity_sheet'::text, 'entity_import'::text, 'created_from_mention'::text, 'system_upsert'::text])),
    CONSTRAINT identities_identity_state_check CHECK (identity_state = ANY (ARRAY['stub'::text, 'canonical'::text, 'merged'::text])),
    CONSTRAINT identities_merge_lineage_ck CHECK ((identity_state = ANY (ARRAY['stub'::text, 'canonical'::text])) AND merged_into_record_id IS NULL OR identity_state = 'merged'::text AND merged_into_record_id IS NOT NULL)
);
REVOKE ALL ON TABLE public.identities FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.identities TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.identities TO cartulary_recovery;
REVOKE ALL ON TYPE public.identities FROM PUBLIC;
CREATE INDEX identities_created_by_user_id_fk_idx ON public.identities USING btree (created_by_user_id);
CREATE INDEX identities_incident_display_name_idx ON public.identities USING btree (incident_id, display_name, record_id);
CREATE INDEX identities_incident_merged_into_idx ON public.identities USING btree (incident_id, merged_into_record_id, record_id) WHERE (merged_into_record_id IS NOT NULL);
CREATE INDEX identities_merged_into_record_id_fk_idx ON public.identities USING btree (merged_into_record_id);
CREATE INDEX identities_merged_into_record_id_scope_idx ON public.identities (incident_id, merged_into_record_id);
CREATE INDEX identities_seed_entity_mention_id_fk_idx ON public.identities USING btree (seed_entity_mention_id);
CREATE INDEX identities_updated_by_user_id_fk_idx ON public.identities USING btree (updated_by_user_id);

-- Work rows of one transaction, removed before commit.
CREATE TABLE public.entities_bundle_validation_binding (
    operation_id text NOT NULL,
    incident_id uuid NOT NULL,
    actor_id uuid NOT NULL,
    source_digest text NOT NULL,
    transaction_id xid8 DEFAULT pg_current_xact_id() NOT NULL,
    CONSTRAINT entities_bundle_validation_binding_pkey PRIMARY KEY (transaction_id),
    CONSTRAINT entities_bundle_validation_binding_tx_ck CHECK (transaction_id = pg_current_xact_id())
);
REVOKE ALL ON TABLE public.entities_bundle_validation_binding FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.entities_bundle_validation_binding TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.entities_bundle_validation_binding TO cartulary_recovery;
REVOKE ALL ON TYPE public.entities_bundle_validation_binding FROM PUBLIC;

CREATE TABLE public.entities_bundle_validation_nodes (
    kind text NOT NULL,
    id uuid NOT NULL,
    state text NOT NULL,
    transaction_id xid8 DEFAULT pg_current_xact_id() NOT NULL,
    CONSTRAINT entities_bundle_validation_nodes_pkey PRIMARY KEY (transaction_id, kind, id),
    CONSTRAINT entities_bundle_validation_nodes_tx_ck CHECK (transaction_id = pg_current_xact_id())
);
REVOKE ALL ON TABLE public.entities_bundle_validation_nodes FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.entities_bundle_validation_nodes TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.entities_bundle_validation_nodes TO cartulary_recovery;
REVOKE ALL ON TYPE public.entities_bundle_validation_nodes FROM PUBLIC;

CREATE TABLE public.entities_bundle_validation_mentions (
    id uuid NOT NULL,
    transaction_id xid8 DEFAULT pg_current_xact_id() NOT NULL,
    CONSTRAINT entities_bundle_validation_mentions_pkey PRIMARY KEY (transaction_id, id),
    CONSTRAINT entities_bundle_validation_mentions_tx_ck CHECK (transaction_id = pg_current_xact_id())
);
REVOKE ALL ON TABLE public.entities_bundle_validation_mentions FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.entities_bundle_validation_mentions TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.entities_bundle_validation_mentions TO cartulary_recovery;
REVOKE ALL ON TYPE public.entities_bundle_validation_mentions FROM PUBLIC;

CREATE TABLE public.entities_bundle_validation_associations (
    kind text NOT NULL,
    entity_type text NOT NULL,
    record_id uuid NOT NULL,
    key1 text NOT NULL,
    key2 text NOT NULL,
    key3 text NOT NULL,
    validation_row_id uuid DEFAULT gen_random_uuid() NOT NULL,
    transaction_id xid8 DEFAULT pg_current_xact_id() NOT NULL,
    CONSTRAINT entities_bundle_validation_associations_pkey PRIMARY KEY (transaction_id, validation_row_id),
    CONSTRAINT entities_bundle_validation_associations_tx_ck CHECK (transaction_id = pg_current_xact_id())
);
REVOKE ALL ON TABLE public.entities_bundle_validation_associations FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.entities_bundle_validation_associations TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.entities_bundle_validation_associations TO cartulary_recovery;
REVOKE ALL ON TYPE public.entities_bundle_validation_associations FROM PUBLIC;

CREATE TABLE public.entities_bundle_validation_claims (
    record_id uuid NOT NULL,
    entity_type text NOT NULL,
    identifier_type text NOT NULL,
    normalized_value text NOT NULL,
    transaction_id xid8 DEFAULT pg_current_xact_id() NOT NULL,
    CONSTRAINT entities_bundle_validation_claims_pkey PRIMARY KEY (transaction_id, entity_type, identifier_type, normalized_value, record_id),
    CONSTRAINT entities_bundle_validation_claims_tx_ck CHECK (transaction_id = pg_current_xact_id())
);
REVOKE ALL ON TABLE public.entities_bundle_validation_claims FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.entities_bundle_validation_claims TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.entities_bundle_validation_claims TO cartulary_recovery;
REVOKE ALL ON TYPE public.entities_bundle_validation_claims FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.entities_normalize_identifier_v1(identifier_type text, raw_value text)
 RETURNS text
 LANGUAGE plpgsql
 IMMUTABLE PARALLEL SAFE
 SET search_path = pg_catalog, public
AS $$
DECLARE
    normalized_value text;
BEGIN
    IF raw_value IS NULL OR identifier_type NOT IN (
        'aad_device_id', 'fqdn', 'hostname', 'aad_object_id',
        'sid', 'upn', 'email', 'sam_account_name'
    ) THEN
        RETURN NULL;
    END IF;
    normalized_value := normalize(
        public.entities_trim_unicode_space_v1(raw_value),
        NFC
    );
    IF normalized_value = ''
        OR NOT public.entities_source_codepoints_admitted_v1(
            normalized_value,
            true
        ) THEN
        RETURN NULL;
    END IF;
    IF identifier_type = 'sid' THEN
        RETURN translate(normalized_value, 'abcdefghijklmnopqrstuvwxyzµßàáâãäåæçèéêëìíîïðñòóôõöøùúûüýþÿāăąćĉċčďđēĕėęěĝğġģĥħĩīĭįıĳĵķĺļľŀłńņňŋōŏőœŕŗřśŝşšţťŧũūŭůűųŵŷźżžſƀƃƅƈƌƒƕƙƚƛƞơƣƥƨƭưƴƶƹƽƿǅǆǈǉǋǌǎǐǒǔǖǘǚǜǝǟǡǣǥǧǩǫǭǯǲǳǵǹǻǽǿȁȃȅȇȉȋȍȏȑȓȕȗșțȝȟȣȥȧȩȫȭȯȱȳȼȿɀɂɇɉɋɍɏɐɑɒɓɔɖɗəɛɜɠɡɣɤɥɦɨɩɪɫɬɯɱɲɵɽʀʂʃʇʈʉʊʋʌʒʝʞͅͱͳͷͻͼͽάέήίαβγδεζηθικλμνξοπρςστυφχψωϊϋόύώϐϑϕϖϗϙϛϝϟϡϣϥϧϩϫϭϯϰϱϲϳϵϸϻабвгдежзийклмнопрстуфхцчшщъыьэюяѐёђѓєѕіїјљњћќѝўџѡѣѥѧѩѫѭѯѱѳѵѷѹѻѽѿҁҋҍҏґғҕҗҙқҝҟҡңҥҧҩҫҭүұҳҵҷҹһҽҿӂӄӆӈӊӌӎӏӑӓӕӗәӛӝӟӡӣӥӧөӫӭӯӱӳӵӷӹӻӽӿԁԃԅԇԉԋԍԏԑԓԕԗԙԛԝԟԡԣԥԧԩԫԭԯաբգդեզէըթժիլխծկհձղճմյնշոչպջռսվտրցւփքօֆაბგდევზთიკლმნოპჟრსტუფქღყშჩცძწჭხჯჰჱჲჳჴჵჶჷჸჹჺჽჾჿᏸᏹᏺᏻᏼᏽᲀᲁᲂᲃᲄᲅᲆᲇᲈᲊᵹᵽᶎḁḃḅḇḉḋḍḏḑḓḕḗḙḛḝḟḡḣḥḧḩḫḭḯḱḳḵḷḹḻḽḿṁṃṅṇṉṋṍṏṑṓṕṗṙṛṝṟṡṣṥṧṩṫṭṯṱṳṵṷṹṻṽṿẁẃẅẇẉẋẍẏẑẓẕẛạảấầẩẫậắằẳẵặẹẻẽếềểễệỉịọỏốồổỗộớờởỡợụủứừửữựỳỵỷỹỻỽỿἀἁἂἃἄἅἆἇἐἑἒἓἔἕἠἡἢἣἤἥἦἧἰἱἲἳἴἵἶἷὀὁὂὃὄὅὑὓὕὗὠὡὢὣὤὥὦὧὰάὲέὴήὶίὸόὺύὼώᾀᾁᾂᾃᾄᾅᾆᾇᾐᾑᾒᾓᾔᾕᾖᾗᾠᾡᾢᾣᾤᾥᾦᾧᾰᾱᾳιῃῐῑῠῡῥῳⅎⅰⅱⅲⅳⅴⅵⅶⅷⅸⅹⅺⅻⅼⅽⅾⅿↄⓐⓑⓒⓓⓔⓕⓖⓗⓘⓙⓚⓛⓜⓝⓞⓟⓠⓡⓢⓣⓤⓥⓦⓧⓨⓩⰰⰱⰲⰳⰴⰵⰶⰷⰸⰹⰺⰻⰼⰽⰾⰿⱀⱁⱂⱃⱄⱅⱆⱇⱈⱉⱊⱋⱌⱍⱎⱏⱐⱑⱒⱓⱔⱕⱖⱗⱘⱙⱚⱛⱜⱝⱞⱟⱡⱥⱦⱨⱪⱬⱳⱶⲁⲃⲅⲇⲉⲋⲍⲏⲑⲓⲕⲗⲙⲛⲝⲟⲡⲣⲥⲧⲩⲫⲭⲯⲱⲳⲵⲷⲹⲻⲽⲿⳁⳃⳅⳇⳉⳋⳍⳏⳑⳓⳕⳗⳙⳛⳝⳟⳡⳣⳬⳮⳳⴀⴁⴂⴃⴄⴅⴆⴇⴈⴉⴊⴋⴌⴍⴎⴏⴐⴑⴒⴓⴔⴕⴖⴗⴘⴙⴚⴛⴜⴝⴞⴟⴠⴡⴢⴣⴤⴥⴧⴭꙁꙃꙅꙇꙉꙋꙍꙏꙑꙓꙕꙗꙙꙛꙝꙟꙡꙣꙥꙧꙩꙫꙭꚁꚃꚅꚇꚉꚋꚍꚏꚑꚓꚕꚗꚙꚛꜣꜥꜧꜩꜫꜭꜯꜳꜵꜷꜹꜻꜽꜿꝁꝃꝅꝇꝉꝋꝍꝏꝑꝓꝕꝗꝙꝛꝝꝟꝡꝣꝥꝧꝩꝫꝭꝯꝺꝼꝿꞁꞃꞅꞇꞌꞑꞓꞔꞗꞙꞛꞝꞟꞡꞣꞥꞧꞩꞵꞷꞹꞻꞽꞿꟁꟃꟈꟊꟍꟑꟗꟙꟛꟶꭓꭰꭱꭲꭳꭴꭵꭶꭷꭸꭹꭺꭻꭼꭽꭾꭿꮀꮁꮂꮃꮄꮅꮆꮇꮈꮉꮊꮋꮌꮍꮎꮏꮐꮑꮒꮓꮔꮕꮖꮗꮘꮙꮚꮛꮜꮝꮞꮟꮠꮡꮢꮣꮤꮥꮦꮧꮨꮩꮪꮫꮬꮭꮮꮯꮰꮱꮲꮳꮴꮵꮶꮷꮸꮹꮺꮻꮼꮽꮾꮿａｂｃｄｅｆｇｈｉｊｋｌｍｎｏｐｑｒｓｔｕｖｗｘｙｚ𐐨𐐩𐐪𐐫𐐬𐐭𐐮𐐯𐐰𐐱𐐲𐐳𐐴𐐵𐐶𐐷𐐸𐐹𐐺𐐻𐐼𐐽𐐾𐐿𐑀𐑁𐑂𐑃𐑄𐑅𐑆𐑇𐑈𐑉𐑊𐑋𐑌𐑍𐑎𐑏𐓘𐓙𐓚𐓛𐓜𐓝𐓞𐓟𐓠𐓡𐓢𐓣𐓤𐓥𐓦𐓧𐓨𐓩𐓪𐓫𐓬𐓭𐓮𐓯𐓰𐓱𐓲𐓳𐓴𐓵𐓶𐓷𐓸𐓹𐓺𐓻𐖗𐖘𐖙𐖚𐖛𐖜𐖝𐖞𐖟𐖠𐖡𐖣𐖤𐖥𐖦𐖧𐖨𐖩𐖪𐖫𐖬𐖭𐖮𐖯𐖰𐖱𐖳𐖴𐖵𐖶𐖷𐖸𐖹𐖻𐖼𐳀𐳁𐳂𐳃𐳄𐳅𐳆𐳇𐳈𐳉𐳊𐳋𐳌𐳍𐳎𐳏𐳐𐳑𐳒𐳓𐳔𐳕𐳖𐳗𐳘𐳙𐳚𐳛𐳜𐳝𐳞𐳟𐳠𐳡𐳢𐳣𐳤𐳥𐳦𐳧𐳨𐳩𐳪𐳫𐳬𐳭𐳮𐳯𐳰𐳱𐳲𐵰𐵱𐵲𐵳𐵴𐵵𐵶𐵷𐵸𐵹𐵺𐵻𐵼𐵽𐵾𐵿𐶀𐶁𐶂𐶃𐶄𐶅𑣀𑣁𑣂𑣃𑣄𑣅𑣆𑣇𑣈𑣉𑣊𑣋𑣌𑣍𑣎𑣏𑣐𑣑𑣒𑣓𑣔𑣕𑣖𑣗𑣘𑣙𑣚𑣛𑣜𑣝𑣞𑣟𖹠𖹡𖹢𖹣𖹤𖹥𖹦𖹧𖹨𖹩𖹪𖹫𖹬𖹭𖹮𖹯𖹰𖹱𖹲𖹳𖹴𖹵𖹶𖹷𖹸𖹹𖹺𖹻𖹼𖹽𖹾𖹿𞤢𞤣𞤤𞤥𞤦𞤧𞤨𞤩𞤪𞤫𞤬𞤭𞤮𞤯𞤰𞤱𞤲𞤳𞤴𞤵𞤶𞤷𞤸𞤹𞤺𞤻𞤼𞤽𞤾𞤿𞥀𞥁𞥂𞥃', 'ABCDEFGHIJKLMNOPQRSTUVWXYZΜẞÀÁÂÃÄÅÆÇÈÉÊËÌÍÎÏÐÑÒÓÔÕÖØÙÚÛÜÝÞŸĀĂĄĆĈĊČĎĐĒĔĖĘĚĜĞĠĢĤĦĨĪĬĮIĲĴĶĹĻĽĿŁŃŅŇŊŌŎŐŒŔŖŘŚŜŞŠŢŤŦŨŪŬŮŰŲŴŶŹŻŽSɃƂƄƇƋƑǶƘȽꟜȠƠƢƤƧƬƯƳƵƸƼǷǄǄǇǇǊǊǍǏǑǓǕǗǙǛƎǞǠǢǤǦǨǪǬǮǱǱǴǸǺǼǾȀȂȄȆȈȊȌȎȐȒȔȖȘȚȜȞȢȤȦȨȪȬȮȰȲȻⱾⱿɁɆɈɊɌɎⱯⱭⱰƁƆƉƊƏƐꞫƓꞬƔꟋꞍꞪƗƖꞮⱢꞭƜⱮƝƟⱤƦꟅƩꞱƮɄƱƲɅƷꞲꞰΙͰͲͶϽϾϿΆΈΉΊΑΒΓΔΕΖΗΘΙΚΛΜΝΞΟΠΡΣΣΤΥΦΧΨΩΪΫΌΎΏΒΘΦΠϏϘϚϜϞϠϢϤϦϨϪϬϮΚΡϹͿΕϷϺАБВГДЕЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯЀЁЂЃЄЅІЇЈЉЊЋЌЍЎЏѠѢѤѦѨѪѬѮѰѲѴѶѸѺѼѾҀҊҌҎҐҒҔҖҘҚҜҞҠҢҤҦҨҪҬҮҰҲҴҶҸҺҼҾӁӃӅӇӉӋӍӀӐӒӔӖӘӚӜӞӠӢӤӦӨӪӬӮӰӲӴӶӸӺӼӾԀԂԄԆԈԊԌԎԐԒԔԖԘԚԜԞԠԢԤԦԨԪԬԮԱԲԳԴԵԶԷԸԹԺԻԼԽԾԿՀՁՂՃՄՅՆՇՈՉՊՋՌՍՎՏՐՑՒՓՔՕՖᲐᲑᲒᲓᲔᲕᲖᲗᲘᲙᲚᲛᲜᲝᲞᲟᲠᲡᲢᲣᲤᲥᲦᲧᲨᲩᲪᲫᲬᲭᲮᲯᲰᲱᲲᲳᲴᲵᲶᲷᲸᲹᲺᲽᲾᲿᏰᏱᏲᏳᏴᏵВДОСТТЪѢꙊᲉꝽⱣꟆḀḂḄḆḈḊḌḎḐḒḔḖḘḚḜḞḠḢḤḦḨḪḬḮḰḲḴḶḸḺḼḾṀṂṄṆṈṊṌṎṐṒṔṖṘṚṜṞṠṢṤṦṨṪṬṮṰṲṴṶṸṺṼṾẀẂẄẆẈẊẌẎẐẒẔṠẠẢẤẦẨẪẬẮẰẲẴẶẸẺẼẾỀỂỄỆỈỊỌỎỐỒỔỖỘỚỜỞỠỢỤỦỨỪỬỮỰỲỴỶỸỺỼỾἈἉἊἋἌἍἎἏἘἙἚἛἜἝἨἩἪἫἬἭἮἯἸἹἺἻἼἽἾἿὈὉὊὋὌὍὙὛὝὟὨὩὪὫὬὭὮὯᾺΆῈΈῊΉῚΊῸΌῪΎῺΏᾈᾉᾊᾋᾌᾍᾎᾏᾘᾙᾚᾛᾜᾝᾞᾟᾨᾩᾪᾫᾬᾭᾮᾯᾸᾹᾼΙῌῘῙῨῩῬῼℲⅠⅡⅢⅣⅤⅥⅦⅧⅨⅩⅪⅫⅬⅭⅮⅯↃⒶⒷⒸⒹⒺⒻⒼⒽⒾⒿⓀⓁⓂⓃⓄⓅⓆⓇⓈⓉⓊⓋⓌⓍⓎⓏⰀⰁⰂⰃⰄⰅⰆⰇⰈⰉⰊⰋⰌⰍⰎⰏⰐⰑⰒⰓⰔⰕⰖⰗⰘⰙⰚⰛⰜⰝⰞⰟⰠⰡⰢⰣⰤⰥⰦⰧⰨⰩⰪⰫⰬⰭⰮⰯⱠȺȾⱧⱩⱫⱲⱵⲀⲂⲄⲆⲈⲊⲌⲎⲐⲒⲔⲖⲘⲚⲜⲞⲠⲢⲤⲦⲨⲪⲬⲮⲰⲲⲴⲶⲸⲺⲼⲾⳀⳂⳄⳆⳈⳊⳌⳎⳐⳒⳔⳖⳘⳚⳜⳞⳠⳢⳫⳭⳲႠႡႢႣႤႥႦႧႨႩႪႫႬႭႮႯႰႱႲႳႴႵႶႷႸႹႺႻႼႽႾႿჀჁჂჃჄჅჇჍꙀꙂꙄꙆꙈꙊꙌꙎꙐꙒꙔꙖꙘꙚꙜꙞꙠꙢꙤꙦꙨꙪꙬꚀꚂꚄꚆꚈꚊꚌꚎꚐꚒꚔꚖꚘꚚꜢꜤꜦꜨꜪꜬꜮꜲꜴꜶꜸꜺꜼꜾꝀꝂꝄꝆꝈꝊꝌꝎꝐꝒꝔꝖꝘꝚꝜꝞꝠꝢꝤꝦꝨꝪꝬꝮꝹꝻꝾꞀꞂꞄꞆꞋꞐꞒꟄꞖꞘꞚꞜꞞꞠꞢꞤꞦꞨꞴꞶꞸꞺꞼꞾꟀꟂꟇꟉꟌꟐꟖꟘꟚꟵꞳᎠᎡᎢᎣᎤᎥᎦᎧᎨᎩᎪᎫᎬᎭᎮᎯᎰᎱᎲᎳᎴᎵᎶᎷᎸᎹᎺᎻᎼᎽᎾᎿᏀᏁᏂᏃᏄᏅᏆᏇᏈᏉᏊᏋᏌᏍᏎᏏᏐᏑᏒᏓᏔᏕᏖᏗᏘᏙᏚᏛᏜᏝᏞᏟᏠᏡᏢᏣᏤᏥᏦᏧᏨᏩᏪᏫᏬᏭᏮᏯＡＢＣＤＥＦＧＨＩＪＫＬＭＮＯＰＱＲＳＴＵＶＷＸＹＺ𐐀𐐁𐐂𐐃𐐄𐐅𐐆𐐇𐐈𐐉𐐊𐐋𐐌𐐍𐐎𐐏𐐐𐐑𐐒𐐓𐐔𐐕𐐖𐐗𐐘𐐙𐐚𐐛𐐜𐐝𐐞𐐟𐐠𐐡𐐢𐐣𐐤𐐥𐐦𐐧𐒰𐒱𐒲𐒳𐒴𐒵𐒶𐒷𐒸𐒹𐒺𐒻𐒼𐒽𐒾𐒿𐓀𐓁𐓂𐓃𐓄𐓅𐓆𐓇𐓈𐓉𐓊𐓋𐓌𐓍𐓎𐓏𐓐𐓑𐓒𐓓𐕰𐕱𐕲𐕳𐕴𐕵𐕶𐕷𐕸𐕹𐕺𐕼𐕽𐕾𐕿𐖀𐖁𐖂𐖃𐖄𐖅𐖆𐖇𐖈𐖉𐖊𐖌𐖍𐖎𐖏𐖐𐖑𐖒𐖔𐖕𐲀𐲁𐲂𐲃𐲄𐲅𐲆𐲇𐲈𐲉𐲊𐲋𐲌𐲍𐲎𐲏𐲐𐲑𐲒𐲓𐲔𐲕𐲖𐲗𐲘𐲙𐲚𐲛𐲜𐲝𐲞𐲟𐲠𐲡𐲢𐲣𐲤𐲥𐲦𐲧𐲨𐲩𐲪𐲫𐲬𐲭𐲮𐲯𐲰𐲱𐲲𐵐𐵑𐵒𐵓𐵔𐵕𐵖𐵗𐵘𐵙𐵚𐵛𐵜𐵝𐵞𐵟𐵠𐵡𐵢𐵣𐵤𐵥𑢠𑢡𑢢𑢣𑢤𑢥𑢦𑢧𑢨𑢩𑢪𑢫𑢬𑢭𑢮𑢯𑢰𑢱𑢲𑢳𑢴𑢵𑢶𑢷𑢸𑢹𑢺𑢻𑢼𑢽𑢾𑢿𖹀𖹁𖹂𖹃𖹄𖹅𖹆𖹇𖹈𖹉𖹊𖹋𖹌𖹍𖹎𖹏𖹐𖹑𖹒𖹓𖹔𖹕𖹖𖹗𖹘𖹙𖹚𖹛𖹜𖹝𖹞𖹟𞤀𞤁𞤂𞤃𞤄𞤅𞤆𞤇𞤈𞤉𞤊𞤋𞤌𞤍𞤎𞤏𞤐𞤑𞤒𞤓𞤔𞤕𞤖𞤗𞤘𞤙𞤚𞤛𞤜𞤝𞤞𞤟𞤠𞤡');
    END IF;
    RETURN translate(normalized_value, 'ABCDEFGHIJKLMNOPQRSTUVWXYZÀÁÂÃÄÅÆÇÈÉÊËÌÍÎÏÐÑÒÓÔÕÖØÙÚÛÜÝÞĀĂĄĆĈĊČĎĐĒĔĖĘĚĜĞĠĢĤĦĨĪĬĮİĲĴĶĹĻĽĿŁŃŅŇŊŌŎŐŒŔŖŘŚŜŞŠŢŤŦŨŪŬŮŰŲŴŶŸŹŻŽƁƂƄƆƇƉƊƋƎƏƐƑƓƔƖƗƘƜƝƟƠƢƤƦƧƩƬƮƯƱƲƳƵƷƸƼǄǅǇǈǊǋǍǏǑǓǕǗǙǛǞǠǢǤǦǨǪǬǮǱǲǴǶǷǸǺǼǾȀȂȄȆȈȊȌȎȐȒȔȖȘȚȜȞȠȢȤȦȨȪȬȮȰȲȺȻȽȾɁɃɄɅɆɈɊɌɎͰͲͶͿΆΈΉΊΌΎΏΑΒΓΔΕΖΗΘΙΚΛΜΝΞΟΠΡΣΤΥΦΧΨΩΪΫϏϘϚϜϞϠϢϤϦϨϪϬϮϴϷϹϺϽϾϿЀЁЂЃЄЅІЇЈЉЊЋЌЍЎЏАБВГДЕЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯѠѢѤѦѨѪѬѮѰѲѴѶѸѺѼѾҀҊҌҎҐҒҔҖҘҚҜҞҠҢҤҦҨҪҬҮҰҲҴҶҸҺҼҾӀӁӃӅӇӉӋӍӐӒӔӖӘӚӜӞӠӢӤӦӨӪӬӮӰӲӴӶӸӺӼӾԀԂԄԆԈԊԌԎԐԒԔԖԘԚԜԞԠԢԤԦԨԪԬԮԱԲԳԴԵԶԷԸԹԺԻԼԽԾԿՀՁՂՃՄՅՆՇՈՉՊՋՌՍՎՏՐՑՒՓՔՕՖႠႡႢႣႤႥႦႧႨႩႪႫႬႭႮႯႰႱႲႳႴႵႶႷႸႹႺႻႼႽႾႿჀჁჂჃჄჅჇჍᎠᎡᎢᎣᎤᎥᎦᎧᎨᎩᎪᎫᎬᎭᎮᎯᎰᎱᎲᎳᎴᎵᎶᎷᎸᎹᎺᎻᎼᎽᎾᎿᏀᏁᏂᏃᏄᏅᏆᏇᏈᏉᏊᏋᏌᏍᏎᏏᏐᏑᏒᏓᏔᏕᏖᏗᏘᏙᏚᏛᏜᏝᏞᏟᏠᏡᏢᏣᏤᏥᏦᏧᏨᏩᏪᏫᏬᏭᏮᏯᏰᏱᏲᏳᏴᏵᲉᲐᲑᲒᲓᲔᲕᲖᲗᲘᲙᲚᲛᲜᲝᲞᲟᲠᲡᲢᲣᲤᲥᲦᲧᲨᲩᲪᲫᲬᲭᲮᲯᲰᲱᲲᲳᲴᲵᲶᲷᲸᲹᲺᲽᲾᲿḀḂḄḆḈḊḌḎḐḒḔḖḘḚḜḞḠḢḤḦḨḪḬḮḰḲḴḶḸḺḼḾṀṂṄṆṈṊṌṎṐṒṔṖṘṚṜṞṠṢṤṦṨṪṬṮṰṲṴṶṸṺṼṾẀẂẄẆẈẊẌẎẐẒẔẞẠẢẤẦẨẪẬẮẰẲẴẶẸẺẼẾỀỂỄỆỈỊỌỎỐỒỔỖỘỚỜỞỠỢỤỦỨỪỬỮỰỲỴỶỸỺỼỾἈἉἊἋἌἍἎἏἘἙἚἛἜἝἨἩἪἫἬἭἮἯἸἹἺἻἼἽἾἿὈὉὊὋὌὍὙὛὝὟὨὩὪὫὬὭὮὯᾈᾉᾊᾋᾌᾍᾎᾏᾘᾙᾚᾛᾜᾝᾞᾟᾨᾩᾪᾫᾬᾭᾮᾯᾸᾹᾺΆᾼῈΈῊΉῌῘῙῚΊῨῩῪΎῬῸΌῺΏῼΩKÅℲⅠⅡⅢⅣⅤⅥⅦⅧⅨⅩⅪⅫⅬⅭⅮⅯↃⒶⒷⒸⒹⒺⒻⒼⒽⒾⒿⓀⓁⓂⓃⓄⓅⓆⓇⓈⓉⓊⓋⓌⓍⓎⓏⰀⰁⰂⰃⰄⰅⰆⰇⰈⰉⰊⰋⰌⰍⰎⰏⰐⰑⰒⰓⰔⰕⰖⰗⰘⰙⰚⰛⰜⰝⰞⰟⰠⰡⰢⰣⰤⰥⰦⰧⰨⰩⰪⰫⰬⰭⰮⰯⱠⱢⱣⱤⱧⱩⱫⱭⱮⱯⱰⱲⱵⱾⱿⲀⲂⲄⲆⲈⲊⲌⲎⲐⲒⲔⲖⲘⲚⲜⲞⲠⲢⲤⲦⲨⲪⲬⲮⲰⲲⲴⲶⲸⲺⲼⲾⳀⳂⳄⳆⳈⳊⳌⳎⳐⳒⳔⳖⳘⳚⳜⳞⳠⳢⳫⳭⳲꙀꙂꙄꙆꙈꙊꙌꙎꙐꙒꙔꙖꙘꙚꙜꙞꙠꙢꙤꙦꙨꙪꙬꚀꚂꚄꚆꚈꚊꚌꚎꚐꚒꚔꚖꚘꚚꜢꜤꜦꜨꜪꜬꜮꜲꜴꜶꜸꜺꜼꜾꝀꝂꝄꝆꝈꝊꝌꝎꝐꝒꝔꝖꝘꝚꝜꝞꝠꝢꝤꝦꝨꝪꝬꝮꝹꝻꝽꝾꞀꞂꞄꞆꞋꞍꞐꞒꞖꞘꞚꞜꞞꞠꞢꞤꞦꞨꞪꞫꞬꞭꞮꞰꞱꞲꞳꞴꞶꞸꞺꞼꞾꟀꟂꟄꟅꟆꟇꟉꟋꟌꟐꟖꟘꟚꟜꟵＡＢＣＤＥＦＧＨＩＪＫＬＭＮＯＰＱＲＳＴＵＶＷＸＹＺ𐐀𐐁𐐂𐐃𐐄𐐅𐐆𐐇𐐈𐐉𐐊𐐋𐐌𐐍𐐎𐐏𐐐𐐑𐐒𐐓𐐔𐐕𐐖𐐗𐐘𐐙𐐚𐐛𐐜𐐝𐐞𐐟𐐠𐐡𐐢𐐣𐐤𐐥𐐦𐐧𐒰𐒱𐒲𐒳𐒴𐒵𐒶𐒷𐒸𐒹𐒺𐒻𐒼𐒽𐒾𐒿𐓀𐓁𐓂𐓃𐓄𐓅𐓆𐓇𐓈𐓉𐓊𐓋𐓌𐓍𐓎𐓏𐓐𐓑𐓒𐓓𐕰𐕱𐕲𐕳𐕴𐕵𐕶𐕷𐕸𐕹𐕺𐕼𐕽𐕾𐕿𐖀𐖁𐖂𐖃𐖄𐖅𐖆𐖇𐖈𐖉𐖊𐖌𐖍𐖎𐖏𐖐𐖑𐖒𐖔𐖕𐲀𐲁𐲂𐲃𐲄𐲅𐲆𐲇𐲈𐲉𐲊𐲋𐲌𐲍𐲎𐲏𐲐𐲑𐲒𐲓𐲔𐲕𐲖𐲗𐲘𐲙𐲚𐲛𐲜𐲝𐲞𐲟𐲠𐲡𐲢𐲣𐲤𐲥𐲦𐲧𐲨𐲩𐲪𐲫𐲬𐲭𐲮𐲯𐲰𐲱𐲲𐵐𐵑𐵒𐵓𐵔𐵕𐵖𐵗𐵘𐵙𐵚𐵛𐵜𐵝𐵞𐵟𐵠𐵡𐵢𐵣𐵤𐵥𑢠𑢡𑢢𑢣𑢤𑢥𑢦𑢧𑢨𑢩𑢪𑢫𑢬𑢭𑢮𑢯𑢰𑢱𑢲𑢳𑢴𑢵𑢶𑢷𑢸𑢹𑢺𑢻𑢼𑢽𑢾𑢿𖹀𖹁𖹂𖹃𖹄𖹅𖹆𖹇𖹈𖹉𖹊𖹋𖹌𖹍𖹎𖹏𖹐𖹑𖹒𖹓𖹔𖹕𖹖𖹗𖹘𖹙𖹚𖹛𖹜𖹝𖹞𖹟𞤀𞤁𞤂𞤃𞤄𞤅𞤆𞤇𞤈𞤉𞤊𞤋𞤌𞤍𞤎𞤏𞤐𞤑𞤒𞤓𞤔𞤕𞤖𞤗𞤘𞤙𞤚𞤛𞤜𞤝𞤞𞤟𞤠𞤡', 'abcdefghijklmnopqrstuvwxyzàáâãäåæçèéêëìíîïðñòóôõöøùúûüýþāăąćĉċčďđēĕėęěĝğġģĥħĩīĭįiĳĵķĺļľŀłńņňŋōŏőœŕŗřśŝşšţťŧũūŭůűųŵŷÿźżžɓƃƅɔƈɖɗƌǝəɛƒɠɣɩɨƙɯɲɵơƣƥʀƨʃƭʈưʊʋƴƶʒƹƽǆǆǉǉǌǌǎǐǒǔǖǘǚǜǟǡǣǥǧǩǫǭǯǳǳǵƕƿǹǻǽǿȁȃȅȇȉȋȍȏȑȓȕȗșțȝȟƞȣȥȧȩȫȭȯȱȳⱥȼƚⱦɂƀʉʌɇɉɋɍɏͱͳͷϳάέήίόύώαβγδεζηθικλμνξοπρστυφχψωϊϋϗϙϛϝϟϡϣϥϧϩϫϭϯθϸϲϻͻͼͽѐёђѓєѕіїјљњћќѝўџабвгдежзийклмнопрстуфхцчшщъыьэюяѡѣѥѧѩѫѭѯѱѳѵѷѹѻѽѿҁҋҍҏґғҕҗҙқҝҟҡңҥҧҩҫҭүұҳҵҷҹһҽҿӏӂӄӆӈӊӌӎӑӓӕӗәӛӝӟӡӣӥӧөӫӭӯӱӳӵӷӹӻӽӿԁԃԅԇԉԋԍԏԑԓԕԗԙԛԝԟԡԣԥԧԩԫԭԯաբգդեզէըթժիլխծկհձղճմյնշոչպջռսվտրցւփքօֆⴀⴁⴂⴃⴄⴅⴆⴇⴈⴉⴊⴋⴌⴍⴎⴏⴐⴑⴒⴓⴔⴕⴖⴗⴘⴙⴚⴛⴜⴝⴞⴟⴠⴡⴢⴣⴤⴥⴧⴭꭰꭱꭲꭳꭴꭵꭶꭷꭸꭹꭺꭻꭼꭽꭾꭿꮀꮁꮂꮃꮄꮅꮆꮇꮈꮉꮊꮋꮌꮍꮎꮏꮐꮑꮒꮓꮔꮕꮖꮗꮘꮙꮚꮛꮜꮝꮞꮟꮠꮡꮢꮣꮤꮥꮦꮧꮨꮩꮪꮫꮬꮭꮮꮯꮰꮱꮲꮳꮴꮵꮶꮷꮸꮹꮺꮻꮼꮽꮾꮿᏸᏹᏺᏻᏼᏽᲊაბგდევზთიკლმნოპჟრსტუფქღყშჩცძწჭხჯჰჱჲჳჴჵჶჷჸჹჺჽჾჿḁḃḅḇḉḋḍḏḑḓḕḗḙḛḝḟḡḣḥḧḩḫḭḯḱḳḵḷḹḻḽḿṁṃṅṇṉṋṍṏṑṓṕṗṙṛṝṟṡṣṥṧṩṫṭṯṱṳṵṷṹṻṽṿẁẃẅẇẉẋẍẏẑẓẕßạảấầẩẫậắằẳẵặẹẻẽếềểễệỉịọỏốồổỗộớờởỡợụủứừửữựỳỵỷỹỻỽỿἀἁἂἃἄἅἆἇἐἑἒἓἔἕἠἡἢἣἤἥἦἧἰἱἲἳἴἵἶἷὀὁὂὃὄὅὑὓὕὗὠὡὢὣὤὥὦὧᾀᾁᾂᾃᾄᾅᾆᾇᾐᾑᾒᾓᾔᾕᾖᾗᾠᾡᾢᾣᾤᾥᾦᾧᾰᾱὰάᾳὲέὴήῃῐῑὶίῠῡὺύῥὸόὼώῳωkåⅎⅰⅱⅲⅳⅴⅵⅶⅷⅸⅹⅺⅻⅼⅽⅾⅿↄⓐⓑⓒⓓⓔⓕⓖⓗⓘⓙⓚⓛⓜⓝⓞⓟⓠⓡⓢⓣⓤⓥⓦⓧⓨⓩⰰⰱⰲⰳⰴⰵⰶⰷⰸⰹⰺⰻⰼⰽⰾⰿⱀⱁⱂⱃⱄⱅⱆⱇⱈⱉⱊⱋⱌⱍⱎⱏⱐⱑⱒⱓⱔⱕⱖⱗⱘⱙⱚⱛⱜⱝⱞⱟⱡɫᵽɽⱨⱪⱬɑɱɐɒⱳⱶȿɀⲁⲃⲅⲇⲉⲋⲍⲏⲑⲓⲕⲗⲙⲛⲝⲟⲡⲣⲥⲧⲩⲫⲭⲯⲱⲳⲵⲷⲹⲻⲽⲿⳁⳃⳅⳇⳉⳋⳍⳏⳑⳓⳕⳗⳙⳛⳝⳟⳡⳣⳬⳮⳳꙁꙃꙅꙇꙉꙋꙍꙏꙑꙓꙕꙗꙙꙛꙝꙟꙡꙣꙥꙧꙩꙫꙭꚁꚃꚅꚇꚉꚋꚍꚏꚑꚓꚕꚗꚙꚛꜣꜥꜧꜩꜫꜭꜯꜳꜵꜷꜹꜻꜽꜿꝁꝃꝅꝇꝉꝋꝍꝏꝑꝓꝕꝗꝙꝛꝝꝟꝡꝣꝥꝧꝩꝫꝭꝯꝺꝼᵹꝿꞁꞃꞅꞇꞌɥꞑꞓꞗꞙꞛꞝꞟꞡꞣꞥꞧꞩɦɜɡɬɪʞʇʝꭓꞵꞷꞹꞻꞽꞿꟁꟃꞔʂᶎꟈꟊɤꟍꟑꟗꟙꟛƛꟶａｂｃｄｅｆｇｈｉｊｋｌｍｎｏｐｑｒｓｔｕｖｗｘｙｚ𐐨𐐩𐐪𐐫𐐬𐐭𐐮𐐯𐐰𐐱𐐲𐐳𐐴𐐵𐐶𐐷𐐸𐐹𐐺𐐻𐐼𐐽𐐾𐐿𐑀𐑁𐑂𐑃𐑄𐑅𐑆𐑇𐑈𐑉𐑊𐑋𐑌𐑍𐑎𐑏𐓘𐓙𐓚𐓛𐓜𐓝𐓞𐓟𐓠𐓡𐓢𐓣𐓤𐓥𐓦𐓧𐓨𐓩𐓪𐓫𐓬𐓭𐓮𐓯𐓰𐓱𐓲𐓳𐓴𐓵𐓶𐓷𐓸𐓹𐓺𐓻𐖗𐖘𐖙𐖚𐖛𐖜𐖝𐖞𐖟𐖠𐖡𐖣𐖤𐖥𐖦𐖧𐖨𐖩𐖪𐖫𐖬𐖭𐖮𐖯𐖰𐖱𐖳𐖴𐖵𐖶𐖷𐖸𐖹𐖻𐖼𐳀𐳁𐳂𐳃𐳄𐳅𐳆𐳇𐳈𐳉𐳊𐳋𐳌𐳍𐳎𐳏𐳐𐳑𐳒𐳓𐳔𐳕𐳖𐳗𐳘𐳙𐳚𐳛𐳜𐳝𐳞𐳟𐳠𐳡𐳢𐳣𐳤𐳥𐳦𐳧𐳨𐳩𐳪𐳫𐳬𐳭𐳮𐳯𐳰𐳱𐳲𐵰𐵱𐵲𐵳𐵴𐵵𐵶𐵷𐵸𐵹𐵺𐵻𐵼𐵽𐵾𐵿𐶀𐶁𐶂𐶃𐶄𐶅𑣀𑣁𑣂𑣃𑣄𑣅𑣆𑣇𑣈𑣉𑣊𑣋𑣌𑣍𑣎𑣏𑣐𑣑𑣒𑣓𑣔𑣕𑣖𑣗𑣘𑣙𑣚𑣛𑣜𑣝𑣞𑣟𖹠𖹡𖹢𖹣𖹤𖹥𖹦𖹧𖹨𖹩𖹪𖹫𖹬𖹭𖹮𖹯𖹰𖹱𖹲𖹳𖹴𖹵𖹶𖹷𖹸𖹹𖹺𖹻𖹼𖹽𖹾𖹿𞤢𞤣𞤤𞤥𞤦𞤧𞤨𞤩𞤪𞤫𞤬𞤭𞤮𞤯𞤰𞤱𞤲𞤳𞤴𞤵𞤶𞤷𞤸𞤹𞤺𞤻𞤼𞤽𞤾𞤿𞥀𞥁𞥂𞥃');
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.entities_normalize_identifier_v1(identifier_type text, raw_value text) FROM PUBLIC;

CREATE TABLE public.entity_active_identifier_claims (
    incident_id uuid NOT NULL,
    entity_type text NOT NULL,
    identifier_type text NOT NULL,
    normalized_value text NOT NULL,
    record_id uuid NOT NULL,
    CONSTRAINT entity_active_identifier_claims_pkey PRIMARY KEY (incident_id, entity_type, identifier_type, normalized_value),
    CONSTRAINT entity_active_identifier_claims_record_envelope_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT entity_active_identifier_claims_typed_record_fkey FOREIGN KEY (incident_id, record_id, entity_type) REFERENCES public.records(incident_id, record_id, record_type) ON UPDATE NO ACTION ON DELETE CASCADE DEFERRABLE INITIALLY DEFERRED,
    CONSTRAINT entity_active_identifier_claims_entity_type_ck CHECK (entity_type = ANY (ARRAY['host'::text, 'identity'::text])),
    CONSTRAINT entity_active_identifier_claims_identifier_class_ck CHECK (entity_type = 'host'::text AND (identifier_type = ANY (ARRAY['aad_device_id'::text, 'fqdn'::text, 'hostname'::text])) OR entity_type = 'identity'::text AND (identifier_type = ANY (ARRAY['aad_object_id'::text, 'sid'::text, 'upn'::text, 'email'::text, 'sam_account_name'::text]))),
    CONSTRAINT entity_active_identifier_claims_value_ck CHECK (normalized_value <> ''::text AND public.entities_normalize_identifier_v1(identifier_type, normalized_value) = normalized_value)
);
REVOKE ALL ON TABLE public.entity_active_identifier_claims FROM PUBLIC;
GRANT SELECT ON TABLE public.entity_active_identifier_claims TO cartulary_runtime;
GRANT SELECT, TRUNCATE ON TABLE public.entity_active_identifier_claims TO cartulary_recovery;
REVOKE ALL ON TYPE public.entity_active_identifier_claims FROM PUBLIC;
CREATE INDEX entity_active_identifier_claims_record_lookup_idx ON public.entity_active_identifier_claims USING btree (record_id, entity_type, identifier_type, normalized_value);
CREATE INDEX entity_active_identifier_claims_typed_record_idx ON public.entity_active_identifier_claims (incident_id, record_id, entity_type);

-- +goose StatementBegin
CREATE FUNCTION public.entities_source_codepoints_admitted_v1(candidate text, reject_format boolean)
 RETURNS boolean
 LANGUAGE plpgsql
 IMMUTABLE PARALLEL SAFE STRICT
 SET search_path = pg_catalog, public
AS $$
DECLARE
    codepoint integer;
    character_ordinal integer;
BEGIN
    FOR character_ordinal IN 1..char_length(candidate) LOOP
        codepoint := ascii(substring(candidate FROM character_ordinal FOR 1));
        IF codepoint BETWEEN 0 AND 31
            OR codepoint BETWEEN 127 AND 159
            OR (reject_format AND (
                codepoint = 173
                OR codepoint BETWEEN 1536 AND 1541
                OR codepoint = 1564
                OR codepoint = 1757
                OR codepoint = 1807
                OR codepoint BETWEEN 2192 AND 2193
                OR codepoint = 2274
                OR codepoint = 6158
                OR codepoint BETWEEN 8203 AND 8207
                OR codepoint BETWEEN 8234 AND 8238
                OR codepoint BETWEEN 8288 AND 8292
                OR codepoint BETWEEN 8294 AND 8303
                OR codepoint = 65279
                OR codepoint BETWEEN 65529 AND 65531
                OR codepoint IN (69821, 69837)
                OR codepoint BETWEEN 78896 AND 78911
                OR codepoint BETWEEN 113824 AND 113827
                OR codepoint BETWEEN 119155 AND 119162
                OR codepoint = 917505
                OR codepoint BETWEEN 917536 AND 917631
            )) THEN
            RETURN false;
        END IF;
    END LOOP;
    RETURN true;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.entities_source_codepoints_admitted_v1(candidate text, reject_format boolean) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.entities_source_codepoints_admitted_v1(candidate text, reject_format boolean) TO cartulary_runtime, cartulary_recovery;

-- +goose StatementBegin
CREATE FUNCTION public.entities_trim_unicode_space_v1(candidate text)
 RETURNS text
 LANGUAGE sql
 IMMUTABLE PARALLEL SAFE STRICT
 SET search_path = pg_catalog, public
RETURN btrim(candidate, ((((((((((((((((((((((((chr(9) || chr(10)) || chr(11)) || chr(12)) || chr(13)) || chr(32)) || chr(133)) || chr(160)) || chr(5760)) || chr(8192)) || chr(8193)) || chr(8194)) || chr(8195)) || chr(8196)) || chr(8197)) || chr(8198)) || chr(8199)) || chr(8200)) || chr(8201)) || chr(8202)) || chr(8232)) || chr(8233)) || chr(8239)) || chr(8287)) || chr(12288)));
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.entities_trim_unicode_space_v1(candidate text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.entities_trim_unicode_space_v1(candidate text) TO cartulary_runtime, cartulary_recovery;

-- +goose StatementBegin
CREATE FUNCTION public.entities_assert_entity_child_v1()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$
DECLARE
    owner_valid boolean;
    source_incident_id uuid;
    resolved_incident_id uuid;
    resolved_record_type text;
    candidate text;
BEGIN
    IF TG_TABLE_NAME = 'entity_mentions' THEN
        SELECT incident_id
          INTO source_incident_id
          FROM public.records
         WHERE record_id = NEW.source_record_id;
        IF NOT FOUND THEN
            RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'entities_mention_source_invalid';
        END IF;
        IF NEW.resolution_status = 'resolved' THEN
            SELECT incident_id, record_type
              INTO resolved_incident_id, resolved_record_type
              FROM public.records
             WHERE record_id = NEW.resolved_record_id;
            IF NOT FOUND
                OR resolved_incident_id IS DISTINCT FROM source_incident_id
                OR resolved_record_type IS DISTINCT FROM NEW.entity_type THEN
                RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'entities_mention_target_invalid';
            END IF;
        END IF;
        RETURN NEW;
    END IF;

    IF NEW.entity_type = 'host' THEN
        SELECT EXISTS (
            SELECT 1
              FROM public.hosts h
             WHERE h.record_id = NEW.record_id
               AND h.incident_id = NEW.incident_id
        ) INTO owner_valid;
    ELSIF NEW.entity_type = 'identity' THEN
        SELECT EXISTS (
            SELECT 1
              FROM public.identities i
             WHERE i.record_id = NEW.record_id
               AND i.incident_id = NEW.incident_id
        ) INTO owner_valid;
    ELSE
        owner_valid := false;
    END IF;
    IF NOT owner_valid THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'entities_child_owner_invalid';
    END IF;

    IF TG_TABLE_NAME = 'entity_aliases' THEN
        candidate := normalize(public.entities_trim_unicode_space_v1(NEW.raw_text), NFC);
        -- Leave the existing, field-specific empty/control/length CHECKs as the
        -- authoritative error source for values they already cover.  This
        -- trigger closes only the Unicode trim/NFC and exact-projection gap.
        IF candidate <> ''
            AND char_length(candidate) <= 256
            AND public.entities_source_codepoints_admitted_v1(candidate, false)
            AND (
                NEW.raw_text IS DISTINCT FROM candidate
                OR NEW.normalized_text::text IS DISTINCT FROM candidate
            ) THEN
            RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'entities_alias_normalization_invalid';
        END IF;
        RETURN NEW;
    END IF;

    IF NOT (
        (NEW.entity_type = 'host' AND NEW.identifier_type IN (
            'aad_device_id', 'fqdn', 'hostname'
        ))
        OR (NEW.entity_type = 'identity' AND NEW.identifier_type IN (
            'aad_object_id', 'sid', 'upn', 'email', 'sam_account_name'
        ))
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'entities_identifier_class_invalid';
    END IF;
    candidate := normalize(public.entities_trim_unicode_space_v1(NEW.raw_value), NFC);
    IF candidate = ''
        OR NOT public.entities_source_codepoints_admitted_v1(candidate, true) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'entities_identifier_value_invalid';
    END IF;
    -- Keep the existing invoker trigger and the normalizer's private ACL.
    -- Apply the same owner map here without granting a new helper capability.
    IF NEW.identifier_type = 'sid' THEN
        candidate := translate(candidate, 'abcdefghijklmnopqrstuvwxyzµßàáâãäåæçèéêëìíîïðñòóôõöøùúûüýþÿāăąćĉċčďđēĕėęěĝğġģĥħĩīĭįıĳĵķĺļľŀłńņňŋōŏőœŕŗřśŝşšţťŧũūŭůűųŵŷźżžſƀƃƅƈƌƒƕƙƚƛƞơƣƥƨƭưƴƶƹƽƿǅǆǈǉǋǌǎǐǒǔǖǘǚǜǝǟǡǣǥǧǩǫǭǯǲǳǵǹǻǽǿȁȃȅȇȉȋȍȏȑȓȕȗșțȝȟȣȥȧȩȫȭȯȱȳȼȿɀɂɇɉɋɍɏɐɑɒɓɔɖɗəɛɜɠɡɣɤɥɦɨɩɪɫɬɯɱɲɵɽʀʂʃʇʈʉʊʋʌʒʝʞͅͱͳͷͻͼͽάέήίαβγδεζηθικλμνξοπρςστυφχψωϊϋόύώϐϑϕϖϗϙϛϝϟϡϣϥϧϩϫϭϯϰϱϲϳϵϸϻабвгдежзийклмнопрстуфхцчшщъыьэюяѐёђѓєѕіїјљњћќѝўџѡѣѥѧѩѫѭѯѱѳѵѷѹѻѽѿҁҋҍҏґғҕҗҙқҝҟҡңҥҧҩҫҭүұҳҵҷҹһҽҿӂӄӆӈӊӌӎӏӑӓӕӗәӛӝӟӡӣӥӧөӫӭӯӱӳӵӷӹӻӽӿԁԃԅԇԉԋԍԏԑԓԕԗԙԛԝԟԡԣԥԧԩԫԭԯաբգդեզէըթժիլխծկհձղճմյնշոչպջռսվտրցւփքօֆაბგდევზთიკლმნოპჟრსტუფქღყშჩცძწჭხჯჰჱჲჳჴჵჶჷჸჹჺჽჾჿᏸᏹᏺᏻᏼᏽᲀᲁᲂᲃᲄᲅᲆᲇᲈᲊᵹᵽᶎḁḃḅḇḉḋḍḏḑḓḕḗḙḛḝḟḡḣḥḧḩḫḭḯḱḳḵḷḹḻḽḿṁṃṅṇṉṋṍṏṑṓṕṗṙṛṝṟṡṣṥṧṩṫṭṯṱṳṵṷṹṻṽṿẁẃẅẇẉẋẍẏẑẓẕẛạảấầẩẫậắằẳẵặẹẻẽếềểễệỉịọỏốồổỗộớờởỡợụủứừửữựỳỵỷỹỻỽỿἀἁἂἃἄἅἆἇἐἑἒἓἔἕἠἡἢἣἤἥἦἧἰἱἲἳἴἵἶἷὀὁὂὃὄὅὑὓὕὗὠὡὢὣὤὥὦὧὰάὲέὴήὶίὸόὺύὼώᾀᾁᾂᾃᾄᾅᾆᾇᾐᾑᾒᾓᾔᾕᾖᾗᾠᾡᾢᾣᾤᾥᾦᾧᾰᾱᾳιῃῐῑῠῡῥῳⅎⅰⅱⅲⅳⅴⅵⅶⅷⅸⅹⅺⅻⅼⅽⅾⅿↄⓐⓑⓒⓓⓔⓕⓖⓗⓘⓙⓚⓛⓜⓝⓞⓟⓠⓡⓢⓣⓤⓥⓦⓧⓨⓩⰰⰱⰲⰳⰴⰵⰶⰷⰸⰹⰺⰻⰼⰽⰾⰿⱀⱁⱂⱃⱄⱅⱆⱇⱈⱉⱊⱋⱌⱍⱎⱏⱐⱑⱒⱓⱔⱕⱖⱗⱘⱙⱚⱛⱜⱝⱞⱟⱡⱥⱦⱨⱪⱬⱳⱶⲁⲃⲅⲇⲉⲋⲍⲏⲑⲓⲕⲗⲙⲛⲝⲟⲡⲣⲥⲧⲩⲫⲭⲯⲱⲳⲵⲷⲹⲻⲽⲿⳁⳃⳅⳇⳉⳋⳍⳏⳑⳓⳕⳗⳙⳛⳝⳟⳡⳣⳬⳮⳳⴀⴁⴂⴃⴄⴅⴆⴇⴈⴉⴊⴋⴌⴍⴎⴏⴐⴑⴒⴓⴔⴕⴖⴗⴘⴙⴚⴛⴜⴝⴞⴟⴠⴡⴢⴣⴤⴥⴧⴭꙁꙃꙅꙇꙉꙋꙍꙏꙑꙓꙕꙗꙙꙛꙝꙟꙡꙣꙥꙧꙩꙫꙭꚁꚃꚅꚇꚉꚋꚍꚏꚑꚓꚕꚗꚙꚛꜣꜥꜧꜩꜫꜭꜯꜳꜵꜷꜹꜻꜽꜿꝁꝃꝅꝇꝉꝋꝍꝏꝑꝓꝕꝗꝙꝛꝝꝟꝡꝣꝥꝧꝩꝫꝭꝯꝺꝼꝿꞁꞃꞅꞇꞌꞑꞓꞔꞗꞙꞛꞝꞟꞡꞣꞥꞧꞩꞵꞷꞹꞻꞽꞿꟁꟃꟈꟊꟍꟑꟗꟙꟛꟶꭓꭰꭱꭲꭳꭴꭵꭶꭷꭸꭹꭺꭻꭼꭽꭾꭿꮀꮁꮂꮃꮄꮅꮆꮇꮈꮉꮊꮋꮌꮍꮎꮏꮐꮑꮒꮓꮔꮕꮖꮗꮘꮙꮚꮛꮜꮝꮞꮟꮠꮡꮢꮣꮤꮥꮦꮧꮨꮩꮪꮫꮬꮭꮮꮯꮰꮱꮲꮳꮴꮵꮶꮷꮸꮹꮺꮻꮼꮽꮾꮿａｂｃｄｅｆｇｈｉｊｋｌｍｎｏｐｑｒｓｔｕｖｗｘｙｚ𐐨𐐩𐐪𐐫𐐬𐐭𐐮𐐯𐐰𐐱𐐲𐐳𐐴𐐵𐐶𐐷𐐸𐐹𐐺𐐻𐐼𐐽𐐾𐐿𐑀𐑁𐑂𐑃𐑄𐑅𐑆𐑇𐑈𐑉𐑊𐑋𐑌𐑍𐑎𐑏𐓘𐓙𐓚𐓛𐓜𐓝𐓞𐓟𐓠𐓡𐓢𐓣𐓤𐓥𐓦𐓧𐓨𐓩𐓪𐓫𐓬𐓭𐓮𐓯𐓰𐓱𐓲𐓳𐓴𐓵𐓶𐓷𐓸𐓹𐓺𐓻𐖗𐖘𐖙𐖚𐖛𐖜𐖝𐖞𐖟𐖠𐖡𐖣𐖤𐖥𐖦𐖧𐖨𐖩𐖪𐖫𐖬𐖭𐖮𐖯𐖰𐖱𐖳𐖴𐖵𐖶𐖷𐖸𐖹𐖻𐖼𐳀𐳁𐳂𐳃𐳄𐳅𐳆𐳇𐳈𐳉𐳊𐳋𐳌𐳍𐳎𐳏𐳐𐳑𐳒𐳓𐳔𐳕𐳖𐳗𐳘𐳙𐳚𐳛𐳜𐳝𐳞𐳟𐳠𐳡𐳢𐳣𐳤𐳥𐳦𐳧𐳨𐳩𐳪𐳫𐳬𐳭𐳮𐳯𐳰𐳱𐳲𐵰𐵱𐵲𐵳𐵴𐵵𐵶𐵷𐵸𐵹𐵺𐵻𐵼𐵽𐵾𐵿𐶀𐶁𐶂𐶃𐶄𐶅𑣀𑣁𑣂𑣃𑣄𑣅𑣆𑣇𑣈𑣉𑣊𑣋𑣌𑣍𑣎𑣏𑣐𑣑𑣒𑣓𑣔𑣕𑣖𑣗𑣘𑣙𑣚𑣛𑣜𑣝𑣞𑣟𖹠𖹡𖹢𖹣𖹤𖹥𖹦𖹧𖹨𖹩𖹪𖹫𖹬𖹭𖹮𖹯𖹰𖹱𖹲𖹳𖹴𖹵𖹶𖹷𖹸𖹹𖹺𖹻𖹼𖹽𖹾𖹿𞤢𞤣𞤤𞤥𞤦𞤧𞤨𞤩𞤪𞤫𞤬𞤭𞤮𞤯𞤰𞤱𞤲𞤳𞤴𞤵𞤶𞤷𞤸𞤹𞤺𞤻𞤼𞤽𞤾𞤿𞥀𞥁𞥂𞥃', 'ABCDEFGHIJKLMNOPQRSTUVWXYZΜẞÀÁÂÃÄÅÆÇÈÉÊËÌÍÎÏÐÑÒÓÔÕÖØÙÚÛÜÝÞŸĀĂĄĆĈĊČĎĐĒĔĖĘĚĜĞĠĢĤĦĨĪĬĮIĲĴĶĹĻĽĿŁŃŅŇŊŌŎŐŒŔŖŘŚŜŞŠŢŤŦŨŪŬŮŰŲŴŶŹŻŽSɃƂƄƇƋƑǶƘȽꟜȠƠƢƤƧƬƯƳƵƸƼǷǄǄǇǇǊǊǍǏǑǓǕǗǙǛƎǞǠǢǤǦǨǪǬǮǱǱǴǸǺǼǾȀȂȄȆȈȊȌȎȐȒȔȖȘȚȜȞȢȤȦȨȪȬȮȰȲȻⱾⱿɁɆɈɊɌɎⱯⱭⱰƁƆƉƊƏƐꞫƓꞬƔꟋꞍꞪƗƖꞮⱢꞭƜⱮƝƟⱤƦꟅƩꞱƮɄƱƲɅƷꞲꞰΙͰͲͶϽϾϿΆΈΉΊΑΒΓΔΕΖΗΘΙΚΛΜΝΞΟΠΡΣΣΤΥΦΧΨΩΪΫΌΎΏΒΘΦΠϏϘϚϜϞϠϢϤϦϨϪϬϮΚΡϹͿΕϷϺАБВГДЕЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯЀЁЂЃЄЅІЇЈЉЊЋЌЍЎЏѠѢѤѦѨѪѬѮѰѲѴѶѸѺѼѾҀҊҌҎҐҒҔҖҘҚҜҞҠҢҤҦҨҪҬҮҰҲҴҶҸҺҼҾӁӃӅӇӉӋӍӀӐӒӔӖӘӚӜӞӠӢӤӦӨӪӬӮӰӲӴӶӸӺӼӾԀԂԄԆԈԊԌԎԐԒԔԖԘԚԜԞԠԢԤԦԨԪԬԮԱԲԳԴԵԶԷԸԹԺԻԼԽԾԿՀՁՂՃՄՅՆՇՈՉՊՋՌՍՎՏՐՑՒՓՔՕՖᲐᲑᲒᲓᲔᲕᲖᲗᲘᲙᲚᲛᲜᲝᲞᲟᲠᲡᲢᲣᲤᲥᲦᲧᲨᲩᲪᲫᲬᲭᲮᲯᲰᲱᲲᲳᲴᲵᲶᲷᲸᲹᲺᲽᲾᲿᏰᏱᏲᏳᏴᏵВДОСТТЪѢꙊᲉꝽⱣꟆḀḂḄḆḈḊḌḎḐḒḔḖḘḚḜḞḠḢḤḦḨḪḬḮḰḲḴḶḸḺḼḾṀṂṄṆṈṊṌṎṐṒṔṖṘṚṜṞṠṢṤṦṨṪṬṮṰṲṴṶṸṺṼṾẀẂẄẆẈẊẌẎẐẒẔṠẠẢẤẦẨẪẬẮẰẲẴẶẸẺẼẾỀỂỄỆỈỊỌỎỐỒỔỖỘỚỜỞỠỢỤỦỨỪỬỮỰỲỴỶỸỺỼỾἈἉἊἋἌἍἎἏἘἙἚἛἜἝἨἩἪἫἬἭἮἯἸἹἺἻἼἽἾἿὈὉὊὋὌὍὙὛὝὟὨὩὪὫὬὭὮὯᾺΆῈΈῊΉῚΊῸΌῪΎῺΏᾈᾉᾊᾋᾌᾍᾎᾏᾘᾙᾚᾛᾜᾝᾞᾟᾨᾩᾪᾫᾬᾭᾮᾯᾸᾹᾼΙῌῘῙῨῩῬῼℲⅠⅡⅢⅣⅤⅥⅦⅧⅨⅩⅪⅫⅬⅭⅮⅯↃⒶⒷⒸⒹⒺⒻⒼⒽⒾⒿⓀⓁⓂⓃⓄⓅⓆⓇⓈⓉⓊⓋⓌⓍⓎⓏⰀⰁⰂⰃⰄⰅⰆⰇⰈⰉⰊⰋⰌⰍⰎⰏⰐⰑⰒⰓⰔⰕⰖⰗⰘⰙⰚⰛⰜⰝⰞⰟⰠⰡⰢⰣⰤⰥⰦⰧⰨⰩⰪⰫⰬⰭⰮⰯⱠȺȾⱧⱩⱫⱲⱵⲀⲂⲄⲆⲈⲊⲌⲎⲐⲒⲔⲖⲘⲚⲜⲞⲠⲢⲤⲦⲨⲪⲬⲮⲰⲲⲴⲶⲸⲺⲼⲾⳀⳂⳄⳆⳈⳊⳌⳎⳐⳒⳔⳖⳘⳚⳜⳞⳠⳢⳫⳭⳲႠႡႢႣႤႥႦႧႨႩႪႫႬႭႮႯႰႱႲႳႴႵႶႷႸႹႺႻႼႽႾႿჀჁჂჃჄჅჇჍꙀꙂꙄꙆꙈꙊꙌꙎꙐꙒꙔꙖꙘꙚꙜꙞꙠꙢꙤꙦꙨꙪꙬꚀꚂꚄꚆꚈꚊꚌꚎꚐꚒꚔꚖꚘꚚꜢꜤꜦꜨꜪꜬꜮꜲꜴꜶꜸꜺꜼꜾꝀꝂꝄꝆꝈꝊꝌꝎꝐꝒꝔꝖꝘꝚꝜꝞꝠꝢꝤꝦꝨꝪꝬꝮꝹꝻꝾꞀꞂꞄꞆꞋꞐꞒꟄꞖꞘꞚꞜꞞꞠꞢꞤꞦꞨꞴꞶꞸꞺꞼꞾꟀꟂꟇꟉꟌꟐꟖꟘꟚꟵꞳᎠᎡᎢᎣᎤᎥᎦᎧᎨᎩᎪᎫᎬᎭᎮᎯᎰᎱᎲᎳᎴᎵᎶᎷᎸᎹᎺᎻᎼᎽᎾᎿᏀᏁᏂᏃᏄᏅᏆᏇᏈᏉᏊᏋᏌᏍᏎᏏᏐᏑᏒᏓᏔᏕᏖᏗᏘᏙᏚᏛᏜᏝᏞᏟᏠᏡᏢᏣᏤᏥᏦᏧᏨᏩᏪᏫᏬᏭᏮᏯＡＢＣＤＥＦＧＨＩＪＫＬＭＮＯＰＱＲＳＴＵＶＷＸＹＺ𐐀𐐁𐐂𐐃𐐄𐐅𐐆𐐇𐐈𐐉𐐊𐐋𐐌𐐍𐐎𐐏𐐐𐐑𐐒𐐓𐐔𐐕𐐖𐐗𐐘𐐙𐐚𐐛𐐜𐐝𐐞𐐟𐐠𐐡𐐢𐐣𐐤𐐥𐐦𐐧𐒰𐒱𐒲𐒳𐒴𐒵𐒶𐒷𐒸𐒹𐒺𐒻𐒼𐒽𐒾𐒿𐓀𐓁𐓂𐓃𐓄𐓅𐓆𐓇𐓈𐓉𐓊𐓋𐓌𐓍𐓎𐓏𐓐𐓑𐓒𐓓𐕰𐕱𐕲𐕳𐕴𐕵𐕶𐕷𐕸𐕹𐕺𐕼𐕽𐕾𐕿𐖀𐖁𐖂𐖃𐖄𐖅𐖆𐖇𐖈𐖉𐖊𐖌𐖍𐖎𐖏𐖐𐖑𐖒𐖔𐖕𐲀𐲁𐲂𐲃𐲄𐲅𐲆𐲇𐲈𐲉𐲊𐲋𐲌𐲍𐲎𐲏𐲐𐲑𐲒𐲓𐲔𐲕𐲖𐲗𐲘𐲙𐲚𐲛𐲜𐲝𐲞𐲟𐲠𐲡𐲢𐲣𐲤𐲥𐲦𐲧𐲨𐲩𐲪𐲫𐲬𐲭𐲮𐲯𐲰𐲱𐲲𐵐𐵑𐵒𐵓𐵔𐵕𐵖𐵗𐵘𐵙𐵚𐵛𐵜𐵝𐵞𐵟𐵠𐵡𐵢𐵣𐵤𐵥𑢠𑢡𑢢𑢣𑢤𑢥𑢦𑢧𑢨𑢩𑢪𑢫𑢬𑢭𑢮𑢯𑢰𑢱𑢲𑢳𑢴𑢵𑢶𑢷𑢸𑢹𑢺𑢻𑢼𑢽𑢾𑢿𖹀𖹁𖹂𖹃𖹄𖹅𖹆𖹇𖹈𖹉𖹊𖹋𖹌𖹍𖹎𖹏𖹐𖹑𖹒𖹓𖹔𖹕𖹖𖹗𖹘𖹙𖹚𖹛𖹜𖹝𖹞𖹟𞤀𞤁𞤂𞤃𞤄𞤅𞤆𞤇𞤈𞤉𞤊𞤋𞤌𞤍𞤎𞤏𞤐𞤑𞤒𞤓𞤔𞤕𞤖𞤗𞤘𞤙𞤚𞤛𞤜𞤝𞤞𞤟𞤠𞤡');
    ELSE
        candidate := translate(candidate, 'ABCDEFGHIJKLMNOPQRSTUVWXYZÀÁÂÃÄÅÆÇÈÉÊËÌÍÎÏÐÑÒÓÔÕÖØÙÚÛÜÝÞĀĂĄĆĈĊČĎĐĒĔĖĘĚĜĞĠĢĤĦĨĪĬĮİĲĴĶĹĻĽĿŁŃŅŇŊŌŎŐŒŔŖŘŚŜŞŠŢŤŦŨŪŬŮŰŲŴŶŸŹŻŽƁƂƄƆƇƉƊƋƎƏƐƑƓƔƖƗƘƜƝƟƠƢƤƦƧƩƬƮƯƱƲƳƵƷƸƼǄǅǇǈǊǋǍǏǑǓǕǗǙǛǞǠǢǤǦǨǪǬǮǱǲǴǶǷǸǺǼǾȀȂȄȆȈȊȌȎȐȒȔȖȘȚȜȞȠȢȤȦȨȪȬȮȰȲȺȻȽȾɁɃɄɅɆɈɊɌɎͰͲͶͿΆΈΉΊΌΎΏΑΒΓΔΕΖΗΘΙΚΛΜΝΞΟΠΡΣΤΥΦΧΨΩΪΫϏϘϚϜϞϠϢϤϦϨϪϬϮϴϷϹϺϽϾϿЀЁЂЃЄЅІЇЈЉЊЋЌЍЎЏАБВГДЕЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯѠѢѤѦѨѪѬѮѰѲѴѶѸѺѼѾҀҊҌҎҐҒҔҖҘҚҜҞҠҢҤҦҨҪҬҮҰҲҴҶҸҺҼҾӀӁӃӅӇӉӋӍӐӒӔӖӘӚӜӞӠӢӤӦӨӪӬӮӰӲӴӶӸӺӼӾԀԂԄԆԈԊԌԎԐԒԔԖԘԚԜԞԠԢԤԦԨԪԬԮԱԲԳԴԵԶԷԸԹԺԻԼԽԾԿՀՁՂՃՄՅՆՇՈՉՊՋՌՍՎՏՐՑՒՓՔՕՖႠႡႢႣႤႥႦႧႨႩႪႫႬႭႮႯႰႱႲႳႴႵႶႷႸႹႺႻႼႽႾႿჀჁჂჃჄჅჇჍᎠᎡᎢᎣᎤᎥᎦᎧᎨᎩᎪᎫᎬᎭᎮᎯᎰᎱᎲᎳᎴᎵᎶᎷᎸᎹᎺᎻᎼᎽᎾᎿᏀᏁᏂᏃᏄᏅᏆᏇᏈᏉᏊᏋᏌᏍᏎᏏᏐᏑᏒᏓᏔᏕᏖᏗᏘᏙᏚᏛᏜᏝᏞᏟᏠᏡᏢᏣᏤᏥᏦᏧᏨᏩᏪᏫᏬᏭᏮᏯᏰᏱᏲᏳᏴᏵᲉᲐᲑᲒᲓᲔᲕᲖᲗᲘᲙᲚᲛᲜᲝᲞᲟᲠᲡᲢᲣᲤᲥᲦᲧᲨᲩᲪᲫᲬᲭᲮᲯᲰᲱᲲᲳᲴᲵᲶᲷᲸᲹᲺᲽᲾᲿḀḂḄḆḈḊḌḎḐḒḔḖḘḚḜḞḠḢḤḦḨḪḬḮḰḲḴḶḸḺḼḾṀṂṄṆṈṊṌṎṐṒṔṖṘṚṜṞṠṢṤṦṨṪṬṮṰṲṴṶṸṺṼṾẀẂẄẆẈẊẌẎẐẒẔẞẠẢẤẦẨẪẬẮẰẲẴẶẸẺẼẾỀỂỄỆỈỊỌỎỐỒỔỖỘỚỜỞỠỢỤỦỨỪỬỮỰỲỴỶỸỺỼỾἈἉἊἋἌἍἎἏἘἙἚἛἜἝἨἩἪἫἬἭἮἯἸἹἺἻἼἽἾἿὈὉὊὋὌὍὙὛὝὟὨὩὪὫὬὭὮὯᾈᾉᾊᾋᾌᾍᾎᾏᾘᾙᾚᾛᾜᾝᾞᾟᾨᾩᾪᾫᾬᾭᾮᾯᾸᾹᾺΆᾼῈΈῊΉῌῘῙῚΊῨῩῪΎῬῸΌῺΏῼΩKÅℲⅠⅡⅢⅣⅤⅥⅦⅧⅨⅩⅪⅫⅬⅭⅮⅯↃⒶⒷⒸⒹⒺⒻⒼⒽⒾⒿⓀⓁⓂⓃⓄⓅⓆⓇⓈⓉⓊⓋⓌⓍⓎⓏⰀⰁⰂⰃⰄⰅⰆⰇⰈⰉⰊⰋⰌⰍⰎⰏⰐⰑⰒⰓⰔⰕⰖⰗⰘⰙⰚⰛⰜⰝⰞⰟⰠⰡⰢⰣⰤⰥⰦⰧⰨⰩⰪⰫⰬⰭⰮⰯⱠⱢⱣⱤⱧⱩⱫⱭⱮⱯⱰⱲⱵⱾⱿⲀⲂⲄⲆⲈⲊⲌⲎⲐⲒⲔⲖⲘⲚⲜⲞⲠⲢⲤⲦⲨⲪⲬⲮⲰⲲⲴⲶⲸⲺⲼⲾⳀⳂⳄⳆⳈⳊⳌⳎⳐⳒⳔⳖⳘⳚⳜⳞⳠⳢⳫⳭⳲꙀꙂꙄꙆꙈꙊꙌꙎꙐꙒꙔꙖꙘꙚꙜꙞꙠꙢꙤꙦꙨꙪꙬꚀꚂꚄꚆꚈꚊꚌꚎꚐꚒꚔꚖꚘꚚꜢꜤꜦꜨꜪꜬꜮꜲꜴꜶꜸꜺꜼꜾꝀꝂꝄꝆꝈꝊꝌꝎꝐꝒꝔꝖꝘꝚꝜꝞꝠꝢꝤꝦꝨꝪꝬꝮꝹꝻꝽꝾꞀꞂꞄꞆꞋꞍꞐꞒꞖꞘꞚꞜꞞꞠꞢꞤꞦꞨꞪꞫꞬꞭꞮꞰꞱꞲꞳꞴꞶꞸꞺꞼꞾꟀꟂꟄꟅꟆꟇꟉꟋꟌꟐꟖꟘꟚꟜꟵＡＢＣＤＥＦＧＨＩＪＫＬＭＮＯＰＱＲＳＴＵＶＷＸＹＺ𐐀𐐁𐐂𐐃𐐄𐐅𐐆𐐇𐐈𐐉𐐊𐐋𐐌𐐍𐐎𐐏𐐐𐐑𐐒𐐓𐐔𐐕𐐖𐐗𐐘𐐙𐐚𐐛𐐜𐐝𐐞𐐟𐐠𐐡𐐢𐐣𐐤𐐥𐐦𐐧𐒰𐒱𐒲𐒳𐒴𐒵𐒶𐒷𐒸𐒹𐒺𐒻𐒼𐒽𐒾𐒿𐓀𐓁𐓂𐓃𐓄𐓅𐓆𐓇𐓈𐓉𐓊𐓋𐓌𐓍𐓎𐓏𐓐𐓑𐓒𐓓𐕰𐕱𐕲𐕳𐕴𐕵𐕶𐕷𐕸𐕹𐕺𐕼𐕽𐕾𐕿𐖀𐖁𐖂𐖃𐖄𐖅𐖆𐖇𐖈𐖉𐖊𐖌𐖍𐖎𐖏𐖐𐖑𐖒𐖔𐖕𐲀𐲁𐲂𐲃𐲄𐲅𐲆𐲇𐲈𐲉𐲊𐲋𐲌𐲍𐲎𐲏𐲐𐲑𐲒𐲓𐲔𐲕𐲖𐲗𐲘𐲙𐲚𐲛𐲜𐲝𐲞𐲟𐲠𐲡𐲢𐲣𐲤𐲥𐲦𐲧𐲨𐲩𐲪𐲫𐲬𐲭𐲮𐲯𐲰𐲱𐲲𐵐𐵑𐵒𐵓𐵔𐵕𐵖𐵗𐵘𐵙𐵚𐵛𐵜𐵝𐵞𐵟𐵠𐵡𐵢𐵣𐵤𐵥𑢠𑢡𑢢𑢣𑢤𑢥𑢦𑢧𑢨𑢩𑢪𑢫𑢬𑢭𑢮𑢯𑢰𑢱𑢲𑢳𑢴𑢵𑢶𑢷𑢸𑢹𑢺𑢻𑢼𑢽𑢾𑢿𖹀𖹁𖹂𖹃𖹄𖹅𖹆𖹇𖹈𖹉𖹊𖹋𖹌𖹍𖹎𖹏𖹐𖹑𖹒𖹓𖹔𖹕𖹖𖹗𖹘𖹙𖹚𖹛𖹜𖹝𖹞𖹟𞤀𞤁𞤂𞤃𞤄𞤅𞤆𞤇𞤈𞤉𞤊𞤋𞤌𞤍𞤎𞤏𞤐𞤑𞤒𞤓𞤔𞤕𞤖𞤗𞤘𞤙𞤚𞤛𞤜𞤝𞤞𞤟𞤠𞤡', 'abcdefghijklmnopqrstuvwxyzàáâãäåæçèéêëìíîïðñòóôõöøùúûüýþāăąćĉċčďđēĕėęěĝğġģĥħĩīĭįiĳĵķĺļľŀłńņňŋōŏőœŕŗřśŝşšţťŧũūŭůűųŵŷÿźżžɓƃƅɔƈɖɗƌǝəɛƒɠɣɩɨƙɯɲɵơƣƥʀƨʃƭʈưʊʋƴƶʒƹƽǆǆǉǉǌǌǎǐǒǔǖǘǚǜǟǡǣǥǧǩǫǭǯǳǳǵƕƿǹǻǽǿȁȃȅȇȉȋȍȏȑȓȕȗșțȝȟƞȣȥȧȩȫȭȯȱȳⱥȼƚⱦɂƀʉʌɇɉɋɍɏͱͳͷϳάέήίόύώαβγδεζηθικλμνξοπρστυφχψωϊϋϗϙϛϝϟϡϣϥϧϩϫϭϯθϸϲϻͻͼͽѐёђѓєѕіїјљњћќѝўџабвгдежзийклмнопрстуфхцчшщъыьэюяѡѣѥѧѩѫѭѯѱѳѵѷѹѻѽѿҁҋҍҏґғҕҗҙқҝҟҡңҥҧҩҫҭүұҳҵҷҹһҽҿӏӂӄӆӈӊӌӎӑӓӕӗәӛӝӟӡӣӥӧөӫӭӯӱӳӵӷӹӻӽӿԁԃԅԇԉԋԍԏԑԓԕԗԙԛԝԟԡԣԥԧԩԫԭԯաբգդեզէըթժիլխծկհձղճմյնշոչպջռսվտրցւփքօֆⴀⴁⴂⴃⴄⴅⴆⴇⴈⴉⴊⴋⴌⴍⴎⴏⴐⴑⴒⴓⴔⴕⴖⴗⴘⴙⴚⴛⴜⴝⴞⴟⴠⴡⴢⴣⴤⴥⴧⴭꭰꭱꭲꭳꭴꭵꭶꭷꭸꭹꭺꭻꭼꭽꭾꭿꮀꮁꮂꮃꮄꮅꮆꮇꮈꮉꮊꮋꮌꮍꮎꮏꮐꮑꮒꮓꮔꮕꮖꮗꮘꮙꮚꮛꮜꮝꮞꮟꮠꮡꮢꮣꮤꮥꮦꮧꮨꮩꮪꮫꮬꮭꮮꮯꮰꮱꮲꮳꮴꮵꮶꮷꮸꮹꮺꮻꮼꮽꮾꮿᏸᏹᏺᏻᏼᏽᲊაბგდევზთიკლმნოპჟრსტუფქღყშჩცძწჭხჯჰჱჲჳჴჵჶჷჸჹჺჽჾჿḁḃḅḇḉḋḍḏḑḓḕḗḙḛḝḟḡḣḥḧḩḫḭḯḱḳḵḷḹḻḽḿṁṃṅṇṉṋṍṏṑṓṕṗṙṛṝṟṡṣṥṧṩṫṭṯṱṳṵṷṹṻṽṿẁẃẅẇẉẋẍẏẑẓẕßạảấầẩẫậắằẳẵặẹẻẽếềểễệỉịọỏốồổỗộớờởỡợụủứừửữựỳỵỷỹỻỽỿἀἁἂἃἄἅἆἇἐἑἒἓἔἕἠἡἢἣἤἥἦἧἰἱἲἳἴἵἶἷὀὁὂὃὄὅὑὓὕὗὠὡὢὣὤὥὦὧᾀᾁᾂᾃᾄᾅᾆᾇᾐᾑᾒᾓᾔᾕᾖᾗᾠᾡᾢᾣᾤᾥᾦᾧᾰᾱὰάᾳὲέὴήῃῐῑὶίῠῡὺύῥὸόὼώῳωkåⅎⅰⅱⅲⅳⅴⅵⅶⅷⅸⅹⅺⅻⅼⅽⅾⅿↄⓐⓑⓒⓓⓔⓕⓖⓗⓘⓙⓚⓛⓜⓝⓞⓟⓠⓡⓢⓣⓤⓥⓦⓧⓨⓩⰰⰱⰲⰳⰴⰵⰶⰷⰸⰹⰺⰻⰼⰽⰾⰿⱀⱁⱂⱃⱄⱅⱆⱇⱈⱉⱊⱋⱌⱍⱎⱏⱐⱑⱒⱓⱔⱕⱖⱗⱘⱙⱚⱛⱜⱝⱞⱟⱡɫᵽɽⱨⱪⱬɑɱɐɒⱳⱶȿɀⲁⲃⲅⲇⲉⲋⲍⲏⲑⲓⲕⲗⲙⲛⲝⲟⲡⲣⲥⲧⲩⲫⲭⲯⲱⲳⲵⲷⲹⲻⲽⲿⳁⳃⳅⳇⳉⳋⳍⳏⳑⳓⳕⳗⳙⳛⳝⳟⳡⳣⳬⳮⳳꙁꙃꙅꙇꙉꙋꙍꙏꙑꙓꙕꙗꙙꙛꙝꙟꙡꙣꙥꙧꙩꙫꙭꚁꚃꚅꚇꚉꚋꚍꚏꚑꚓꚕꚗꚙꚛꜣꜥꜧꜩꜫꜭꜯꜳꜵꜷꜹꜻꜽꜿꝁꝃꝅꝇꝉꝋꝍꝏꝑꝓꝕꝗꝙꝛꝝꝟꝡꝣꝥꝧꝩꝫꝭꝯꝺꝼᵹꝿꞁꞃꞅꞇꞌɥꞑꞓꞗꞙꞛꞝꞟꞡꞣꞥꞧꞩɦɜɡɬɪʞʇʝꭓꞵꞷꞹꞻꞽꞿꟁꟃꞔʂᶎꟈꟊɤꟍꟑꟗꟙꟛƛꟶａｂｃｄｅｆｇｈｉｊｋｌｍｎｏｐｑｒｓｔｕｖｗｘｙｚ𐐨𐐩𐐪𐐫𐐬𐐭𐐮𐐯𐐰𐐱𐐲𐐳𐐴𐐵𐐶𐐷𐐸𐐹𐐺𐐻𐐼𐐽𐐾𐐿𐑀𐑁𐑂𐑃𐑄𐑅𐑆𐑇𐑈𐑉𐑊𐑋𐑌𐑍𐑎𐑏𐓘𐓙𐓚𐓛𐓜𐓝𐓞𐓟𐓠𐓡𐓢𐓣𐓤𐓥𐓦𐓧𐓨𐓩𐓪𐓫𐓬𐓭𐓮𐓯𐓰𐓱𐓲𐓳𐓴𐓵𐓶𐓷𐓸𐓹𐓺𐓻𐖗𐖘𐖙𐖚𐖛𐖜𐖝𐖞𐖟𐖠𐖡𐖣𐖤𐖥𐖦𐖧𐖨𐖩𐖪𐖫𐖬𐖭𐖮𐖯𐖰𐖱𐖳𐖴𐖵𐖶𐖷𐖸𐖹𐖻𐖼𐳀𐳁𐳂𐳃𐳄𐳅𐳆𐳇𐳈𐳉𐳊𐳋𐳌𐳍𐳎𐳏𐳐𐳑𐳒𐳓𐳔𐳕𐳖𐳗𐳘𐳙𐳚𐳛𐳜𐳝𐳞𐳟𐳠𐳡𐳢𐳣𐳤𐳥𐳦𐳧𐳨𐳩𐳪𐳫𐳬𐳭𐳮𐳯𐳰𐳱𐳲𐵰𐵱𐵲𐵳𐵴𐵵𐵶𐵷𐵸𐵹𐵺𐵻𐵼𐵽𐵾𐵿𐶀𐶁𐶂𐶃𐶄𐶅𑣀𑣁𑣂𑣃𑣄𑣅𑣆𑣇𑣈𑣉𑣊𑣋𑣌𑣍𑣎𑣏𑣐𑣑𑣒𑣓𑣔𑣕𑣖𑣗𑣘𑣙𑣚𑣛𑣜𑣝𑣞𑣟𖹠𖹡𖹢𖹣𖹤𖹥𖹦𖹧𖹨𖹩𖹪𖹫𖹬𖹭𖹮𖹯𖹰𖹱𖹲𖹳𖹴𖹵𖹶𖹷𖹸𖹹𖹺𖹻𖹼𖹽𖹾𖹿𞤢𞤣𞤤𞤥𞤦𞤧𞤨𞤩𞤪𞤫𞤬𞤭𞤮𞤯𞤰𞤱𞤲𞤳𞤴𞤵𞤶𞤷𞤸𞤹𞤺𞤻𞤼𞤽𞤾𞤿𞥀𞥁𞥂𞥃');
    END IF;
    IF NEW.normalized_value IS DISTINCT FROM candidate THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'entities_identifier_normalization_invalid';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.entities_assert_entity_child_v1() FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.entities_assert_entity_envelope_update_v1()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$
DECLARE
    source_count integer;
BEGIN
    IF NEW.record_type = 'host' THEN
        SELECT count(*)
          INTO source_count
          FROM public.hosts h
         WHERE h.record_id = NEW.record_id
           AND h.incident_id = NEW.incident_id
           AND h.row_version = NEW.row_version
           AND h.created_at = NEW.created_at
           AND h.updated_at = NEW.updated_at
           AND h.created_by_user_id = NEW.created_by_user_id
           AND h.updated_by_user_id = NEW.updated_by_user_id;
    ELSIF NEW.record_type = 'identity' THEN
        SELECT count(*)
          INTO source_count
          FROM public.identities i
         WHERE i.record_id = NEW.record_id
           AND i.incident_id = NEW.incident_id
           AND i.row_version = NEW.row_version
           AND i.created_at = NEW.created_at
           AND i.updated_at = NEW.updated_at
           AND i.created_by_user_id = NEW.created_by_user_id
           AND i.updated_by_user_id = NEW.updated_by_user_id;
    ELSE
        RETURN NEW;
    END IF;
    IF source_count <> 1 THEN
        RAISE EXCEPTION USING
            ERRCODE = '23514',
            MESSAGE = 'entities_envelope_source_mismatch';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.entities_assert_entity_envelope_update_v1() FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.entities_assert_entity_source_v1()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$
DECLARE
    envelope public.records%ROWTYPE;
    target_incident_id uuid;
    target_state text;
BEGIN
    SELECT *
      INTO envelope
      FROM public.records
     WHERE record_id = NEW.record_id;
    IF NOT FOUND THEN
        RAISE EXCEPTION USING
            ERRCODE = '23514',
            MESSAGE = 'entities_source_envelope_missing';
    END IF;
    IF envelope.incident_id IS DISTINCT FROM NEW.incident_id
        OR envelope.record_type IS DISTINCT FROM TG_ARGV[0]
        OR envelope.row_version IS DISTINCT FROM NEW.row_version
        OR envelope.created_at IS DISTINCT FROM NEW.created_at
        OR envelope.updated_at IS DISTINCT FROM NEW.updated_at
        OR envelope.created_by_user_id IS DISTINCT FROM NEW.created_by_user_id
        OR envelope.updated_by_user_id IS DISTINCT FROM NEW.updated_by_user_id THEN
        RAISE EXCEPTION USING
            ERRCODE = '23514',
            MESSAGE = 'entities_source_envelope_mismatch';
    END IF;

    IF TG_ARGV[0] = 'host' THEN
        IF NEW.host_state = 'merged' THEN
            IF NEW.merged_into_record_id = NEW.record_id THEN
                RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'entities_source_merge_self_reference';
            END IF;
            SELECT incident_id, host_state
              INTO target_incident_id, target_state
              FROM public.hosts
             WHERE record_id = NEW.merged_into_record_id;
        ELSE
            RETURN NEW;
        END IF;
    ELSE
        IF NEW.identity_state = 'merged' THEN
            IF NEW.merged_into_record_id = NEW.record_id THEN
                RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'entities_source_merge_self_reference';
            END IF;
            SELECT incident_id, identity_state
              INTO target_incident_id, target_state
              FROM public.identities
             WHERE record_id = NEW.merged_into_record_id;
        ELSE
            RETURN NEW;
        END IF;
    END IF;
    IF NOT FOUND
        OR target_incident_id IS DISTINCT FROM NEW.incident_id
        OR target_state = 'merged' THEN
        RAISE EXCEPTION USING
            ERRCODE = '23514',
            MESSAGE = 'entities_source_merge_target_invalid';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.entities_assert_entity_source_v1() FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.entities_reject_entity_source_delete_v1()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$
BEGIN
    IF EXISTS (
        SELECT 1
          FROM public.records r
         WHERE r.record_id = OLD.record_id
           AND r.record_type = TG_ARGV[0]
    ) THEN
        RAISE EXCEPTION USING
            ERRCODE = '23514',
            MESSAGE = 'entities_source_delete_requires_envelope_delete';
    END IF;
    RETURN OLD;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.entities_reject_entity_source_delete_v1() FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.entities_sync_active_identifier_claims_v1()
 RETURNS trigger
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
BEGIN
	IF pg_catalog.current_setting(
		'cartulary.entities_defer_active_identifier_claims',
		true
	) = 'on' THEN
		RETURN COALESCE(NEW, OLD);
	END IF;
    IF TG_OP = 'DELETE' THEN
        PERFORM public.entities_refresh_active_identifier_claims_v1(
            OLD.record_id
        );
        RETURN OLD;
    END IF;
    IF TG_OP = 'UPDATE' AND OLD.record_id IS DISTINCT FROM NEW.record_id THEN
        PERFORM public.entities_refresh_active_identifier_claims_v1(
            OLD.record_id
        );
    END IF;
    PERFORM public.entities_refresh_active_identifier_claims_v1(
        NEW.record_id
    );
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.entities_sync_active_identifier_claims_v1() FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.entities_reject_retained_bundle_validation() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog, public AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM public.entities_bundle_validation_binding WHERE transaction_id = NEW.transaction_id)
       OR EXISTS (SELECT 1 FROM public.entities_bundle_validation_nodes WHERE transaction_id = NEW.transaction_id)
       OR EXISTS (SELECT 1 FROM public.entities_bundle_validation_mentions WHERE transaction_id = NEW.transaction_id)
       OR EXISTS (SELECT 1 FROM public.entities_bundle_validation_associations WHERE transaction_id = NEW.transaction_id)
       OR EXISTS (SELECT 1 FROM public.entities_bundle_validation_claims WHERE transaction_id = NEW.transaction_id) THEN
        RAISE EXCEPTION 'incident import validation work must be released before commit';
    END IF;
    RETURN NULL;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.entities_reject_retained_bundle_validation() FROM PUBLIC;

-- Identifier claims are kept for a set of records with one statement. Each helper
-- takes a record array and matches it with = ANY, so no plan reads a record
-- outside the set. The refresh for one record passes a set of one.
-- +goose StatementBegin
CREATE FUNCTION public.entities_expected_active_identifier_claims_v2(target_record_ids uuid[])
 RETURNS TABLE(incident_id uuid, entity_type text, identifier_type text, normalized_value text, record_id uuid)
 LANGUAGE sql
 STABLE
 SET search_path = pg_catalog, public
AS $$
    SELECT DISTINCT expected.incident_id, expected.entity_type,
           expected.identifier_type, expected.normalized_value,
           expected.record_id
      FROM (
        SELECT h.incident_id, 'host'::text AS entity_type,
               candidate.identifier_type,
               public.entities_normalize_identifier_v1(
                   candidate.identifier_type,
                   candidate.raw_value
               ) AS normalized_value,
               h.record_id
          FROM public.hosts h
          JOIN public.records r
            ON r.record_id = h.record_id
           AND r.incident_id = h.incident_id
           AND r.record_type = 'host'
          CROSS JOIN LATERAL (VALUES
              ('aad_device_id'::text, h.aad_device_id),
              ('fqdn'::text, h.fqdn),
              ('hostname'::text, h.hostname)
          ) AS candidate(identifier_type, raw_value)
         WHERE r.deleted_at IS NULL
           AND h.host_state IN ('stub', 'canonical')
           AND candidate.raw_value IS NOT NULL
           AND h.record_id = ANY(target_record_ids)
        UNION ALL
        SELECT i.incident_id, 'identity'::text,
               candidate.identifier_type,
               public.entities_normalize_identifier_v1(
                   candidate.identifier_type,
                   candidate.raw_value
               ),
               i.record_id
          FROM public.identities i
          JOIN public.records r
            ON r.record_id = i.record_id
           AND r.incident_id = i.incident_id
           AND r.record_type = 'identity'
          CROSS JOIN LATERAL (VALUES
              ('aad_object_id'::text, i.aad_object_id),
              ('sid'::text, i.sid),
              ('upn'::text, i.upn),
              ('email'::text, i.email::text),
              ('sam_account_name'::text, i.sam_account_name)
          ) AS candidate(identifier_type, raw_value)
         WHERE r.deleted_at IS NULL
           AND i.identity_state IN ('stub', 'canonical')
           AND candidate.raw_value IS NOT NULL
           AND i.record_id = ANY(target_record_ids)
        UNION ALL
        SELECT p.incident_id, p.entity_type, p.identifier_type,
               p.normalized_value, p.record_id
          FROM public.entity_preserved_identifiers p
          JOIN public.records r
            ON r.record_id = p.record_id
           AND r.incident_id = p.incident_id
           AND r.record_type = p.entity_type
          LEFT JOIN public.hosts h
            ON p.entity_type = 'host'
           AND h.record_id = p.record_id
          LEFT JOIN public.identities i
            ON p.entity_type = 'identity'
           AND i.record_id = p.record_id
         WHERE r.deleted_at IS NULL
           AND p.deleted_at IS NULL
           AND p.classification = 'exact_match_reuse'
           AND p.record_id = ANY(target_record_ids)
           AND (
               (p.entity_type = 'host'
                   AND h.host_state IN ('stub', 'canonical'))
               OR (p.entity_type = 'identity'
                   AND i.identity_state IN ('stub', 'canonical'))
           )
      ) AS expected
     WHERE expected.normalized_value IS NOT NULL
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.entities_expected_active_identifier_claims_v2(target_record_ids uuid[]) FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.entities_release_active_identifier_claims_v2(target_record_ids uuid[])
 RETURNS bigint
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
DECLARE
    released_count bigint;
BEGIN
    DELETE FROM public.entity_active_identifier_claims
     WHERE record_id = ANY(target_record_ids);
    GET DIAGNOSTICS released_count = ROW_COUNT;
    RETURN released_count;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.entities_release_active_identifier_claims_v2(target_record_ids uuid[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.entities_release_active_identifier_claims_v2(target_record_ids uuid[]) TO cartulary_runtime;

-- +goose StatementBegin
CREATE FUNCTION public.entities_refresh_active_identifier_claims_v2(target_record_ids uuid[])
 RETURNS bigint
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
DECLARE
    refreshed_count bigint;
BEGIN
    DELETE FROM public.entity_active_identifier_claims
     WHERE record_id = ANY(target_record_ids);
    INSERT INTO public.entity_active_identifier_claims (
        incident_id,
        entity_type,
        identifier_type,
        normalized_value,
        record_id
    )
    SELECT expected.incident_id, expected.entity_type,
           expected.identifier_type, expected.normalized_value,
           expected.record_id
      FROM public.entities_expected_active_identifier_claims_v2(
          target_record_ids
      ) expected
     ORDER BY expected.incident_id, expected.entity_type,
              expected.identifier_type, expected.normalized_value;
    GET DIAGNOSTICS refreshed_count = ROW_COUNT;
    RETURN refreshed_count;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.entities_refresh_active_identifier_claims_v2(target_record_ids uuid[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.entities_refresh_active_identifier_claims_v2(target_record_ids uuid[]) TO cartulary_runtime;

-- +goose StatementBegin
CREATE FUNCTION public.entities_refresh_active_identifier_claims_v1(target_record_id uuid)
 RETURNS bigint
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
    SELECT public.entities_refresh_active_identifier_claims_v2(ARRAY[target_record_id])
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.entities_refresh_active_identifier_claims_v1(target_record_id uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.entities_refresh_active_identifier_claims_v1(target_record_id uuid) TO cartulary_runtime;

-- +goose StatementBegin
CREATE FUNCTION public.entities_rebuild_active_identifier_claims_v1()
 RETURNS bigint
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
DECLARE
    rebuilt_count bigint;
BEGIN
    LOCK TABLE public.records IN SHARE MODE;
    LOCK TABLE public.hosts IN SHARE MODE;
    LOCK TABLE public.identities IN SHARE MODE;
    LOCK TABLE public.entity_preserved_identifiers IN SHARE MODE;
    LOCK TABLE public.entity_active_identifier_claims IN EXCLUSIVE MODE;
    DELETE FROM public.entity_active_identifier_claims;
    INSERT INTO public.entity_active_identifier_claims (
        incident_id,
        entity_type,
        identifier_type,
        normalized_value,
        record_id
    )
    SELECT incident_id, entity_type, identifier_type,
           normalized_value, record_id
      FROM public.entities_expected_active_identifier_claims_v2(ARRAY(
          SELECT record_id FROM public.hosts
          UNION ALL
          SELECT record_id FROM public.identities
      ))
     ORDER BY incident_id, entity_type, identifier_type, normalized_value;
    GET DIAGNOSTICS rebuilt_count = ROW_COUNT;
    RETURN rebuilt_count;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.entities_rebuild_active_identifier_claims_v1() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.entities_rebuild_active_identifier_claims_v1() TO cartulary_recovery;

-- +goose StatementBegin
CREATE FUNCTION public.entities_active_identifier_claims_are_valid_v1()
 RETURNS boolean
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
    WITH expected AS (
        SELECT *
          FROM public.entities_expected_active_identifier_claims_v2(ARRAY(
              SELECT record_id FROM public.hosts
              UNION ALL
              SELECT record_id FROM public.identities
          ))
    ), difference AS (
        (SELECT * FROM expected
         EXCEPT
         SELECT incident_id, entity_type, identifier_type,
                normalized_value, record_id
           FROM public.entity_active_identifier_claims)
        UNION ALL
        (SELECT incident_id, entity_type, identifier_type,
                normalized_value, record_id
           FROM public.entity_active_identifier_claims
         EXCEPT
         SELECT * FROM expected)
    )
    SELECT NOT EXISTS (SELECT 1 FROM difference)
    AND NOT EXISTS (
        SELECT 1 FROM public.hosts h FULL JOIN public.records r
          ON r.record_id=h.record_id AND r.record_type='host'
        LEFT JOIN public.hosts target ON target.record_id=h.merged_into_record_id
        WHERE (h.record_id IS NOT NULL OR r.record_type='host') AND (
          h.record_id IS NULL OR r.record_id IS NULL
          OR (h.incident_id,h.row_version,h.created_at,h.updated_at,h.created_by_user_id,h.updated_by_user_id)
             IS DISTINCT FROM (r.incident_id,r.row_version,r.created_at,r.updated_at,r.created_by_user_id,r.updated_by_user_id)
          OR (h.host_state='merged' AND (target.record_id IS NULL OR target.record_id=h.record_id
             OR target.incident_id IS DISTINCT FROM h.incident_id OR target.host_state='merged')))
    )
    AND NOT EXISTS (
        SELECT 1 FROM public.identities i FULL JOIN public.records r
          ON r.record_id=i.record_id AND r.record_type='identity'
        LEFT JOIN public.identities target ON target.record_id=i.merged_into_record_id
        WHERE (i.record_id IS NOT NULL OR r.record_type='identity') AND (
          i.record_id IS NULL OR r.record_id IS NULL
          OR (i.incident_id,i.row_version,i.created_at,i.updated_at,i.created_by_user_id,i.updated_by_user_id)
             IS DISTINCT FROM (r.incident_id,r.row_version,r.created_at,r.updated_at,r.created_by_user_id,r.updated_by_user_id)
          OR (i.identity_state='merged' AND (target.record_id IS NULL OR target.record_id=i.record_id
             OR target.incident_id IS DISTINCT FROM i.incident_id OR target.identity_state='merged')))
    )
    AND NOT EXISTS (
        SELECT 1 FROM public.entity_aliases a
        WHERE a.raw_text IS DISTINCT FROM normalize(public.entities_trim_unicode_space_v1(a.raw_text), NFC)
           OR a.normalized_text::text IS DISTINCT FROM a.raw_text
           OR (a.entity_type='host' AND NOT EXISTS (SELECT 1 FROM public.hosts h WHERE h.record_id=a.record_id AND h.incident_id=a.incident_id))
           OR (a.entity_type='identity' AND NOT EXISTS (SELECT 1 FROM public.identities i WHERE i.record_id=a.record_id AND i.incident_id=a.incident_id))
    )
    AND NOT EXISTS (
        SELECT 1 FROM public.entity_preserved_identifiers p
        WHERE public.entities_normalize_identifier_v1(p.identifier_type,p.raw_value) IS NULL
           OR p.normalized_value IS DISTINCT FROM public.entities_normalize_identifier_v1(p.identifier_type,p.raw_value)
           OR NOT ((p.entity_type='host' AND p.identifier_type IN ('aad_device_id','fqdn','hostname'))
              OR (p.entity_type='identity' AND p.identifier_type IN ('aad_object_id','sid','upn','email','sam_account_name')))
           OR (p.entity_type='host' AND NOT EXISTS (SELECT 1 FROM public.hosts h WHERE h.record_id=p.record_id AND h.incident_id=p.incident_id))
           OR (p.entity_type='identity' AND NOT EXISTS (SELECT 1 FROM public.identities i WHERE i.record_id=p.record_id AND i.incident_id=p.incident_id))
    )
    AND NOT EXISTS (
        SELECT 1 FROM public.entity_mentions m
        JOIN public.records source ON source.record_id=m.source_record_id
        LEFT JOIN public.records target ON target.record_id=m.resolved_record_id
        WHERE m.resolution_status='resolved' AND (target.record_id IS NULL
          OR target.incident_id IS DISTINCT FROM source.incident_id
          OR target.record_type IS DISTINCT FROM m.entity_type)
    )
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.entities_active_identifier_claims_are_valid_v1() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.entities_active_identifier_claims_are_valid_v1() TO cartulary_recovery;

CREATE TRIGGER entities_assert_entity_alias BEFORE INSERT OR UPDATE ON public.entity_aliases FOR EACH ROW EXECUTE FUNCTION public.entities_assert_entity_child_v1();

CREATE TRIGGER entities_assert_entity_mention BEFORE INSERT OR UPDATE ON public.entity_mentions FOR EACH ROW EXECUTE FUNCTION public.entities_assert_entity_child_v1();

CREATE TRIGGER entities_assert_entity_preserved_identifier BEFORE INSERT OR UPDATE ON public.entity_preserved_identifiers FOR EACH ROW EXECUTE FUNCTION public.entities_assert_entity_child_v1();

CREATE TRIGGER entity_preserved_identifiers_sync_active_claims AFTER INSERT OR DELETE OR UPDATE ON public.entity_preserved_identifiers FOR EACH ROW EXECUTE FUNCTION public.entities_sync_active_identifier_claims_v1();
ALTER TABLE public.entity_preserved_identifiers ENABLE ALWAYS TRIGGER entity_preserved_identifiers_sync_active_claims;

CREATE TRIGGER entities_assert_host_source BEFORE INSERT OR UPDATE ON public.hosts FOR EACH ROW EXECUTE FUNCTION public.entities_assert_entity_source_v1('host');

CREATE CONSTRAINT TRIGGER entities_reject_host_source_delete AFTER DELETE ON public.hosts DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.entities_reject_entity_source_delete_v1('host');

CREATE TRIGGER entities_assert_identity_source BEFORE INSERT OR UPDATE ON public.identities FOR EACH ROW EXECUTE FUNCTION public.entities_assert_entity_source_v1('identity');

CREATE CONSTRAINT TRIGGER entities_reject_identity_source_delete AFTER DELETE ON public.identities DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.entities_reject_entity_source_delete_v1('identity');

CREATE CONSTRAINT TRIGGER entities_assert_entity_envelope_update AFTER UPDATE OF incident_id, record_type, row_version, created_at, updated_at, created_by_user_id, updated_by_user_id ON public.records DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.entities_assert_entity_envelope_update_v1();

CREATE TRIGGER records_sync_entity_active_identifier_claims AFTER INSERT OR DELETE OR UPDATE OF record_id, incident_id, record_type, deleted_at ON public.records FOR EACH ROW EXECUTE FUNCTION public.entities_sync_active_identifier_claims_v1();
ALTER TABLE public.records ENABLE ALWAYS TRIGGER records_sync_entity_active_identifier_claims;

CREATE CONSTRAINT TRIGGER entities_bundle_validation_binding_empty_commit
AFTER INSERT OR UPDATE ON public.entities_bundle_validation_binding
DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.entities_reject_retained_bundle_validation();

CREATE CONSTRAINT TRIGGER entities_bundle_validation_nodes_empty_commit
AFTER INSERT OR UPDATE ON public.entities_bundle_validation_nodes
DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.entities_reject_retained_bundle_validation();

CREATE CONSTRAINT TRIGGER entities_bundle_validation_mentions_empty_commit
AFTER INSERT OR UPDATE ON public.entities_bundle_validation_mentions
DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.entities_reject_retained_bundle_validation();

CREATE CONSTRAINT TRIGGER entities_bundle_validation_associations_empty_commit
AFTER INSERT OR UPDATE ON public.entities_bundle_validation_associations
DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.entities_reject_retained_bundle_validation();

CREATE CONSTRAINT TRIGGER entities_bundle_validation_claims_empty_commit
AFTER INSERT OR UPDATE ON public.entities_bundle_validation_claims
DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.entities_reject_retained_bundle_validation();

CREATE TRIGGER hosts_sync_active_identifier_claims_insert_delete AFTER INSERT OR DELETE ON public.hosts FOR EACH ROW EXECUTE FUNCTION public.entities_sync_active_identifier_claims_v1();
ALTER TABLE public.hosts ENABLE ALWAYS TRIGGER hosts_sync_active_identifier_claims_insert_delete;

-- An update refreshes claims only when a value that the expected claims read has
-- changed. The envelope columns are not such values.
CREATE TRIGGER hosts_sync_active_identifier_claims_update AFTER UPDATE ON public.hosts FOR EACH ROW
    WHEN ((OLD.record_id, OLD.incident_id, OLD.host_state, OLD.aad_device_id, OLD.fqdn, OLD.hostname)
        IS DISTINCT FROM (NEW.record_id, NEW.incident_id, NEW.host_state, NEW.aad_device_id, NEW.fqdn, NEW.hostname))
    EXECUTE FUNCTION public.entities_sync_active_identifier_claims_v1();
ALTER TABLE public.hosts ENABLE ALWAYS TRIGGER hosts_sync_active_identifier_claims_update;

CREATE TRIGGER identities_sync_active_identifier_claims_insert_delete AFTER INSERT OR DELETE ON public.identities FOR EACH ROW EXECUTE FUNCTION public.entities_sync_active_identifier_claims_v1();
ALTER TABLE public.identities ENABLE ALWAYS TRIGGER identities_sync_active_identifier_claims_insert_delete;

-- As for hosts. email is citext and is compared as text here, so a change of case
-- alone still refreshes.
CREATE TRIGGER identities_sync_active_identifier_claims_update AFTER UPDATE ON public.identities FOR EACH ROW
    WHEN ((OLD.record_id, OLD.incident_id, OLD.identity_state, OLD.aad_object_id, OLD.sid, OLD.upn, OLD.email::text, OLD.sam_account_name)
        IS DISTINCT FROM (NEW.record_id, NEW.incident_id, NEW.identity_state, NEW.aad_object_id, NEW.sid, NEW.upn, NEW.email::text, NEW.sam_account_name))
    EXECUTE FUNCTION public.entities_sync_active_identifier_claims_v1();
ALTER TABLE public.identities ENABLE ALWAYS TRIGGER identities_sync_active_identifier_claims_update;

-- ==========================================================================
-- 5. Indicators, assessments, links, tasks and decisions
-- ==========================================================================

-- ---- Indicators ----

CREATE TABLE public.indicators (
    record_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    indicator_type text NOT NULL,
    value_kind text NOT NULL,
    display_value text NOT NULL,
    normalized_value text NOT NULL,
    dedupe_key text NOT NULL,
    defanged_value text,
    hash_algorithm text,
    hash_value text,
    stix_pattern text,
    CONSTRAINT indicators_pkey PRIMARY KEY (record_id),
    CONSTRAINT indicators_incident_record_key UNIQUE (incident_id, record_id),
    CONSTRAINT indicators_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT indicators_record_envelope_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT indicators_dedupe_key_ck CHECK (dedupe_key =
CASE
    WHEN indicator_type = 'text'::text THEN 'text:'::text || encode(public.digest(normalized_value, 'sha256'::text), 'hex'::text)
    ELSE (indicator_type || ':'::text) || normalized_value
END AND octet_length(dedupe_key) >= 1 AND octet_length(dedupe_key) <= 32784),
    CONSTRAINT indicators_hash_pair_ck CHECK (hash_algorithm IS NULL AND hash_value IS NULL OR hash_algorithm IS NOT NULL AND hash_value IS NOT NULL),
    CONSTRAINT indicators_hash_value_ck CHECK (hash_value IS NULL OR hash_value ~ '^[0-9a-f]+$'::text),
    CONSTRAINT indicators_indicator_type_ck CHECK (indicator_type = ANY (ARRAY['ipv4_addr'::text, 'ipv6_addr'::text, 'domain_name'::text, 'url'::text, 'sha256'::text, 'email_addr'::text, 'registry_key'::text, 'process_name'::text, 'text'::text])),
    CONSTRAINT indicators_ip_value_kind_ck CHECK ((indicator_type <> ALL (ARRAY['ipv4_addr'::text, 'ipv6_addr'::text])) OR value_kind = 'atomic'::text),
    CONSTRAINT indicators_registry_value_kind_ck CHECK (value_kind = 'atomic'::text OR value_kind = 'reference'::text AND (indicator_type = ANY (ARRAY['url'::text, 'registry_key'::text, 'process_name'::text, 'text'::text])) OR value_kind = 'pattern'::text AND indicator_type = 'text'::text),
    CONSTRAINT indicators_required_text_ck CHECK (
        octet_length(display_value) > 0 AND octet_length(dedupe_key) > 0
        AND octet_length(normalized_value) > 0
        AND (hash_algorithm IS NULL OR octet_length(hash_algorithm) > 0)
        AND (hash_value IS NULL OR octet_length(hash_value) > 0)
    ),
    CONSTRAINT indicators_value_kind_check CHECK (value_kind = ANY (ARRAY['atomic'::text, 'pattern'::text, 'reference'::text]))
);
REVOKE ALL ON TABLE public.indicators FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.indicators TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.indicators TO cartulary_recovery;
REVOKE ALL ON TYPE public.indicators FROM PUBLIC;
CREATE INDEX indicators_incident_normalized_lookup_idx ON public.indicators USING btree (incident_id, indicator_type, public.digest(normalized_value, 'sha256'::text), record_id);

CREATE TABLE public.indicator_active_identities (
    incident_id uuid NOT NULL,
    indicator_type text NOT NULL,
    dedupe_key text NOT NULL,
    indicator_record_id uuid NOT NULL,
    dedupe_sha256 bytea GENERATED ALWAYS AS (public.digest(dedupe_key, 'sha256'::text)) STORED NOT NULL,
    CONSTRAINT indicator_active_identities_pkey PRIMARY KEY (incident_id, indicator_type, dedupe_sha256),
    CONSTRAINT indicator_active_identities_record_key UNIQUE (indicator_record_id),
    CONSTRAINT indicator_active_identities_indicator_fkey FOREIGN KEY (incident_id, indicator_record_id) REFERENCES public.indicators(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT indicator_active_identities_record_envelope_fkey FOREIGN KEY (incident_id, indicator_record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT indicator_active_identities_dedupe_ck CHECK (octet_length(dedupe_key) > 0 AND dedupe_key !~ '[[:cntrl:]]'::text),
    CONSTRAINT indicator_active_identities_exact_dedupe_ck CHECK ("left"(dedupe_key, length(indicator_type) + 1) = (indicator_type || ':'::text) AND octet_length(dedupe_key) >= 1 AND octet_length(dedupe_key) <= 32784),
    CONSTRAINT indicator_active_identities_exact_type_ck CHECK (indicator_type = ANY (ARRAY['ipv4_addr'::text, 'ipv6_addr'::text, 'domain_name'::text, 'url'::text, 'sha256'::text, 'email_addr'::text, 'registry_key'::text, 'process_name'::text, 'text'::text])),
    CONSTRAINT indicator_active_identities_type_ck CHECK (octet_length(indicator_type) > 0 AND indicator_type !~ '[[:cntrl:]]'::text)
);
REVOKE ALL ON TABLE public.indicator_active_identities FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.indicator_active_identities TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.indicator_active_identities TO cartulary_recovery;
REVOKE ALL ON TYPE public.indicator_active_identities FROM PUBLIC;
CREATE INDEX indicator_active_identities_incident_id_indicator_reco_f4132796 ON public.indicator_active_identities USING btree (incident_id, indicator_record_id);

CREATE TABLE public.indicator_observations (
    indicator_observation_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    source_record_id uuid NOT NULL,
    source_field_key text NOT NULL,
    origin_kind text NOT NULL,
    origin_locator text NOT NULL,
    observed_text text NOT NULL,
    parsed_indicator_type text,
    normalized_candidate text,
    resolution_status text NOT NULL,
    resolved_indicator_record_id uuid,
    row_version bigint DEFAULT 1 NOT NULL,
    created_by_user_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    resolved_by_user_id uuid,
    resolved_at timestamp with time zone,
    resolution_method text,
    deleted_at timestamp with time zone,
    deleted_by_user_id uuid,
    CONSTRAINT indicator_observations_pkey PRIMARY KEY (indicator_observation_id),
    CONSTRAINT indicator_observations_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT indicator_observations_deleted_by_user_id_fkey FOREIGN KEY (deleted_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT indicator_observations_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT indicator_observations_resolved_by_user_id_fkey FOREIGN KEY (resolved_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT indicator_observations_resolved_indicator_incident_fkey FOREIGN KEY (incident_id, resolved_indicator_record_id) REFERENCES public.indicators(incident_id, record_id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT indicator_observations_source_record_envelope_fkey FOREIGN KEY (incident_id, source_record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT indicator_observations_candidate_pair_ck CHECK ((parsed_indicator_type IS NULL) = (normalized_candidate IS NULL)),
    CONSTRAINT indicator_observations_origin_kind_ck CHECK (origin_kind = ANY (ARRAY['manual_entry'::text, 'clipboard_paste'::text, 'csv_import'::text, 'xlsx_import'::text, 'api_import'::text, 'extraction'::text, 'system'::text])),
    CONSTRAINT indicator_observations_parsed_type_ck CHECK (parsed_indicator_type IS NULL OR (parsed_indicator_type = ANY (ARRAY['ipv4_addr'::text, 'ipv6_addr'::text, 'domain_name'::text, 'url'::text, 'sha256'::text, 'email_addr'::text, 'registry_key'::text, 'process_name'::text, 'text'::text]))),
    CONSTRAINT indicator_observations_required_text_ck CHECK (octet_length(source_field_key) > 0 AND octet_length(origin_locator) > 0 AND octet_length(observed_text) > 0 AND (normalized_candidate IS NULL OR octet_length(normalized_candidate) > 0) AND (resolution_method IS NULL OR octet_length(resolution_method) > 0)),
    CONSTRAINT indicator_observations_resolution_status_check CHECK (resolution_status = ANY (ARRAY['unresolved'::text, 'resolved'::text, 'dismissed'::text])),
    CONSTRAINT indicator_observations_resolution_tuple_ck CHECK (resolution_status = 'unresolved'::text AND resolved_indicator_record_id IS NULL AND resolved_by_user_id IS NULL AND resolved_at IS NULL AND resolution_method IS NULL OR resolution_status = 'resolved'::text AND resolved_indicator_record_id IS NOT NULL AND resolved_by_user_id IS NOT NULL AND resolved_at IS NOT NULL AND resolution_method IS NOT NULL OR resolution_status = 'dismissed'::text AND resolved_indicator_record_id IS NULL AND resolved_by_user_id IS NOT NULL AND resolved_at IS NOT NULL AND resolution_method IS NOT NULL),
    CONSTRAINT indicator_observations_row_version_ck CHECK (row_version >= 1),
    CONSTRAINT indicator_observations_tombstone_pair_ck CHECK ((deleted_at IS NULL) = (deleted_by_user_id IS NULL))
);
REVOKE ALL ON TABLE public.indicator_observations FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.indicator_observations TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.indicator_observations TO cartulary_recovery;
REVOKE ALL ON TYPE public.indicator_observations FROM PUBLIC;
CREATE INDEX indicator_observations_candidate_lookup_idx ON public.indicator_observations USING btree (incident_id, parsed_indicator_type, normalized_candidate, indicator_observation_id) WHERE ((normalized_candidate IS NOT NULL) AND (deleted_at IS NULL));
CREATE INDEX indicator_observations_created_by_user_id_fk_idx ON public.indicator_observations USING btree (created_by_user_id);
CREATE INDEX indicator_observations_deleted_by_user_id_fk_idx ON public.indicator_observations USING btree (deleted_by_user_id);
CREATE INDEX indicator_observations_incident_id_resolved_indicator__f4dab861 ON public.indicator_observations USING btree (incident_id, resolved_indicator_record_id);
CREATE INDEX indicator_observations_incident_id_source_record_id_fk_idx ON public.indicator_observations USING btree (incident_id, source_record_id);
CREATE INDEX indicator_observations_resolved_by_user_id_fk_idx ON public.indicator_observations USING btree (resolved_by_user_id);
CREATE INDEX indicator_observations_resolved_lookup_idx ON public.indicator_observations USING btree (incident_id, resolution_status, resolved_indicator_record_id, created_at) WHERE (deleted_at IS NULL);
CREATE INDEX indicator_observations_source_lookup_idx ON public.indicator_observations USING btree (source_record_id, source_field_key, created_at, indicator_observation_id) WHERE (deleted_at IS NULL);

-- Work rows of one transaction, removed before commit.
CREATE TABLE public.indicators_bundle_validation_sources (
    id uuid NOT NULL,
    kind text NOT NULL,
    dedupe_key text NOT NULL,
    active boolean NOT NULL,
    transaction_id xid8 DEFAULT pg_current_xact_id() NOT NULL,
    CONSTRAINT indicators_bundle_validation_sources_pkey PRIMARY KEY (transaction_id, id),
    CONSTRAINT indicators_bundle_validation_sources_tx_ck CHECK (transaction_id = pg_current_xact_id())
);
REVOKE ALL ON TABLE public.indicators_bundle_validation_sources FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.indicators_bundle_validation_sources TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.indicators_bundle_validation_sources TO cartulary_recovery;
REVOKE ALL ON TYPE public.indicators_bundle_validation_sources FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.indicator_support_refs_are_valid(candidate jsonb)
 RETURNS boolean
 LANGUAGE plpgsql
 IMMUTABLE STRICT
 SET search_path = pg_catalog, public
AS $$
DECLARE
    member jsonb;
    raw text;
    support_record_id uuid;
    seen_support_record_ids uuid[] := ARRAY[]::uuid[];
BEGIN
    IF jsonb_typeof(candidate) <> 'array' THEN
        RETURN false;
    END IF;
    FOR member IN SELECT value FROM jsonb_array_elements(candidate)
    LOOP
        IF jsonb_typeof(member) <> 'string' THEN
            RETURN false;
        END IF;
        raw := member #>> '{}';
        BEGIN
            support_record_id := raw::uuid;
            IF raw <> support_record_id::text
                OR support_record_id = ANY(seen_support_record_ids) THEN
                RETURN false;
            END IF;
        EXCEPTION WHEN invalid_text_representation THEN
            RETURN false;
        END;
        seen_support_record_ids := array_append(
            seen_support_record_ids,
            support_record_id
        );
    END LOOP;
    RETURN true;
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.indicator_support_refs_are_valid(candidate jsonb) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.indicator_support_refs_are_valid(candidate jsonb) TO cartulary_runtime, cartulary_recovery;

CREATE TABLE public.indicator_state_intervals (
    indicator_state_interval_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    indicator_record_id uuid NOT NULL,
    lifecycle_state text NOT NULL,
    valid_from timestamp with time zone NOT NULL,
    valid_to timestamp with time zone,
    confidence integer,
    rationale text,
    support_refs jsonb DEFAULT '[]'::jsonb NOT NULL,
    assessor text,
    assessed_at timestamp with time zone DEFAULT now() NOT NULL,
    row_version bigint DEFAULT 1 NOT NULL,
    created_by_user_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    deleted_by_user_id uuid,
    CONSTRAINT indicator_state_intervals_pkey PRIMARY KEY (indicator_state_interval_id),
    CONSTRAINT indicator_state_intervals_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT indicator_state_intervals_deleted_by_user_id_fkey FOREIGN KEY (deleted_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT indicator_state_intervals_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT indicator_state_intervals_indicator_incident_fkey FOREIGN KEY (incident_id, indicator_record_id) REFERENCES public.indicators(incident_id, record_id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT indicator_state_intervals_confidence_check CHECK (confidence IS NULL OR confidence >= 0 AND confidence <= 100),
    CONSTRAINT indicator_state_intervals_lifecycle_state_ck CHECK (lifecycle_state = ANY (ARRAY['active'::text, 'benign'::text, 'false_positive'::text, 'retired'::text])),
    CONSTRAINT indicator_state_intervals_row_version_ck CHECK (row_version >= 1),
    CONSTRAINT indicator_state_intervals_support_refs_ck CHECK (public.indicator_support_refs_are_valid(support_refs)),
    CONSTRAINT indicator_state_intervals_tombstone_pair_ck CHECK ((deleted_at IS NULL) = (deleted_by_user_id IS NULL)),
    CONSTRAINT indicator_state_intervals_validity_ck CHECK (valid_to IS NULL OR valid_to >= valid_from)
);
REVOKE ALL ON TABLE public.indicator_state_intervals FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.indicator_state_intervals TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.indicator_state_intervals TO cartulary_recovery;
REVOKE ALL ON TYPE public.indicator_state_intervals FROM PUBLIC;
CREATE INDEX indicator_state_intervals_created_by_user_id_fk_idx ON public.indicator_state_intervals USING btree (created_by_user_id);
CREATE INDEX indicator_state_intervals_deleted_by_user_id_fk_idx ON public.indicator_state_intervals USING btree (deleted_by_user_id);
CREATE INDEX indicator_state_intervals_indicator_incident_fk_idx ON public.indicator_state_intervals USING btree (incident_id, indicator_record_id);
CREATE INDEX indicator_state_intervals_indicator_lookup_idx ON public.indicator_state_intervals USING btree (incident_id, indicator_record_id, valid_from DESC, indicator_state_interval_id DESC) WHERE (deleted_at IS NULL);

-- +goose StatementBegin
CREATE FUNCTION public.enforce_indicator_support_ref_incident()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$
DECLARE
    member jsonb;
    support_record_id uuid;
BEGIN
    IF NOT public.indicator_support_refs_are_valid(NEW.support_refs) THEN
        RAISE EXCEPTION 'indicator lifecycle support references are malformed'
            USING ERRCODE = '23514', CONSTRAINT = 'indicator_state_intervals_support_refs_ck';
    END IF;
    FOR member IN SELECT value FROM jsonb_array_elements(NEW.support_refs)
    LOOP
        support_record_id := (member #>> '{}')::uuid;
        IF NOT (EXISTS (
            SELECT 1 FROM public.records
             WHERE incident_id = NEW.incident_id AND record_id = support_record_id
        )) THEN
            RAISE EXCEPTION 'indicator lifecycle support reference is outside the incident'
                USING ERRCODE = '23514';
        END IF;
    END LOOP;
    RETURN NEW;
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.enforce_indicator_support_ref_incident() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.enforce_indicator_support_ref_incident() TO cartulary_runtime, cartulary_recovery;

-- +goose StatementBegin
CREATE FUNCTION public.indicator_active_identities_are_valid()
 RETURNS boolean
 LANGUAGE sql
 STABLE
 SET search_path = pg_catalog, public
AS $$
    WITH expected AS (
        SELECT indicator.incident_id, indicator.indicator_type, indicator.dedupe_key,
               indicator.record_id AS indicator_record_id
          FROM public.indicators AS indicator
          JOIN public.records AS envelope
            ON envelope.record_id = indicator.record_id
           AND envelope.incident_id = indicator.incident_id
           AND envelope.record_type = 'indicator'
         WHERE envelope.deleted_at IS NULL
    ), difference AS (
        (SELECT * FROM expected EXCEPT SELECT incident_id, indicator_type, dedupe_key, indicator_record_id FROM public.indicator_active_identities)
        UNION ALL
        (SELECT incident_id, indicator_type, dedupe_key, indicator_record_id FROM public.indicator_active_identities EXCEPT SELECT * FROM expected)
    )
    SELECT NOT EXISTS (SELECT 1 FROM difference)
    AND NOT EXISTS (
        SELECT 1 FROM public.indicator_state_intervals i,
            LATERAL jsonb_array_elements_text(i.support_refs) ref(id)
        WHERE NOT EXISTS (SELECT 1 FROM public.records r
            WHERE r.incident_id=i.incident_id AND r.record_id=ref.id::uuid)
    )
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.indicator_active_identities_are_valid() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.indicator_active_identities_are_valid() TO cartulary_recovery;

-- +goose StatementBegin
CREATE FUNCTION public.rebuild_indicator_active_identities()
 RETURNS bigint
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$
DECLARE
    rebuilt_count bigint;
BEGIN
    LOCK TABLE public.records IN SHARE MODE;
    LOCK TABLE public.indicators IN SHARE MODE;
    LOCK TABLE public.indicator_active_identities IN EXCLUSIVE MODE;
    DELETE FROM public.indicator_active_identities;
    INSERT INTO public.indicator_active_identities (
        incident_id, indicator_type, dedupe_key, indicator_record_id
    )
    SELECT indicator.incident_id, indicator.indicator_type, indicator.dedupe_key, indicator.record_id
      FROM public.indicators AS indicator
      JOIN public.records AS envelope
        ON envelope.record_id = indicator.record_id
       AND envelope.incident_id = indicator.incident_id
       AND envelope.record_type = 'indicator'
     WHERE envelope.deleted_at IS NULL
     ORDER BY indicator.incident_id, indicator.indicator_type, indicator.dedupe_key;
    GET DIAGNOSTICS rebuilt_count = ROW_COUNT;
    RETURN rebuilt_count;
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.rebuild_indicator_active_identities() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.rebuild_indicator_active_identities() TO cartulary_recovery;

-- +goose StatementBegin
CREATE FUNCTION public.sync_indicator_active_identity_from_indicator()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        DELETE FROM public.indicator_active_identities WHERE indicator_record_id = OLD.record_id;
        RETURN OLD;
    END IF;
    IF TG_OP = 'UPDATE'
       AND NEW.incident_id = OLD.incident_id
       AND NEW.indicator_type = OLD.indicator_type
       AND NEW.dedupe_key = OLD.dedupe_key THEN
        RETURN NEW;
    END IF;
    DELETE FROM public.indicator_active_identities WHERE indicator_record_id = NEW.record_id;
    INSERT INTO public.indicator_active_identities (
        incident_id, indicator_type, dedupe_key, indicator_record_id
    )
    SELECT NEW.incident_id, NEW.indicator_type, NEW.dedupe_key, NEW.record_id
      FROM public.records AS envelope
     WHERE envelope.record_id = NEW.record_id
       AND envelope.incident_id = NEW.incident_id
       AND envelope.record_type = 'indicator'
       AND envelope.deleted_at IS NULL;
    RETURN NEW;
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.sync_indicator_active_identity_from_indicator() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.sync_indicator_active_identity_from_indicator() TO cartulary_runtime, cartulary_recovery;

-- +goose StatementBegin
CREATE FUNCTION public.sync_indicator_active_identity_from_record()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        IF OLD.record_type = 'indicator' THEN
            DELETE FROM public.indicator_active_identities WHERE indicator_record_id = OLD.record_id;
        END IF;
        RETURN OLD;
    END IF;
    IF TG_OP = 'UPDATE'
       AND NEW.incident_id = OLD.incident_id
       AND NEW.record_type = OLD.record_type
       AND NEW.deleted_at IS NOT DISTINCT FROM OLD.deleted_at THEN
        RETURN NEW;
    END IF;
    IF NEW.record_type <> 'indicator' THEN
        IF TG_OP = 'UPDATE' AND OLD.record_type = 'indicator' THEN
            DELETE FROM public.indicator_active_identities WHERE indicator_record_id = OLD.record_id;
        END IF;
        RETURN NEW;
    END IF;
    DELETE FROM public.indicator_active_identities WHERE indicator_record_id = NEW.record_id;
    IF NEW.deleted_at IS NULL THEN
        INSERT INTO public.indicator_active_identities (
            incident_id, indicator_type, dedupe_key, indicator_record_id
        )
        SELECT indicator.incident_id, indicator.indicator_type, indicator.dedupe_key, indicator.record_id
          FROM public.indicators AS indicator
         WHERE indicator.record_id = NEW.record_id AND indicator.incident_id = NEW.incident_id;
    END IF;
    RETURN NEW;
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.sync_indicator_active_identity_from_record() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.sync_indicator_active_identity_from_record() TO cartulary_runtime, cartulary_recovery;

-- +goose StatementBegin
CREATE FUNCTION public.indicators_reject_retained_bundle_validation() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog, public AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM public.indicators_bundle_validation_sources WHERE transaction_id = NEW.transaction_id) THEN
        RAISE EXCEPTION 'incident import validation work must be released before commit';
    END IF;
    RETURN NULL;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.indicators_reject_retained_bundle_validation() FROM PUBLIC;

CREATE TRIGGER indicator_state_intervals_support_ref_incident BEFORE INSERT OR UPDATE ON public.indicator_state_intervals FOR EACH ROW EXECUTE FUNCTION public.enforce_indicator_support_ref_incident();

CREATE TRIGGER indicators_sync_active_identity AFTER INSERT OR DELETE OR UPDATE ON public.indicators FOR EACH ROW EXECUTE FUNCTION public.sync_indicator_active_identity_from_indicator();
ALTER TABLE public.indicators ENABLE ALWAYS TRIGGER indicators_sync_active_identity;

CREATE TRIGGER records_sync_indicator_active_identity AFTER INSERT OR DELETE OR UPDATE ON public.records FOR EACH ROW EXECUTE FUNCTION public.sync_indicator_active_identity_from_record();
ALTER TABLE public.records ENABLE ALWAYS TRIGGER records_sync_indicator_active_identity;

CREATE CONSTRAINT TRIGGER indicators_bundle_validation_sources_empty_commit
AFTER INSERT OR UPDATE ON public.indicators_bundle_validation_sources
DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.indicators_reject_retained_bundle_validation();

-- ---- Assessments ----

-- The runtime marks an assessment deleted and never deletes the row.
CREATE TABLE public.assessments (
    record_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    subject_record_id uuid NOT NULL,
    subject_type text NOT NULL,
    assessment_state text NOT NULL,
    confidence_score integer,
    assessor_user_id uuid NOT NULL,
    assessed_at timestamp with time zone DEFAULT now() NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    deleted_by_user_id uuid,
    rationale text NOT NULL,
    CONSTRAINT compromise_assessments_pkey PRIMARY KEY (record_id),
    CONSTRAINT assessments_incident_identity_key UNIQUE (incident_id, record_id),
    CONSTRAINT assessments_record_envelope_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT compromise_assessments_assessed_by_user_id_fkey FOREIGN KEY (assessor_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT compromise_assessments_deleted_by_user_id_fkey FOREIGN KEY (deleted_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT compromise_assessments_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT assessments_assessment_state_ck CHECK (assessment_state = ANY (ARRAY['unknown'::text, 'suspected'::text, 'confirmed'::text, 'disproven'::text, 'cleared'::text])),
    CONSTRAINT assessments_confidence_score_ck CHECK (confidence_score IS NULL OR confidence_score >= 0 AND confidence_score <= 100),
    CONSTRAINT assessments_subject_type_ck CHECK (subject_type = ANY (ARRAY['host'::text, 'identity'::text]))
);
REVOKE ALL ON TABLE public.assessments FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON TABLE public.assessments TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.assessments TO cartulary_recovery;
REVOKE ALL ON TYPE public.assessments FROM PUBLIC;
CREATE INDEX assessments_active_subject_lookup_idx ON public.assessments USING btree (incident_id, subject_type, subject_record_id, assessed_at DESC, record_id) WHERE (deleted_at IS NULL);
CREATE INDEX assessments_assessor_user_id_fk_idx ON public.assessments USING btree (assessor_user_id);
CREATE INDEX assessments_deleted_by_user_id_fk_idx ON public.assessments USING btree (deleted_by_user_id);

-- ---- Links ----

-- The runtime marks a link deleted and never deletes the row.
CREATE TABLE public.record_links (
    record_link_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    src_record_id uuid NOT NULL,
    dst_record_id uuid NOT NULL,
    link_type text NOT NULL,
    provenance text NOT NULL,
    confidence integer,
    owner_user_id uuid NOT NULL,
    decided_at timestamp with time zone DEFAULT now() NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    deleted_by_user_id uuid,
    created_by_user_id uuid NOT NULL,
    field_key text,
    CONSTRAINT record_links_pkey PRIMARY KEY (record_link_id),
    CONSTRAINT record_links_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT record_links_deleted_by_user_id_fkey FOREIGN KEY (deleted_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT record_links_dst_record_envelope_fkey FOREIGN KEY (incident_id, dst_record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT record_links_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT record_links_owner_user_id_fkey FOREIGN KEY (owner_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT record_links_src_record_envelope_fkey FOREIGN KEY (incident_id, src_record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT record_links_confidence_check CHECK (confidence IS NULL OR confidence >= 0 AND confidence <= 100),
    CONSTRAINT record_links_distinct_endpoints_ck CHECK (src_record_id <> dst_record_id),
    CONSTRAINT record_links_link_type_check CHECK (link_type = ANY (ARRAY['observed_on_host'::text, 'observed_as_identity'::text, 'references_indicator'::text, 'attached_evidence'::text, 'references_artifact'::text, 'derived_from'::text, 'merged_into'::text, 'supported_by'::text, 'references_record'::text, 'supersedes'::text])),
    CONSTRAINT record_links_provenance_check CHECK (provenance = ANY (ARRAY['manual'::text, 'auto_match'::text, 'import'::text, 'rollback'::text, 'system'::text]))
);
REVOKE ALL ON TABLE public.record_links FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON TABLE public.record_links TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.record_links TO cartulary_recovery;
REVOKE ALL ON TYPE public.record_links FROM PUBLIC;
CREATE UNIQUE INDEX record_links_active_identity_idx ON public.record_links (incident_id, src_record_id, dst_record_id, link_type, field_key) NULLS NOT DISTINCT WHERE deleted_at IS NULL;
CREATE INDEX record_links_active_null_field_incoming_page_idx ON public.record_links USING btree (incident_id, dst_record_id, link_type, created_at DESC, record_link_id DESC) WHERE ((deleted_at IS NULL) AND (field_key IS NULL));
CREATE INDEX record_links_active_null_field_outgoing_page_idx ON public.record_links USING btree (incident_id, src_record_id, link_type, created_at DESC, record_link_id DESC) WHERE ((deleted_at IS NULL) AND (field_key IS NULL));
CREATE INDEX record_links_active_party_ref_dst_lookup_idx ON public.record_links USING btree (incident_id, dst_record_id, link_type, field_key) WHERE ((deleted_at IS NULL) AND (field_key = ANY (ARRAY['comm_log.audience_party_ids'::text, 'comm_log.attendee_party_ids'::text])));
CREATE INDEX record_links_active_src_lookup_idx ON public.record_links USING btree (incident_id, src_record_id, link_type, dst_record_id) WHERE (deleted_at IS NULL);
CREATE UNIQUE INDEX record_links_active_timeline_supersedes_dst_idx ON public.record_links USING btree (incident_id, dst_record_id, link_type) WHERE ((deleted_at IS NULL) AND (link_type = 'supersedes'::text));
CREATE INDEX record_links_created_by_user_id_fk_idx ON public.record_links USING btree (created_by_user_id);
CREATE INDEX record_links_deleted_by_user_id_fk_idx ON public.record_links USING btree (deleted_by_user_id);
CREATE INDEX record_links_incident_dst_record_fk_idx ON public.record_links USING btree (incident_id, dst_record_id);
CREATE INDEX record_links_incident_src_record_fk_idx ON public.record_links USING btree (incident_id, src_record_id);
CREATE INDEX record_links_owner_user_id_fk_idx ON public.record_links USING btree (owner_user_id);

-- The runtime marks a tag deleted and never deletes the row.
CREATE TABLE public.record_tags (
    record_tag_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    record_id uuid NOT NULL,
    tag_name text NOT NULL,
    normalized_tag_name text NOT NULL,
    created_by_user_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    deleted_by_user_id uuid,
    CONSTRAINT record_tags_pkey PRIMARY KEY (record_tag_id),
    CONSTRAINT record_tags_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT record_tags_deleted_by_user_id_fkey FOREIGN KEY (deleted_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT record_tags_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT record_tags_record_envelope_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT record_tags_label_key_v1_ck
    CHECK (normalized_tag_name COLLATE "C" = public.cartulary_text_fold_key_v1(tag_name))
);
REVOKE ALL ON TABLE public.record_tags FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON TABLE public.record_tags TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.record_tags TO cartulary_recovery;
REVOKE ALL ON TYPE public.record_tags FROM PUBLIC;
CREATE UNIQUE INDEX record_tags_active_unique_idx ON public.record_tags USING btree (incident_id, record_id, normalized_tag_name) WHERE (deleted_at IS NULL);
CREATE INDEX record_tags_created_by_user_id_fk_idx ON public.record_tags USING btree (created_by_user_id);
CREATE INDEX record_tags_deleted_by_user_id_fk_idx ON public.record_tags USING btree (deleted_by_user_id);
CREATE INDEX record_tags_incident_record_fk_idx ON public.record_tags USING btree (incident_id, record_id);

-- Work rows of one transaction, removed before commit.
CREATE TABLE public.links_bundle_validation_links (
    record_link_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    src_record_id uuid NOT NULL,
    dst_record_id uuid NOT NULL,
    link_type text NOT NULL,
    provenance text NOT NULL,
    confidence integer,
    owner_user_id uuid NOT NULL,
    decided_at timestamp with time zone DEFAULT now() NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    deleted_by_user_id uuid,
    created_by_user_id uuid NOT NULL,
    field_key text,
    transaction_id xid8 DEFAULT pg_current_xact_id() NOT NULL,
    CONSTRAINT links_bundle_validation_links_pkey PRIMARY KEY (transaction_id, record_link_id),
    CONSTRAINT links_bundle_validation_links_tx_ck CHECK (transaction_id = pg_current_xact_id())
);
REVOKE ALL ON TABLE public.links_bundle_validation_links FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.links_bundle_validation_links TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.links_bundle_validation_links TO cartulary_recovery;
REVOKE ALL ON TYPE public.links_bundle_validation_links FROM PUBLIC;

CREATE TABLE public.links_bundle_validation_tags (
    record_tag_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    record_id uuid NOT NULL,
    tag_name text NOT NULL,
    normalized_tag_name text NOT NULL,
    created_by_user_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    deleted_by_user_id uuid,
    transaction_id xid8 DEFAULT pg_current_xact_id() NOT NULL,
    CONSTRAINT links_bundle_validation_tags_pkey PRIMARY KEY (transaction_id, record_tag_id),
    CONSTRAINT links_bundle_validation_tags_tx_ck CHECK (transaction_id = pg_current_xact_id())
);
REVOKE ALL ON TABLE public.links_bundle_validation_tags FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.links_bundle_validation_tags TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.links_bundle_validation_tags TO cartulary_recovery;
REVOKE ALL ON TYPE public.links_bundle_validation_tags FROM PUBLIC;

CREATE TABLE public.links_bundle_validation_catalog (
    tag_name text COLLATE "C" NOT NULL,
    normalized_tag_name text COLLATE "C" NOT NULL,
    transaction_id xid8 DEFAULT pg_current_xact_id() NOT NULL,
    CONSTRAINT links_bundle_validation_catalog_pkey PRIMARY KEY (transaction_id, tag_name, normalized_tag_name),
    CONSTRAINT links_bundle_validation_catalog_tx_ck CHECK (transaction_id = pg_current_xact_id())
);
REVOKE ALL ON TABLE public.links_bundle_validation_catalog FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.links_bundle_validation_catalog TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.links_bundle_validation_catalog TO cartulary_recovery;
REVOKE ALL ON TYPE public.links_bundle_validation_catalog FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.links_reject_retained_bundle_validation() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog, public AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM public.links_bundle_validation_links WHERE transaction_id = NEW.transaction_id)
       OR EXISTS (SELECT 1 FROM public.links_bundle_validation_tags WHERE transaction_id = NEW.transaction_id)
       OR EXISTS (SELECT 1 FROM public.links_bundle_validation_catalog WHERE transaction_id = NEW.transaction_id) THEN
        RAISE EXCEPTION 'incident import validation work must be released before commit';
    END IF;
    RETURN NULL;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.links_reject_retained_bundle_validation() FROM PUBLIC;

CREATE VIEW public.active_record_links_v1 AS
 SELECT rl.record_link_id,
    rl.incident_id,
    rl.src_record_id,
    src.record_type AS src_record_type,
    rl.dst_record_id,
    dst.record_type AS dst_record_type,
    rl.link_type,
    rl.provenance,
    rl.confidence,
    rl.owner_user_id,
    rl.decided_at,
    rl.created_at,
    rl.deleted_at,
    rl.deleted_by_user_id,
    rl.created_by_user_id,
    rl.field_key
   FROM public.record_links rl
     JOIN public.records src ON src.incident_id = rl.incident_id AND src.record_id = rl.src_record_id AND src.deleted_at IS NULL
     JOIN public.records dst ON dst.incident_id = rl.incident_id AND dst.record_id = rl.dst_record_id AND dst.deleted_at IS NULL
  WHERE rl.deleted_at IS NULL;
REVOKE ALL ON TABLE public.active_record_links_v1 FROM PUBLIC;
GRANT SELECT ON TABLE public.active_record_links_v1 TO cartulary_runtime, cartulary_recovery;
REVOKE ALL ON TYPE public.active_record_links_v1 FROM PUBLIC;

CREATE VIEW public.active_record_tags_v1 AS
 SELECT rt.record_tag_id,
    rt.incident_id,
    rt.record_id,
    r.record_type,
    rt.tag_name,
    rt.normalized_tag_name,
    rt.created_by_user_id,
    rt.created_at,
    rt.updated_at,
    rt.deleted_at,
    rt.deleted_by_user_id
   FROM public.record_tags rt
     JOIN public.records r ON r.incident_id = rt.incident_id AND r.record_id = rt.record_id AND r.deleted_at IS NULL
  WHERE rt.deleted_at IS NULL;
REVOKE ALL ON TABLE public.active_record_tags_v1 FROM PUBLIC;
GRANT SELECT ON TABLE public.active_record_tags_v1 TO cartulary_runtime, cartulary_recovery;
REVOKE ALL ON TYPE public.active_record_tags_v1 FROM PUBLIC;

-- The tag labels of Timeline events, with deleted tags and the tags of deleted
-- records. The check of a restored database reads it.
CREATE VIEW public.links_timeline_tag_labels_v1 WITH (security_invoker = true) AS
SELECT t.record_tag_id, t.tag_name, t.normalized_tag_name, t.deleted_at
FROM public.record_tags t
JOIN public.records r USING (incident_id, record_id)
WHERE r.record_type = 'timeline_event';
REVOKE ALL ON TABLE public.links_timeline_tag_labels_v1 FROM PUBLIC;
GRANT SELECT ON TABLE public.links_timeline_tag_labels_v1 TO cartulary_runtime, cartulary_recovery;
REVOKE ALL ON TYPE public.links_timeline_tag_labels_v1 FROM PUBLIC;

CREATE CONSTRAINT TRIGGER links_bundle_validation_links_empty_commit
AFTER INSERT OR UPDATE ON public.links_bundle_validation_links
DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.links_reject_retained_bundle_validation();

CREATE CONSTRAINT TRIGGER links_bundle_validation_tags_empty_commit
AFTER INSERT OR UPDATE ON public.links_bundle_validation_tags
DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.links_reject_retained_bundle_validation();

CREATE CONSTRAINT TRIGGER links_bundle_validation_catalog_empty_commit
AFTER INSERT OR UPDATE ON public.links_bundle_validation_catalog
DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.links_reject_retained_bundle_validation();

-- ---- Tasks and decisions ----

CREATE TABLE public.decisions (
    record_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    summary text,
    status text DEFAULT 'proposed'::text NOT NULL,
    owner_user_id uuid,
    decision_type text,
    decided_at timestamp with time zone,
    rationale text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT decisions_pkey PRIMARY KEY (record_id),
    CONSTRAINT decisions_incident_identity_key UNIQUE (incident_id, record_id),
    CONSTRAINT decisions_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT decisions_owner_user_id_fkey FOREIGN KEY (owner_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT decisions_record_envelope_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION
);
REVOKE ALL ON TABLE public.decisions FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.decisions TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.decisions TO cartulary_recovery;
REVOKE ALL ON TYPE public.decisions FROM PUBLIC;
CREATE INDEX decisions_incident_decided_idx ON public.decisions USING btree (incident_id, decided_at DESC, record_id);
CREATE INDEX decisions_owner_user_id_fk_idx ON public.decisions USING btree (owner_user_id);

CREATE TABLE public.task_requests (
    record_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    title text,
    status text DEFAULT 'open'::text NOT NULL,
    owner_user_id uuid,
    priority text,
    task_kind text,
    workstream text,
    due_at timestamp with time zone,
    requester_party_text text,
    requester_party_id uuid,
    blocked_reason text,
    completed_at timestamp with time zone,
    external_ticket_ref text,
    closure_summary text,
    decision_record_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT task_requests_pkey PRIMARY KEY (record_id),
    CONSTRAINT task_requests_incident_identity_key UNIQUE (incident_id, record_id),
    CONSTRAINT task_requests_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT task_requests_owner_user_id_fkey FOREIGN KEY (owner_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT task_requests_record_envelope_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION
);
REVOKE ALL ON TABLE public.task_requests FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.task_requests TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.task_requests TO cartulary_recovery;
REVOKE ALL ON TYPE public.task_requests FROM PUBLIC;
CREATE INDEX task_requests_incident_updated_idx ON public.task_requests USING btree (incident_id, updated_at DESC, record_id);
CREATE INDEX task_requests_owner_user_id_fk_idx ON public.task_requests USING btree (owner_user_id);
CREATE INDEX task_requests_requester_party_ref_lookup_idx ON public.task_requests USING btree (incident_id, requester_party_id) WHERE (requester_party_id IS NOT NULL);

-- ==========================================================================
-- 6. Artifacts, evidence and saved views
-- ==========================================================================

-- ---- Artifacts ----

CREATE TABLE public.artifacts (
    record_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    artifact_type text NOT NULL,
    title text,
    body text,
    timestamp_utc timestamp with time zone,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    comm_id text,
    comm_type text,
    audience text,
    channel_or_meeting text,
    summary text,
    next_report_at timestamp with time zone,
    privilege_tag text,
    handoff_id text,
    outgoing_owner_user_id uuid,
    incoming_owner_user_id uuid,
    current_state_summary text,
    next_checks text,
    acknowledged_at timestamp with time zone,
    status_review_id text,
    review_owner_user_id uuid,
    active_risks_summary text,
    lesson_id text,
    owner_user_id uuid,
    closure_state text,
    created_by_user_id uuid,
    CONSTRAINT artifacts_pkey PRIMARY KEY (record_id),
    CONSTRAINT artifacts_incident_identity_key UNIQUE (incident_id, record_id),
    CONSTRAINT artifacts_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT artifacts_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT artifacts_incoming_owner_user_id_fkey FOREIGN KEY (incoming_owner_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT artifacts_outgoing_owner_user_id_fkey FOREIGN KEY (outgoing_owner_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT artifacts_owner_user_id_fkey FOREIGN KEY (owner_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT artifacts_record_envelope_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT artifacts_review_owner_user_id_fkey FOREIGN KEY (review_owner_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT artifacts_artifact_type_check CHECK (artifact_type = ANY (ARRAY['note'::text, 'comm_log'::text, 'handoff'::text, 'status_review'::text, 'lesson'::text, 'finding'::text, 'investigative_query'::text, 'forensic_keyword'::text]))
);
REVOKE ALL ON TABLE public.artifacts FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.artifacts TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.artifacts TO cartulary_recovery;
REVOKE ALL ON TYPE public.artifacts FROM PUBLIC;
CREATE INDEX artifacts_created_by_user_id_fk_idx ON public.artifacts USING btree (created_by_user_id);
CREATE INDEX artifacts_incident_type_updated_idx ON public.artifacts USING btree (incident_id, artifact_type, updated_at DESC, record_id);
CREATE INDEX artifacts_incoming_owner_user_id_fk_idx ON public.artifacts USING btree (incoming_owner_user_id);
CREATE INDEX artifacts_outgoing_owner_user_id_fk_idx ON public.artifacts USING btree (outgoing_owner_user_id);
CREATE INDEX artifacts_owner_user_id_fk_idx ON public.artifacts USING btree (owner_user_id);
CREATE INDEX artifacts_review_owner_user_id_fk_idx ON public.artifacts USING btree (review_owner_user_id);

CREATE TABLE public.artifact_findings (
    record_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    kind text NOT NULL,
    statement text NOT NULL,
    state text NOT NULL,
    confidence_score integer,
    owner_user_id uuid NOT NULL,
    closed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT artifact_findings_pkey PRIMARY KEY (record_id),
    CONSTRAINT artifact_findings_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT artifact_findings_owner_user_id_fkey FOREIGN KEY (owner_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT artifact_findings_record_envelope_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT artifact_findings_record_id_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.artifacts(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT artifact_findings_confidence_score_check CHECK (confidence_score IS NULL OR confidence_score >= 0 AND confidence_score <= 100),
    CONSTRAINT artifact_findings_kind_check CHECK (kind = ANY (ARRAY['finding'::text, 'hypothesis'::text])),
    CONSTRAINT artifact_findings_state_check CHECK (state = ANY (ARRAY['open'::text, 'closed'::text]))
);
REVOKE ALL ON TABLE public.artifact_findings FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.artifact_findings TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.artifact_findings TO cartulary_recovery;
REVOKE ALL ON TYPE public.artifact_findings FROM PUBLIC;
CREATE INDEX artifact_findings_incident_closed_idx ON public.artifact_findings USING btree (incident_id, closed_at DESC, record_id);
CREATE INDEX artifact_findings_incident_confidence_idx ON public.artifact_findings USING btree (incident_id, confidence_score, record_id);
CREATE INDEX artifact_findings_incident_id_record_id_fk_idx ON public.artifact_findings USING btree (incident_id, record_id);
CREATE INDEX artifact_findings_incident_state_idx ON public.artifact_findings USING btree (incident_id, state, kind, owner_user_id, updated_at DESC, record_id);
CREATE INDEX artifact_findings_owner_user_id_fk_idx ON public.artifact_findings USING btree (owner_user_id);

CREATE TABLE public.artifact_forensic_keywords (
    record_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    keyword_id text NOT NULL,
    pattern text NOT NULL,
    reason text NOT NULL,
    match_mode text NOT NULL,
    case_sensitive boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT artifact_forensic_keywords_pkey PRIMARY KEY (record_id),
    CONSTRAINT artifact_forensic_keywords_keyword_id_unique UNIQUE (incident_id, keyword_id),
    CONSTRAINT artifact_forensic_keywords_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT artifact_forensic_keywords_record_envelope_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT artifact_forensic_keywords_record_id_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.artifacts(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT artifact_forensic_keywords_match_mode_check CHECK (match_mode = ANY (ARRAY['literal'::text, 'regex'::text]))
);
REVOKE ALL ON TABLE public.artifact_forensic_keywords FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.artifact_forensic_keywords TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.artifact_forensic_keywords TO cartulary_recovery;
REVOKE ALL ON TYPE public.artifact_forensic_keywords FROM PUBLIC;
CREATE INDEX artifact_forensic_keywords_incident_created_idx ON public.artifact_forensic_keywords USING btree (incident_id, created_at DESC, record_id);
CREATE INDEX artifact_forensic_keywords_incident_id_record_id_fk_idx ON public.artifact_forensic_keywords USING btree (incident_id, record_id);
CREATE INDEX artifact_forensic_keywords_incident_mode_idx ON public.artifact_forensic_keywords USING btree (incident_id, match_mode, case_sensitive, created_at DESC, record_id);

CREATE TABLE public.artifact_investigative_queries (
    record_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    query_id text NOT NULL,
    platform text NOT NULL,
    purpose text NOT NULL,
    query_text text NOT NULL,
    created_by_user_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT artifact_investigative_queries_pkey PRIMARY KEY (record_id),
    CONSTRAINT artifact_investigative_queries_query_id_unique UNIQUE (incident_id, query_id),
    CONSTRAINT artifact_investigative_queries_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT artifact_investigative_queries_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT artifact_investigative_queries_record_envelope_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT artifact_investigative_queries_record_id_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.artifacts(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION
);
REVOKE ALL ON TABLE public.artifact_investigative_queries FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.artifact_investigative_queries TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.artifact_investigative_queries TO cartulary_recovery;
REVOKE ALL ON TYPE public.artifact_investigative_queries FROM PUBLIC;
CREATE INDEX artifact_investigative_queries_created_by_user_id_fk_idx ON public.artifact_investigative_queries USING btree (created_by_user_id);
CREATE INDEX artifact_investigative_queries_incident_created_idx ON public.artifact_investigative_queries USING btree (incident_id, created_at DESC, record_id);
CREATE INDEX artifact_investigative_queries_incident_id_record_id_fk_idx ON public.artifact_investigative_queries USING btree (incident_id, record_id);
CREATE INDEX artifact_investigative_queries_incident_platform_idx ON public.artifact_investigative_queries USING btree (incident_id, platform, created_by_user_id, created_at DESC, record_id);

CREATE TABLE public.handoff_risk_refs (
    risk_ref_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    handoff_record_id uuid NOT NULL,
    risk_ref_text text NOT NULL,
    created_by_user_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    deleted_by_user_id uuid,
    CONSTRAINT handoff_risk_refs_pkey PRIMARY KEY (risk_ref_id),
    CONSTRAINT handoff_risk_refs_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT handoff_risk_refs_deleted_by_user_id_fkey FOREIGN KEY (deleted_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT handoff_risk_refs_handoff_fkey FOREIGN KEY (incident_id, handoff_record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT handoff_risk_refs_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT handoff_risk_refs_delete_state_ck CHECK (deleted_at IS NULL AND deleted_by_user_id IS NULL OR deleted_at IS NOT NULL AND deleted_by_user_id IS NOT NULL)
);
REVOKE ALL ON TABLE public.handoff_risk_refs FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.handoff_risk_refs TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.handoff_risk_refs TO cartulary_recovery;
REVOKE ALL ON TYPE public.handoff_risk_refs FROM PUBLIC;
CREATE UNIQUE INDEX handoff_risk_refs_active_text_idx ON public.handoff_risk_refs USING btree (handoff_record_id, risk_ref_text) WHERE (deleted_at IS NULL);
CREATE INDEX handoff_risk_refs_created_by_user_id_fk_idx ON public.handoff_risk_refs USING btree (created_by_user_id);
CREATE INDEX handoff_risk_refs_deleted_by_user_id_fk_idx ON public.handoff_risk_refs USING btree (deleted_by_user_id);
CREATE INDEX handoff_risk_refs_incident_id_handoff_record_id_fk_idx ON public.handoff_risk_refs USING btree (incident_id, handoff_record_id);

-- +goose StatementBegin
CREATE FUNCTION public.cartulary_confidence_band(confidence_score integer)
 RETURNS text
 LANGUAGE sql
 IMMUTABLE
 SET search_path = pg_catalog, public
AS $$
    SELECT CASE
        WHEN confidence_score IS NULL THEN 'unset'
        WHEN confidence_score BETWEEN 0 AND 39 THEN 'low'
        WHEN confidence_score BETWEEN 40 AND 69 THEN 'medium'
        WHEN confidence_score BETWEEN 70 AND 100 THEN 'high'
        ELSE NULL
    END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.cartulary_confidence_band(confidence_score integer) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.cartulary_confidence_band(confidence_score integer) TO cartulary_runtime, cartulary_recovery;

-- ---- Evidence ----

CREATE TABLE public.object_blobs (
    object_blob_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    created_by_user_id uuid NOT NULL,
    storage_key text NOT NULL,
    upload_state text DEFAULT 'pending'::text NOT NULL,
    byte_size bigint NOT NULL,
    filename_hint text,
    content_type_hint text,
    expected_sha256_hex text,
    observed_size bigint,
    observed_content_type text,
    observed_sha256_hex text,
    target_expires_at timestamp with time zone NOT NULL,
    pending_expires_at timestamp with time zone NOT NULL,
    finalized_at timestamp with time zone,
    terminal_reason text,
    failed_at timestamp with time zone,
    cleanup_due_at timestamp with time zone,
    cleaned_up_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT object_blobs_pkey PRIMARY KEY (object_blob_id),
    CONSTRAINT object_blobs_storage_key_key UNIQUE (storage_key),
    CONSTRAINT object_blobs_incident_identity_key UNIQUE (incident_id, object_blob_id),
    CONSTRAINT object_blobs_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT object_blobs_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT object_blobs_byte_size_check CHECK (byte_size >= 0),
    CONSTRAINT object_blobs_failure_cleanup_ck CHECK (
        upload_state <> 'failed'
        OR (cleanup_due_at IS NOT NULL AND cleanup_due_at = failed_at + interval '45 minutes')
    ),
    CONSTRAINT object_blobs_expected_sha256_hex_check CHECK (expected_sha256_hex IS NULL OR expected_sha256_hex ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT object_blobs_observed_sha256_hex_check CHECK (observed_sha256_hex IS NULL OR observed_sha256_hex ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT object_blobs_terminal_reason_check CHECK (terminal_reason IS NULL OR (terminal_reason = ANY (ARRAY['pending_timeout'::text, 'declared_size_mismatch'::text, 'expected_sha256_mismatch'::text]))),
    CONSTRAINT object_blobs_terminal_state_ck CHECK (upload_state = 'failed'::text AND terminal_reason IS NOT NULL AND failed_at IS NOT NULL OR upload_state <> 'failed'::text AND terminal_reason IS NULL),
    CONSTRAINT object_blobs_upload_state_check CHECK (upload_state = ANY (ARRAY['pending'::text, 'available'::text, 'failed'::text, 'quarantined'::text]))
);
REVOKE ALL ON TABLE public.object_blobs FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.object_blobs TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.object_blobs TO cartulary_recovery;
REVOKE ALL ON TYPE public.object_blobs FROM PUBLIC;
CREATE INDEX object_blobs_created_by_user_id_fk_idx ON public.object_blobs USING btree (created_by_user_id);
CREATE INDEX object_blobs_incident_state_idx ON public.object_blobs USING btree (incident_id, upload_state, created_at DESC);

CREATE TABLE public.evidence (
    record_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    title text,
    lifecycle_state text DEFAULT 'requested'::text NOT NULL,
    requested_at timestamp with time zone,
    received_at timestamp with time zone,
    storage_ref text,
    blob_hash text,
    collector_party_text text,
    collector_party_id uuid,
    source_party_text text,
    source_party_id uuid,
    upload_state text DEFAULT 'pending'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    object_blob_id uuid,
    owner_user_id uuid,
    CONSTRAINT evidence_pkey PRIMARY KEY (record_id),
    CONSTRAINT evidence_incident_identity_key UNIQUE (incident_id, record_id),
    CONSTRAINT evidence_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT evidence_object_blob_fkey FOREIGN KEY (incident_id, object_blob_id) REFERENCES public.object_blobs(incident_id, object_blob_id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT evidence_owner_user_id_fkey FOREIGN KEY (owner_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT evidence_record_envelope_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.records(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION
);
REVOKE ALL ON TABLE public.evidence FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.evidence TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.evidence TO cartulary_recovery;
REVOKE ALL ON TYPE public.evidence FROM PUBLIC;
CREATE INDEX evidence_collector_party_ref_lookup_idx ON public.evidence USING btree (incident_id, collector_party_id) WHERE (collector_party_id IS NOT NULL);
CREATE INDEX evidence_incident_sort_idx ON public.evidence USING btree (incident_id, requested_at DESC, record_id);
CREATE INDEX evidence_object_blob_id_fk_idx ON public.evidence USING btree (object_blob_id);
CREATE INDEX evidence_object_blob_id_scope_idx ON public.evidence (incident_id, object_blob_id);
CREATE UNIQUE INDEX evidence_object_blob_unique_idx ON public.evidence USING btree (object_blob_id) WHERE (object_blob_id IS NOT NULL);
CREATE INDEX evidence_owner_user_id_fk_idx ON public.evidence USING btree (owner_user_id);
CREATE INDEX evidence_source_party_ref_lookup_idx ON public.evidence USING btree (incident_id, source_party_id) WHERE (source_party_id IS NOT NULL);

CREATE TABLE public.evidence_access_handles (
    handle_token text NOT NULL,
    incident_id uuid NOT NULL,
    record_id uuid NOT NULL,
    object_blob_id uuid NOT NULL,
    issued_by_user_id uuid NOT NULL,
    issuing_session_id uuid NOT NULL,
    handle_kind text NOT NULL,
    media_class text NOT NULL,
    preview_kind text,
    disposition text NOT NULL,
    filename text NOT NULL,
    content_type text NOT NULL,
    size_bytes bigint NOT NULL,
    sha256 text,
    evidence_lifecycle_state text NOT NULL,
    upload_state text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    consumed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    record_row_version bigint NOT NULL,
    CONSTRAINT evidence_access_handles_pkey PRIMARY KEY (handle_token),
    CONSTRAINT evidence_access_handles_evidence_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.evidence(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT evidence_access_handles_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT evidence_access_handles_issued_by_user_id_fkey FOREIGN KEY (issued_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT evidence_access_handles_object_blob_id_fkey FOREIGN KEY (incident_id, object_blob_id) REFERENCES public.object_blobs(incident_id, object_blob_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT evidence_access_handles_disposition_check CHECK (disposition = ANY (ARRAY['inline'::text, 'attachment'::text])),
    CONSTRAINT evidence_access_handles_handle_kind_check CHECK (handle_kind = ANY (ARRAY['preview'::text, 'download'::text])),
    CONSTRAINT evidence_access_handles_preview_kind_ck CHECK (handle_kind = 'preview'::text AND preview_kind IS NOT NULL OR handle_kind = 'download'::text AND preview_kind IS NULL),
    CONSTRAINT evidence_access_handles_size_bytes_check CHECK (size_bytes >= 0)
);
REVOKE ALL ON TABLE public.evidence_access_handles FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.evidence_access_handles TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.evidence_access_handles TO cartulary_recovery;
REVOKE ALL ON TYPE public.evidence_access_handles FROM PUBLIC;
CREATE INDEX evidence_access_handles_issued_by_user_id_fk_idx ON public.evidence_access_handles USING btree (issued_by_user_id);
CREATE INDEX evidence_access_handles_lookup_idx ON public.evidence_access_handles USING btree (incident_id, record_id, created_at DESC);
CREATE INDEX evidence_access_handles_object_blob_id_fk_idx ON public.evidence_access_handles USING btree (object_blob_id);
CREATE INDEX evidence_access_handles_object_blob_id_scope_idx ON public.evidence_access_handles (incident_id, object_blob_id);

CREATE TABLE public.evidence_blob_cleanup_claims (
    object_blob_id uuid NOT NULL,
    claim_token uuid NOT NULL,
    claim_state text NOT NULL,
    attempt_count integer NOT NULL,
    claimed_at timestamp with time zone NOT NULL,
    claim_expires_at timestamp with time zone,
    next_attempt_at timestamp with time zone,
    last_attempt_at timestamp with time zone,
    completed_at timestamp with time zone,
    last_failure_class text,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    CONSTRAINT evidence_blob_cleanup_claims_pkey PRIMARY KEY (object_blob_id),
    CONSTRAINT evidence_blob_cleanup_claims_claim_token_key UNIQUE (claim_token),
    CONSTRAINT evidence_blob_cleanup_claims_blob_fkey FOREIGN KEY (object_blob_id) REFERENCES public.object_blobs(object_blob_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT evidence_blob_cleanup_claims_attempt_count_ck CHECK (attempt_count >= 1),
    CONSTRAINT evidence_blob_cleanup_claims_failure_class_ck CHECK (last_failure_class IS NULL OR (last_failure_class = ANY (ARRAY['delete_failed'::text, 'delete_timeout'::text, 'state_changed'::text]))),
    CONSTRAINT evidence_blob_cleanup_claims_state_ck CHECK (claim_state = ANY (ARRAY['claimed'::text, 'retry_wait'::text, 'completed'::text])),
    CONSTRAINT evidence_blob_cleanup_claims_time_ck CHECK (updated_at >= created_at AND (last_attempt_at IS NULL OR last_attempt_at >= claimed_at) AND (completed_at IS NULL OR completed_at >= claimed_at)),
    CONSTRAINT evidence_blob_cleanup_claims_transition_ck CHECK (claim_state = 'claimed'::text AND claim_expires_at IS NOT NULL AND next_attempt_at IS NULL AND completed_at IS NULL OR claim_state = 'retry_wait'::text AND claim_expires_at IS NULL AND next_attempt_at IS NOT NULL AND completed_at IS NULL AND last_failure_class IS NOT NULL OR claim_state = 'completed'::text AND claim_expires_at IS NULL AND next_attempt_at IS NULL AND completed_at IS NOT NULL)
);
REVOKE ALL ON TABLE public.evidence_blob_cleanup_claims FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.evidence_blob_cleanup_claims TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.evidence_blob_cleanup_claims TO cartulary_recovery;
REVOKE ALL ON TYPE public.evidence_blob_cleanup_claims FROM PUBLIC;
CREATE INDEX evidence_blob_cleanup_claims_completed_idx ON public.evidence_blob_cleanup_claims USING btree (completed_at, object_blob_id) WHERE (claim_state = 'completed'::text);
CREATE INDEX evidence_blob_cleanup_claims_due_idx ON public.evidence_blob_cleanup_claims USING btree (next_attempt_at, object_blob_id) WHERE (claim_state = 'retry_wait'::text);
CREATE INDEX evidence_blob_cleanup_claims_lease_expiry_idx ON public.evidence_blob_cleanup_claims USING btree (claim_expires_at, object_blob_id) WHERE (claim_state = 'claimed'::text);

CREATE TABLE public.evidence_custody_events (
    custody_event_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    evidence_record_id uuid NOT NULL,
    custody_event_type text NOT NULL,
    actor_user_id uuid,
    occurred_at timestamp with time zone DEFAULT now() NOT NULL,
    location_text text,
    note text,
    metadata jsonb DEFAULT '{}'::jsonb NOT NULL,
    CONSTRAINT evidence_custody_events_pkey PRIMARY KEY (custody_event_id),
    CONSTRAINT evidence_custody_events_actor_user_id_fkey FOREIGN KEY (actor_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT evidence_custody_events_evidence_record_id_fkey FOREIGN KEY (incident_id, evidence_record_id) REFERENCES public.evidence(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT evidence_custody_events_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT evidence_custody_events_custody_event_type_check CHECK (custody_event_type = ANY (ARRAY['requested'::text, 'received'::text, 'made_available'::text, 'transferred'::text, 'quarantined'::text, 'released'::text]))
);
REVOKE ALL ON TABLE public.evidence_custody_events FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.evidence_custody_events TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.evidence_custody_events TO cartulary_recovery;
REVOKE ALL ON TYPE public.evidence_custody_events FROM PUBLIC;
CREATE INDEX evidence_custody_events_actor_user_id_fk_idx ON public.evidence_custody_events USING btree (actor_user_id);
CREATE INDEX evidence_custody_events_evidence_record_id_scope_idx ON public.evidence_custody_events (incident_id, evidence_record_id);
CREATE INDEX evidence_custody_events_record_time_idx ON public.evidence_custody_events USING btree (evidence_record_id, occurred_at DESC, custody_event_id DESC);

CREATE TABLE public.evidence_object_upload_leases (
    object_blob_id uuid NOT NULL,
    lease_id uuid NOT NULL,
    capability_hash bytea NOT NULL,
    incident_id uuid NOT NULL,
    issuing_user_id uuid NOT NULL,
    issuing_session_id uuid NOT NULL,
    issued_at timestamp with time zone NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    required_method text NOT NULL,
    required_headers jsonb NOT NULL,
    accepted_contract_sha256 bytea NOT NULL,
    lease_state text DEFAULT 'issued'::text NOT NULL,
    claimed_at timestamp with time zone,
    completed_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    CONSTRAINT evidence_object_upload_leases_pkey PRIMARY KEY (object_blob_id),
    CONSTRAINT evidence_object_upload_leases_capability_hash_key UNIQUE (capability_hash),
    CONSTRAINT evidence_object_upload_leases_lease_id_key UNIQUE (lease_id),
    CONSTRAINT evidence_object_upload_leases_blob_fkey FOREIGN KEY (incident_id, object_blob_id) REFERENCES public.object_blobs(incident_id, object_blob_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT evidence_object_upload_leases_incident_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT evidence_object_upload_leases_session_fkey FOREIGN KEY (issuing_session_id) REFERENCES public.user_sessions(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT evidence_object_upload_leases_user_fkey FOREIGN KEY (issuing_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT evidence_object_upload_leases_capability_digest_ck CHECK (octet_length(capability_hash) = 32),
    CONSTRAINT evidence_object_upload_leases_contract_digest_ck CHECK (octet_length(accepted_contract_sha256) = 32),
    CONSTRAINT evidence_object_upload_leases_headers_ck CHECK (jsonb_typeof(required_headers) = 'object'::text),
    CONSTRAINT evidence_object_upload_leases_method_ck CHECK (required_method = 'PUT'::text),
    CONSTRAINT evidence_object_upload_leases_state_ck CHECK (lease_state = ANY (ARRAY['issued'::text, 'claimed'::text, 'completed'::text])),
    CONSTRAINT evidence_object_upload_leases_time_ck CHECK (expires_at > issued_at AND updated_at >= created_at),
    CONSTRAINT evidence_object_upload_leases_transition_ck CHECK (lease_state = 'issued'::text AND claimed_at IS NULL AND completed_at IS NULL OR lease_state = 'claimed'::text AND claimed_at IS NOT NULL AND completed_at IS NULL OR lease_state = 'completed'::text AND claimed_at IS NOT NULL AND completed_at IS NOT NULL)
);
REVOKE ALL ON TABLE public.evidence_object_upload_leases FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.evidence_object_upload_leases TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.evidence_object_upload_leases TO cartulary_recovery;
REVOKE ALL ON TYPE public.evidence_object_upload_leases FROM PUBLIC;
CREATE INDEX evidence_object_upload_leases_expiry_idx ON public.evidence_object_upload_leases USING btree (expires_at, lease_id) WHERE (lease_state = 'issued'::text);
CREATE INDEX evidence_object_upload_leases_issuing_session_id_fk_idx ON public.evidence_object_upload_leases USING btree (issuing_session_id);
CREATE INDEX evidence_object_upload_leases_issuing_user_id_fk_idx ON public.evidence_object_upload_leases USING btree (issuing_user_id);
CREATE INDEX evidence_object_upload_leases_object_blob_id_scope_idx ON public.evidence_object_upload_leases (incident_id, object_blob_id);

CREATE TABLE public.evidence_blob_verifications (
    object_blob_id uuid NOT NULL,
    upload_lease_id uuid NOT NULL,
    job_id uuid NOT NULL,
    verified_at timestamp with time zone NOT NULL,
    observed_size bigint NOT NULL,
    observed_content_type text NOT NULL,
    observed_sha256_hex text NOT NULL,
    CONSTRAINT evidence_blob_verifications_pkey PRIMARY KEY (object_blob_id),
    CONSTRAINT evidence_blob_verifications_blob_fkey FOREIGN KEY (object_blob_id) REFERENCES public.object_blobs(object_blob_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT evidence_blob_verifications_lease_fkey FOREIGN KEY (upload_lease_id) REFERENCES public.evidence_object_upload_leases(lease_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT evidence_blob_verifications_content_type_ck CHECK (length(observed_content_type) >= 1 AND length(observed_content_type) <= 1024),
    CONSTRAINT evidence_blob_verifications_sha256_ck CHECK (observed_sha256_hex ~ '^[a-f0-9]{64}$'::text),
    CONSTRAINT evidence_blob_verifications_size_ck CHECK (observed_size >= 0)
);
REVOKE ALL ON TABLE public.evidence_blob_verifications FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.evidence_blob_verifications TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.evidence_blob_verifications TO cartulary_recovery;
REVOKE ALL ON TYPE public.evidence_blob_verifications FROM PUBLIC;
CREATE INDEX evidence_blob_verifications_lease_fk_idx ON public.evidence_blob_verifications USING btree (upload_lease_id);

-- +goose StatementBegin
CREATE FUNCTION public.evidence_reject_cleanup_claimed_association()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$
BEGIN
    IF NEW.object_blob_id IS NOT NULL AND EXISTS (
        SELECT 1
          FROM public.evidence_blob_cleanup_claims c
         WHERE c.object_blob_id = NEW.object_blob_id
    ) THEN
        RAISE EXCEPTION USING
            ERRCODE = '55000',
            MESSAGE = 'object blob has an active durable cleanup claim';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.evidence_reject_cleanup_claimed_association() FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.evidence_reject_cleanup_claimed_blob_update()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$
BEGIN
    IF EXISTS (
        SELECT 1
          FROM public.evidence_blob_cleanup_claims c
         WHERE c.object_blob_id = OLD.object_blob_id
    ) AND (
        NEW.incident_id IS DISTINCT FROM OLD.incident_id
        OR NEW.created_by_user_id IS DISTINCT FROM OLD.created_by_user_id
        OR NEW.storage_key IS DISTINCT FROM OLD.storage_key
        OR NEW.upload_state IS DISTINCT FROM OLD.upload_state
        OR NEW.byte_size IS DISTINCT FROM OLD.byte_size
        OR NEW.filename_hint IS DISTINCT FROM OLD.filename_hint
        OR NEW.content_type_hint IS DISTINCT FROM OLD.content_type_hint
        OR NEW.expected_sha256_hex IS DISTINCT FROM OLD.expected_sha256_hex
        OR NEW.observed_size IS DISTINCT FROM OLD.observed_size
        OR NEW.observed_content_type IS DISTINCT FROM OLD.observed_content_type
        OR NEW.observed_sha256_hex IS DISTINCT FROM OLD.observed_sha256_hex
        OR NEW.target_expires_at IS DISTINCT FROM OLD.target_expires_at
        OR NEW.pending_expires_at IS DISTINCT FROM OLD.pending_expires_at
        OR NEW.finalized_at IS DISTINCT FROM OLD.finalized_at
        OR NEW.terminal_reason IS DISTINCT FROM OLD.terminal_reason
        OR NEW.failed_at IS DISTINCT FROM OLD.failed_at
        OR NEW.cleanup_due_at IS DISTINCT FROM OLD.cleanup_due_at
    ) THEN
        RAISE EXCEPTION USING
            ERRCODE = '55000',
            MESSAGE = 'object blob has an active durable cleanup claim';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.evidence_reject_cleanup_claimed_blob_update() FROM PUBLIC;

CREATE TRIGGER evidence_reject_cleanup_claimed_association BEFORE INSERT OR UPDATE OF object_blob_id ON public.evidence FOR EACH ROW EXECUTE FUNCTION public.evidence_reject_cleanup_claimed_association();

CREATE TRIGGER evidence_reject_cleanup_claimed_blob_update BEFORE UPDATE ON public.object_blobs FOR EACH ROW EXECUTE FUNCTION public.evidence_reject_cleanup_claimed_blob_update();

-- ---- Saved views ----

CREATE TABLE public.saved_views (
    saved_view_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    view_schema_id text NOT NULL,
    scope text NOT NULL,
    display_name text NOT NULL,
    query_json jsonb NOT NULL,
    layout_json jsonb NOT NULL,
    owner_user_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    saved_view_version bigint DEFAULT 1 NOT NULL,
    CONSTRAINT saved_views_pkey PRIMARY KEY (saved_view_id),
    CONSTRAINT saved_views_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT saved_views_owner_user_id_fkey FOREIGN KEY (owner_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT saved_views_owner_scope_ck CHECK ((scope = ANY (ARRAY['private'::text, 'shared'::text])) AND owner_user_id IS NOT NULL OR scope = 'system'::text AND owner_user_id IS NULL),
    CONSTRAINT saved_views_scope_check CHECK (scope = ANY (ARRAY['private'::text, 'shared'::text, 'system'::text])),
    CONSTRAINT saved_views_timestamp_order_ck CHECK (updated_at >= created_at),
    CONSTRAINT saved_views_version_positive_ck CHECK (saved_view_version >= 1)
);
REVOKE ALL ON TABLE public.saved_views FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.saved_views TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.saved_views TO cartulary_recovery;
REVOKE ALL ON TYPE public.saved_views FROM PUBLIC;
CREATE INDEX saved_views_incident_order_idx ON public.saved_views USING btree (incident_id, updated_at DESC, saved_view_id);
CREATE INDEX saved_views_incident_schema_order_idx ON public.saved_views USING btree (incident_id, view_schema_id, updated_at DESC, saved_view_id);
CREATE INDEX saved_views_owner_lookup_idx ON public.saved_views USING btree (incident_id, owner_user_id) WHERE (scope = 'private'::text);
CREATE INDEX saved_views_owner_user_id_fk_idx ON public.saved_views USING btree (owner_user_id);

-- ==========================================================================
-- 7. Imports and Network Flow
-- ==========================================================================

-- ---- Imports ----

CREATE TABLE public.import_committed_source_blobs (
    content_sha256 text NOT NULL,
    byte_size bigint NOT NULL,
    CONSTRAINT import_committed_source_blobs_pkey PRIMARY KEY (content_sha256),
    CONSTRAINT import_committed_source_blobs_digest_ck CHECK (content_sha256 ~ '^[0-9a-f]{64}$'),
    CONSTRAINT import_committed_source_blobs_nonnegative_size_ck CHECK (byte_size >= 0)
);
REVOKE ALL ON TABLE public.import_committed_source_blobs FROM PUBLIC;
GRANT SELECT, INSERT, DELETE ON TABLE public.import_committed_source_blobs TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.import_committed_source_blobs TO cartulary_recovery;
REVOKE ALL ON TYPE public.import_committed_source_blobs FROM PUBLIC;

CREATE TABLE public.import_committed_source_chunks (
    content_sha256 text NOT NULL,
    chunk_ordinal bigint NOT NULL,
    source_bytes bytea NOT NULL,
    CONSTRAINT import_committed_source_chunks_pkey PRIMARY KEY (content_sha256, chunk_ordinal),
    CONSTRAINT import_committed_source_chunks_blob_fk FOREIGN KEY (content_sha256) REFERENCES public.import_committed_source_blobs(content_sha256) ON UPDATE NO ACTION ON DELETE CASCADE,
    CONSTRAINT import_committed_source_chunks_ordinal_ck CHECK (chunk_ordinal >= 0),
    CONSTRAINT import_committed_source_chunks_size_ck CHECK (octet_length(source_bytes) BETWEEN 1 AND 65536)
);
ALTER TABLE public.import_committed_source_chunks ALTER COLUMN source_bytes SET STORAGE EXTERNAL;
REVOKE ALL ON TABLE public.import_committed_source_chunks FROM PUBLIC;
GRANT SELECT, INSERT, DELETE ON TABLE public.import_committed_source_chunks TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.import_committed_source_chunks TO cartulary_recovery;
REVOKE ALL ON TYPE public.import_committed_source_chunks FROM PUBLIC;

CREATE TABLE public.import_committed_sources (
    committed_source_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    content_sha256 text NOT NULL,
    source_file_kind text NOT NULL,
    source_media_type text NOT NULL,
    original_filename text NOT NULL,
    parser_profile_id text NOT NULL,
    parser_version text NOT NULL,
    locator_kind text NOT NULL,
    locator text NOT NULL,
    source_rect_a1 text NOT NULL,
    header_row_ref integer NOT NULL,
    data_start_row_ref integer NOT NULL,
    approved_mapping_json jsonb NOT NULL,
    mapping_fingerprint text NOT NULL,
    target_kind text NOT NULL,
    target_view_schema_id text NOT NULL,
    extension_profile_id text NOT NULL,
    origin_import_session_id uuid NOT NULL,
    origin_import_unit_id uuid NOT NULL,
    created_by_user_id uuid NOT NULL,
    committed_at timestamptz NOT NULL,
    CONSTRAINT import_committed_sources_pkey PRIMARY KEY (committed_source_id),
    CONSTRAINT import_committed_sources_scope_key UNIQUE (incident_id, committed_source_id),
    CONSTRAINT import_committed_sources_origin_key UNIQUE (incident_id, origin_import_unit_id),
    CONSTRAINT import_committed_sources_actor_fk FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT import_committed_sources_blob_fk FOREIGN KEY (content_sha256) REFERENCES public.import_committed_source_blobs(content_sha256) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT import_committed_sources_incident_fk FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON UPDATE NO ACTION ON DELETE CASCADE,
    CONSTRAINT import_committed_sources_file_kind_ck CHECK (source_file_kind IN ('csv', 'xlsx')),
    CONSTRAINT import_committed_sources_row_selection_ck CHECK (header_row_ref >= 1 AND data_start_row_ref > header_row_ref),
    CONSTRAINT import_committed_sources_mapping_ck CHECK (jsonb_typeof(approved_mapping_json) = 'object')
);
REVOKE ALL ON TABLE public.import_committed_sources FROM PUBLIC;
GRANT SELECT, INSERT, DELETE ON TABLE public.import_committed_sources TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.import_committed_sources TO cartulary_recovery;
REVOKE ALL ON TYPE public.import_committed_sources FROM PUBLIC;
CREATE INDEX import_committed_sources_actor_idx ON public.import_committed_sources USING btree (created_by_user_id);
CREATE INDEX import_committed_sources_content_idx ON public.import_committed_sources USING btree (content_sha256);

-- Successful owner results outlive their workflow journals. These immutable
-- associations bind a destination record to one source application and row.
CREATE TABLE public.import_committed_source_records (
    incident_id uuid NOT NULL,
    committed_source_id uuid NOT NULL,
    source_row_ref integer NOT NULL,
    record_id uuid NOT NULL,
    CONSTRAINT import_committed_source_records_pkey PRIMARY KEY (committed_source_id, source_row_ref),
    CONSTRAINT import_committed_source_records_record_fk FOREIGN KEY (incident_id, record_id) REFERENCES public.records(incident_id, record_id) ON UPDATE NO ACTION ON DELETE CASCADE,
    CONSTRAINT import_committed_source_records_source_fk FOREIGN KEY (incident_id, committed_source_id) REFERENCES public.import_committed_sources(incident_id, committed_source_id) ON UPDATE NO ACTION ON DELETE CASCADE,
    CONSTRAINT import_committed_source_records_row_ck CHECK (source_row_ref >= 2)
);
REVOKE ALL ON TABLE public.import_committed_source_records FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.import_committed_source_records TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.import_committed_source_records TO cartulary_recovery;
REVOKE ALL ON TYPE public.import_committed_source_records FROM PUBLIC;
CREATE INDEX import_committed_source_records_record_idx ON public.import_committed_source_records USING btree (incident_id, record_id, committed_source_id);
CREATE INDEX import_committed_source_records_source_fk_idx ON public.import_committed_source_records USING btree (incident_id, committed_source_id);

CREATE TABLE public.import_sessions (
    import_session_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    created_by_user_id uuid NOT NULL,
    client_txn_id text NOT NULL,
    assistant_profile text NOT NULL,
    source_file_kind text NOT NULL,
    original_filename text NOT NULL,
    source_content_sha256 text NOT NULL,
    source_media_type text NOT NULL,
    source_byte_size bigint NOT NULL,
    parser_profile_id text NOT NULL,
    parser_version text NOT NULL,
    session_status text NOT NULL,
    discovery_job_id uuid,
    apply_job_id uuid,
    selected_unit_ids uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    blocking_diagnostics_json jsonb DEFAULT '[]'::jsonb NOT NULL,
    nonblocking_warning_codes text[] DEFAULT '{}'::text[] NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT import_sessions_pkey PRIMARY KEY (import_session_id),
    CONSTRAINT import_sessions_incident_identity_key UNIQUE (incident_id, import_session_id),
    CONSTRAINT import_sessions_apply_job_id_fkey FOREIGN KEY (incident_id, apply_job_id) REFERENCES public.jobs(incident_id, job_id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT import_sessions_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT import_sessions_discovery_job_id_fkey FOREIGN KEY (incident_id, discovery_job_id) REFERENCES public.jobs(incident_id, job_id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT import_sessions_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT import_sessions_session_status_check CHECK (session_status = ANY (ARRAY['created'::text, 'discovered'::text, 'mapped'::text, 'ready_to_apply'::text, 'applying'::text, 'applied'::text, 'partially_applied'::text, 'failed'::text, 'canceled'::text])),
    CONSTRAINT import_sessions_source_byte_size_check CHECK (source_byte_size >= 0),
    CONSTRAINT import_sessions_source_file_kind_check CHECK (source_file_kind = ANY (ARRAY['csv'::text, 'xlsx'::text]))
);
REVOKE ALL ON TABLE public.import_sessions FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.import_sessions TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.import_sessions TO cartulary_recovery;
REVOKE ALL ON TYPE public.import_sessions FROM PUBLIC;
CREATE INDEX import_sessions_apply_job_id_fk_idx ON public.import_sessions USING btree (apply_job_id);
CREATE INDEX import_sessions_apply_job_id_scope_idx ON public.import_sessions (incident_id, apply_job_id);
CREATE INDEX import_sessions_created_by_lookup_idx ON public.import_sessions USING btree (created_by_user_id, created_at DESC, import_session_id);
CREATE INDEX import_sessions_discovery_job_id_fk_idx ON public.import_sessions USING btree (discovery_job_id);
CREATE INDEX import_sessions_discovery_job_id_scope_idx ON public.import_sessions (incident_id, discovery_job_id);
CREATE INDEX import_sessions_incident_lookup_idx ON public.import_sessions USING btree (incident_id, created_at DESC, import_session_id);

CREATE TABLE public.import_units (
    import_unit_id uuid DEFAULT gen_random_uuid() NOT NULL,
    import_session_id uuid NOT NULL,
    unit_status text NOT NULL,
    locator_kind text NOT NULL,
    locator text NOT NULL,
    source_rect_a1 text,
    header_row_ref integer,
    data_start_row_ref integer,
    inferred_row_count integer,
    inferred_column_count integer,
    warning_codes text[] DEFAULT '{}'::text[] NOT NULL,
    mapping_fingerprint text,
    approved_mapping_json jsonb,
    columns_json jsonb,
    source_rows_json jsonb,
    preview_rows_json jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    source_stream_ref text,
    approved_target_kind text,
    approved_extension_profile_id text,
    approved_target_view_schema_id text,
    discovery_sequence integer NOT NULL,
    base_import_unit_id uuid,
    operator_region_sequence integer,
    blocking_source_column_ordinals integer[] DEFAULT '{}'::integer[] NOT NULL,
    approved_header_row_ref integer,
    approved_data_start_row_ref integer,
    source_rows_sha256 text,
    CONSTRAINT import_units_pkey PRIMARY KEY (import_unit_id),
    CONSTRAINT import_units_session_discovery_sequence_uq UNIQUE (import_session_id, discovery_sequence),
    CONSTRAINT import_units_base_import_unit_id_fkey FOREIGN KEY (base_import_unit_id) REFERENCES public.import_units(import_unit_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT import_units_import_session_id_fkey FOREIGN KEY (import_session_id) REFERENCES public.import_sessions(import_session_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT import_units_approved_source_selection_ck CHECK (
        (approved_header_row_ref IS NULL AND approved_data_start_row_ref IS NULL)
        OR (approved_header_row_ref IS NOT NULL AND approved_data_start_row_ref IS NOT NULL
            AND approved_header_row_ref >= 1 AND approved_data_start_row_ref > approved_header_row_ref)
    ),
    CONSTRAINT import_units_approved_target_kind_ck CHECK (approved_target_kind IS NULL OR (approved_target_kind = ANY (ARRAY['view_schema'::text, 'network_flow_table'::text]))),
    CONSTRAINT import_units_approved_target_shape_ck CHECK (approved_target_kind IS NULL AND approved_extension_profile_id IS NULL AND approved_target_view_schema_id IS NULL OR approved_target_kind = 'view_schema'::text AND approved_target_view_schema_id IS NOT NULL AND approved_extension_profile_id IS NULL OR approved_target_kind = 'network_flow_table'::text AND approved_target_view_schema_id IS NULL AND approved_extension_profile_id = 'network_flow_activity'::text),
    CONSTRAINT import_units_blocking_source_columns_ck CHECK (array_position(blocking_source_column_ordinals, 0) IS NULL),
    CONSTRAINT import_units_data_start_row_ref_check CHECK (data_start_row_ref > 0),
    CONSTRAINT import_units_discovery_sequence_ck CHECK (discovery_sequence >= 1 AND discovery_sequence <= 2147483647),
    CONSTRAINT import_units_header_row_ref_check CHECK (header_row_ref > 0),
    CONSTRAINT import_units_inferred_column_count_check CHECK (inferred_column_count >= 0),
    CONSTRAINT import_units_inferred_row_count_check CHECK (inferred_row_count >= 0),
    CONSTRAINT import_units_operator_region_shape_ck CHECK (locator_kind = 'operator_region'::text AND base_import_unit_id IS NOT NULL AND operator_region_sequence IS NOT NULL AND operator_region_sequence > 0 OR locator_kind <> 'operator_region'::text AND base_import_unit_id IS NULL AND operator_region_sequence IS NULL),
    CONSTRAINT import_units_projection_shape_ck CHECK (
        (locator_kind='csv_file' AND source_rows_json IS NULL AND (
            num_nonnulls(source_rect_a1,header_row_ref,data_start_row_ref,inferred_row_count,
                inferred_column_count,columns_json,source_rows_sha256,preview_rows_json)=0
            OR num_nonnulls(source_rect_a1,header_row_ref,data_start_row_ref,inferred_row_count,
                inferred_column_count,columns_json,source_rows_sha256,preview_rows_json)=8))
        OR (locator_kind<>'csv_file' AND source_rows_sha256 IS NULL AND
            num_nonnulls(source_rect_a1,header_row_ref,data_start_row_ref,inferred_row_count,
                inferred_column_count,columns_json,source_rows_json,preview_rows_json)=8)
    ),
    CONSTRAINT import_units_source_rows_digest_ck
        CHECK (source_rows_sha256 IS NULL OR source_rows_sha256 ~ '^[0-9a-f]{64}$'),
    CONSTRAINT import_units_source_stream_ref_ck CHECK (source_stream_ref IS NULL OR source_stream_ref ~ '^impsrc_[0-9a-f]{32}$'::text),
    CONSTRAINT import_units_unit_status_check CHECK (unit_status = ANY (ARRAY['discovered'::text, 'selected'::text, 'mapped'::text, 'ready'::text, 'skipped'::text, 'applying'::text, 'applied'::text, 'rejected'::text, 'failed'::text, 'canceled'::text]))
);
REVOKE ALL ON TABLE public.import_units FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.import_units TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.import_units TO cartulary_recovery;
REVOKE ALL ON TYPE public.import_units FROM PUBLIC;
CREATE INDEX import_units_base_import_unit_id_fk_idx ON public.import_units USING btree (base_import_unit_id);
CREATE UNIQUE INDEX import_units_operator_region_identity_uq ON public.import_units USING btree (base_import_unit_id, source_rect_a1) WHERE (locator_kind = 'operator_region'::text);
CREATE UNIQUE INDEX import_units_operator_region_sequence_uq ON public.import_units USING btree (import_session_id, operator_region_sequence) WHERE (locator_kind = 'operator_region'::text);
CREATE INDEX import_units_session_lookup_idx ON public.import_units USING btree (import_session_id, created_at, import_unit_id);
CREATE UNIQUE INDEX import_units_source_stream_ref_idx ON public.import_units USING btree (source_stream_ref) WHERE (source_stream_ref IS NOT NULL);

CREATE TABLE public.import_apply_journal (
    import_apply_journal_id uuid DEFAULT gen_random_uuid() NOT NULL,
    import_session_id uuid NOT NULL,
    import_unit_id uuid NOT NULL,
    mapping_fingerprint text NOT NULL,
    source_row_ref integer NOT NULL,
    target_view_schema_id text NOT NULL,
    owner_create_facade text NOT NULL,
    record_id uuid NOT NULL,
    row_version bigint NOT NULL,
    change_set_id uuid NOT NULL,
    change_set_mutation_ref text NOT NULL,
    owner_result_code text NOT NULL,
    created_or_reused text NOT NULL,
    owner_response_json jsonb NOT NULL,
    row_refresh_json jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT import_apply_journal_pkey PRIMARY KEY (import_apply_journal_id),
    CONSTRAINT import_apply_journal_import_unit_id_mapping_fingerprint_sou_key UNIQUE (import_unit_id, mapping_fingerprint, source_row_ref),
    CONSTRAINT import_apply_journal_change_set_id_fkey FOREIGN KEY (change_set_id) REFERENCES public.change_sets(change_set_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT import_apply_journal_import_session_id_fkey FOREIGN KEY (import_session_id) REFERENCES public.import_sessions(import_session_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT import_apply_journal_import_unit_id_fkey FOREIGN KEY (import_unit_id) REFERENCES public.import_units(import_unit_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT import_apply_journal_record_id_fkey FOREIGN KEY (record_id) REFERENCES public.records(record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT import_apply_journal_row_version_check CHECK (row_version >= 1),
    CONSTRAINT import_apply_journal_source_row_ref_check CHECK (source_row_ref > 0)
);
REVOKE ALL ON TABLE public.import_apply_journal FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.import_apply_journal TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.import_apply_journal TO cartulary_recovery;
REVOKE ALL ON TYPE public.import_apply_journal FROM PUBLIC;
CREATE INDEX import_apply_journal_change_set_id_fk_idx ON public.import_apply_journal USING btree (change_set_id);
CREATE INDEX import_apply_journal_record_idx ON public.import_apply_journal USING btree (record_id, created_at DESC);
CREATE INDEX import_apply_journal_session_unit_idx ON public.import_apply_journal USING btree (import_session_id, import_unit_id, source_row_ref);

CREATE TABLE public.import_apply_unit_plans (
    import_session_id uuid NOT NULL,
    import_unit_id uuid NOT NULL,
    apply_job_id uuid NOT NULL,
    discovery_sequence integer NOT NULL,
    source_file_kind text NOT NULL,
    source_content_sha256 text NOT NULL,
    source_stream_ref text NOT NULL,
    source_rows_sha256 text,
    parser_profile_id text NOT NULL,
    parser_version text NOT NULL,
    locator_kind text NOT NULL,
    locator text NOT NULL,
    source_rect_a1 text,
    mapping_fingerprint text NOT NULL,
    approved_mapping_json jsonb NOT NULL,
    approved_mapping_sha256 text NOT NULL,
    target_kind text NOT NULL,
    target_view_schema_id text,
    extension_profile_id text,
    owner_binding_id text NOT NULL,
    target_registry_sha256 text NOT NULL,
    admitted_at timestamp with time zone NOT NULL,
    CONSTRAINT import_apply_unit_plans_pk PRIMARY KEY (import_session_id, import_unit_id, apply_job_id),
    CONSTRAINT import_apply_unit_plans_session_sequence_uq UNIQUE (import_session_id, discovery_sequence),
    CONSTRAINT import_apply_unit_plans_unit_uq UNIQUE (import_unit_id),
    CONSTRAINT import_apply_unit_plans_job_fk FOREIGN KEY (apply_job_id) REFERENCES public.jobs(job_id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT import_apply_unit_plans_session_fk FOREIGN KEY (import_session_id) REFERENCES public.import_sessions(import_session_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT import_apply_unit_plans_unit_fk FOREIGN KEY (import_unit_id) REFERENCES public.import_units(import_unit_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT import_apply_unit_plans_digest_ck CHECK (source_content_sha256 ~ '^[0-9a-f]{64}$' AND mapping_fingerprint ~ '^[0-9a-f]{64}$'
        AND approved_mapping_sha256 ~ '^[0-9a-f]{64}$' AND target_registry_sha256 ~ '^[0-9a-f]{64}$'),
    CONSTRAINT import_apply_unit_plans_mapping_json_ck CHECK (jsonb_typeof(approved_mapping_json) = 'object'::text),
    CONSTRAINT import_apply_unit_plans_rectangle_ck CHECK (
        (target_kind='view_schema' AND source_rect_a1 IS NOT NULL)
        OR (target_kind='network_flow_table' AND source_rect_a1 IS NULL)
    ),
    CONSTRAINT import_apply_unit_plans_sequence_ck CHECK (discovery_sequence > 0),
    CONSTRAINT import_apply_unit_plans_source_authority_ck CHECK ((target_kind='view_schema' AND source_rows_sha256 IS NOT NULL AND source_rows_sha256 ~ '^[0-9a-f]{64}$')
        OR (target_kind='network_flow_table' AND source_rows_sha256 IS NULL)),
    CONSTRAINT import_apply_unit_plans_target_kind_ck CHECK (target_kind = ANY (ARRAY['view_schema'::text, 'network_flow_table'::text])),
    CONSTRAINT import_apply_unit_plans_target_shape_ck CHECK (target_kind = 'view_schema'::text AND target_view_schema_id IS NOT NULL AND extension_profile_id IS NULL OR target_kind = 'network_flow_table'::text AND target_view_schema_id IS NULL AND extension_profile_id IS NOT NULL)
);
REVOKE ALL ON TABLE public.import_apply_unit_plans FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.import_apply_unit_plans TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.import_apply_unit_plans TO cartulary_recovery;
REVOKE ALL ON TYPE public.import_apply_unit_plans FROM PUBLIC;
CREATE INDEX import_apply_unit_plans_apply_job_id_fk_idx ON public.import_apply_unit_plans USING btree (apply_job_id);

CREATE TABLE public.import_unit_apply_outcomes (
    import_unit_apply_outcome_id uuid DEFAULT gen_random_uuid() NOT NULL,
    import_session_id uuid NOT NULL,
    import_unit_id uuid NOT NULL,
    apply_job_id uuid NOT NULL,
    discovery_sequence integer NOT NULL,
    unit_commit_id text NOT NULL,
    outcome_status text NOT NULL,
    actor_user_id uuid NOT NULL,
    target_kind text NOT NULL,
    target_view_schema_id text,
    extension_profile_id text,
    owner_binding_id text NOT NULL,
    source_content_sha256 text NOT NULL,
    mapping_fingerprint text NOT NULL,
    owner_result_json jsonb DEFAULT '{}'::jsonb NOT NULL,
    resource_refs_json jsonb DEFAULT '[]'::jsonb NOT NULL,
    change_set_id uuid,
    error_code text,
    reason_code text,
    committed_at timestamp with time zone NOT NULL,
    error_retryable boolean DEFAULT false NOT NULL,
    error_details_json jsonb DEFAULT '{}'::jsonb NOT NULL,
    CONSTRAINT import_unit_apply_outcomes_pkey PRIMARY KEY (import_unit_apply_outcome_id),
    CONSTRAINT import_unit_apply_outcomes_commit_uq UNIQUE (unit_commit_id),
    CONSTRAINT import_unit_apply_outcomes_session_sequence_uq UNIQUE (import_session_id, discovery_sequence),
    CONSTRAINT import_unit_apply_outcomes_unit_uq UNIQUE (import_unit_id),
    CONSTRAINT import_unit_apply_outcomes_actor_fk FOREIGN KEY (actor_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT import_unit_apply_outcomes_change_set_fk FOREIGN KEY (change_set_id) REFERENCES public.change_sets(change_set_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT import_unit_apply_outcomes_job_fk FOREIGN KEY (apply_job_id) REFERENCES public.jobs(job_id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT import_unit_apply_outcomes_plan_fk FOREIGN KEY (import_session_id, import_unit_id, apply_job_id) REFERENCES public.import_apply_unit_plans(import_session_id, import_unit_id, apply_job_id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT import_unit_apply_outcomes_session_fk FOREIGN KEY (import_session_id) REFERENCES public.import_sessions(import_session_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT import_unit_apply_outcomes_unit_fk FOREIGN KEY (import_unit_id) REFERENCES public.import_units(import_unit_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT import_unit_apply_outcomes_commit_id_ck CHECK (unit_commit_id ~ '^import-unit:[0-9a-f-]{36}:[0-9a-f-]{36}$'::text),
    CONSTRAINT import_unit_apply_outcomes_error_details_ck CHECK (jsonb_typeof(error_details_json) = 'object'::text),
    CONSTRAINT import_unit_apply_outcomes_error_shape_ck CHECK (outcome_status = 'applied'::text AND error_code IS NULL AND reason_code IS NULL AND error_retryable = false AND error_details_json = '{}'::jsonb OR (outcome_status = ANY (ARRAY['failed'::text, 'canceled'::text])) AND error_code IS NOT NULL AND reason_code IS NOT NULL AND (error_details_json ->> 'reason_code'::text) = reason_code),
    CONSTRAINT import_unit_apply_outcomes_mapping_digest_ck CHECK (mapping_fingerprint ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT import_unit_apply_outcomes_owner_result_ck CHECK (jsonb_typeof(owner_result_json) = ANY (ARRAY['object'::text, 'array'::text])),
    CONSTRAINT import_unit_apply_outcomes_resource_refs_ck CHECK (jsonb_typeof(resource_refs_json) = 'array'::text),
    CONSTRAINT import_unit_apply_outcomes_sequence_ck CHECK (discovery_sequence > 0),
    CONSTRAINT import_unit_apply_outcomes_source_digest_ck CHECK (source_content_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT import_unit_apply_outcomes_status_ck CHECK (outcome_status = ANY (ARRAY['applied'::text, 'failed'::text, 'canceled'::text])),
    CONSTRAINT import_unit_apply_outcomes_target_kind_ck CHECK (target_kind = ANY (ARRAY['view_schema'::text, 'network_flow_table'::text])),
    CONSTRAINT import_unit_apply_outcomes_target_shape_ck CHECK (target_kind = 'view_schema'::text AND target_view_schema_id IS NOT NULL AND extension_profile_id IS NULL AND change_set_id IS NOT NULL OR target_kind = 'network_flow_table'::text AND target_view_schema_id IS NULL AND extension_profile_id IS NOT NULL AND change_set_id IS NULL OR outcome_status <> 'applied'::text AND (target_kind = 'view_schema'::text AND target_view_schema_id IS NOT NULL AND extension_profile_id IS NULL OR target_kind = 'network_flow_table'::text AND target_view_schema_id IS NULL AND extension_profile_id IS NOT NULL))
);
REVOKE ALL ON TABLE public.import_unit_apply_outcomes FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.import_unit_apply_outcomes TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.import_unit_apply_outcomes TO cartulary_recovery;
REVOKE ALL ON TYPE public.import_unit_apply_outcomes FROM PUBLIC;
CREATE INDEX import_unit_apply_outcomes_actor_user_id_fk_idx ON public.import_unit_apply_outcomes USING btree (actor_user_id);
CREATE INDEX import_unit_apply_outcomes_apply_job_id_fk_idx ON public.import_unit_apply_outcomes USING btree (apply_job_id);
CREATE INDEX import_unit_apply_outcomes_change_set_id_fk_idx ON public.import_unit_apply_outcomes USING btree (change_set_id);
CREATE INDEX import_unit_apply_outcomes_finalize_idx ON public.import_unit_apply_outcomes USING btree (import_session_id, discovery_sequence, import_unit_id);
CREATE INDEX import_unit_apply_outcomes_import_session_id_import_un_71ce6c33 ON public.import_unit_apply_outcomes USING btree (import_session_id, import_unit_id, apply_job_id);

CREATE TABLE public.import_unit_projection_rows (
    import_unit_id uuid NOT NULL,
    source_row_ref integer NOT NULL,
    row_json bytea NOT NULL,
    CONSTRAINT import_unit_projection_rows_pkey PRIMARY KEY (import_unit_id, source_row_ref),
    CONSTRAINT import_unit_projection_rows_unit_fk FOREIGN KEY (import_unit_id) REFERENCES public.import_units(import_unit_id) ON UPDATE NO ACTION ON DELETE CASCADE,
    CONSTRAINT import_unit_projection_rows_ref_ck CHECK (source_row_ref >= 2),
    CONSTRAINT import_unit_projection_rows_bytes_ck CHECK (octet_length(row_json) > 0)
);
ALTER TABLE public.import_unit_projection_rows ALTER COLUMN row_json SET STORAGE EXTERNAL;
REVOKE ALL ON TABLE public.import_unit_projection_rows FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.import_unit_projection_rows TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.import_unit_projection_rows TO cartulary_recovery;
REVOKE ALL ON TYPE public.import_unit_projection_rows FROM PUBLIC;

-- A source is stored once for its import session. The runtime writes it once, and
-- it leaves only with its session.
CREATE TABLE public.import_session_sources (
    import_session_id uuid NOT NULL,
    source_content_sha256 text NOT NULL,
    source_byte_size bigint NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT import_session_sources_pkey PRIMARY KEY (import_session_id),
    CONSTRAINT import_session_sources_import_session_id_fkey FOREIGN KEY (import_session_id) REFERENCES public.import_sessions(import_session_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT import_session_sources_sha_ck CHECK (source_content_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT import_session_sources_source_byte_size_ck CHECK (source_byte_size >= 0)
);
REVOKE ALL ON TABLE public.import_session_sources FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.import_session_sources TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.import_session_sources TO cartulary_recovery;
REVOKE ALL ON TYPE public.import_session_sources FROM PUBLIC;

-- A stream is the capability that binds an opaque reference to one session and
-- one import unit. The session source holds the digest, the size and the bytes.
CREATE TABLE public.import_source_streams (
    source_stream_ref text NOT NULL,
    import_session_id uuid NOT NULL,
    import_unit_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT import_source_streams_pkey PRIMARY KEY (source_stream_ref),
    CONSTRAINT import_source_streams_import_unit_id_key UNIQUE (import_unit_id),
    CONSTRAINT import_source_streams_import_unit_id_fkey FOREIGN KEY (import_unit_id) REFERENCES public.import_units(import_unit_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT import_source_streams_import_session_id_fkey FOREIGN KEY (import_session_id) REFERENCES public.import_session_sources(import_session_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT import_source_streams_ref_ck CHECK (source_stream_ref ~ '^impsrc_[0-9a-f]{32}$'::text)
);
REVOKE ALL ON TABLE public.import_source_streams FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.import_source_streams TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.import_source_streams TO cartulary_recovery;
REVOKE ALL ON TYPE public.import_source_streams FROM PUBLIC;
CREATE INDEX import_source_streams_session_idx ON public.import_source_streams USING btree (import_session_id, import_unit_id);

-- The bytes of a source are 64 KiB chunks, so no statement holds a whole source.
-- Chunk n holds bytes [65536*n, 65536*(n+1)). An empty source has no chunk.
CREATE TABLE public.import_session_source_chunks (
    import_session_id uuid NOT NULL,
    chunk_ordinal bigint NOT NULL,
    source_bytes bytea NOT NULL,
    CONSTRAINT import_session_source_chunks_pkey PRIMARY KEY (import_session_id, chunk_ordinal),
    CONSTRAINT import_session_source_chunks_import_session_id_fkey FOREIGN KEY (import_session_id) REFERENCES public.import_session_sources(import_session_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT import_session_source_chunks_ordinal_ck CHECK (chunk_ordinal >= 0),
    CONSTRAINT import_session_source_chunks_size_ck CHECK (octet_length(source_bytes) BETWEEN 1 AND 65536)
);
ALTER TABLE public.import_session_source_chunks ALTER COLUMN source_bytes SET STORAGE EXTERNAL;
REVOKE ALL ON TABLE public.import_session_source_chunks FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.import_session_source_chunks TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.import_session_source_chunks TO cartulary_recovery;
REVOKE ALL ON TYPE public.import_session_source_chunks FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.import_reject_committed_source_update() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog, public AS $$
BEGIN
    RAISE EXCEPTION 'committed import sources are immutable';
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.import_reject_committed_source_update() FROM PUBLIC;

CREATE TRIGGER import_committed_source_blobs_immutable_update BEFORE UPDATE ON public.import_committed_source_blobs FOR EACH ROW EXECUTE FUNCTION public.import_reject_committed_source_update();

CREATE TRIGGER import_committed_source_chunks_immutable_update BEFORE UPDATE ON public.import_committed_source_chunks FOR EACH ROW EXECUTE FUNCTION public.import_reject_committed_source_update();

CREATE TRIGGER import_committed_sources_immutable_update BEFORE UPDATE ON public.import_committed_sources FOR EACH ROW EXECUTE FUNCTION public.import_reject_committed_source_update();

-- ---- Network Flow ----

CREATE TABLE public.network_flow_graph_views (
    graph_view_id text NOT NULL,
    incident_id uuid NOT NULL,
    display_name text NOT NULL,
    normalized_display_name text NOT NULL,
    declaration_state text NOT NULL,
    semantic_query_json jsonb NOT NULL,
    semantic_query_sha256 text NOT NULL,
    desired_source_snapshot_id text NOT NULL,
    selected_projection_result_id text,
    selected_source_snapshot_id text,
    selected_projection_schema_id text,
    selected_projection_version text,
    selected_normalized_configuration_sha256 text,
    selected_normalized_source_sha256 text,
    selected_canonical_output_sha256 text,
    graph_view_version bigint NOT NULL,
    materialization_generation bigint NOT NULL,
    created_by_user_id uuid NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    retired_at timestamp with time zone,
    latest_job_id uuid,
    last_failure_code text,
    last_failed_at timestamp with time zone,
    refresh_intent_json jsonb NOT NULL,
    selected_source_binding_json jsonb,
    CONSTRAINT network_flow_graph_views_pkey PRIMARY KEY (graph_view_id),
    CONSTRAINT network_flow_graph_views_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT network_flow_graph_views_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT network_flow_graph_views_latest_job_id_fkey FOREIGN KEY (incident_id, latest_job_id) REFERENCES public.jobs(incident_id, job_id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT network_flow_graph_views_display_name_ck CHECK (char_length(display_name) >= 1 AND char_length(display_name) <= 64 AND display_name !~ '[[:cntrl:]]'::text AND char_length(normalized_display_name) >= 1 AND char_length(normalized_display_name) <= 64 AND normalized_display_name !~ '[[:cntrl:]]'::text),
    CONSTRAINT network_flow_graph_views_failure_ck CHECK (last_failure_code IS NULL AND last_failed_at IS NULL OR last_failure_code ~ '^network_flow_[a-z0-9_]+$'::text AND last_failed_at IS NOT NULL),
    CONSTRAINT network_flow_graph_views_id_ck CHECK (graph_view_id ~ '^nfgv_[a-f0-9]{32}$'::text),
    CONSTRAINT network_flow_graph_views_refresh_intent_ck CHECK (
        jsonb_typeof(refresh_intent_json) = 'object'),
    CONSTRAINT network_flow_graph_views_selected_binding_ck CHECK (selected_projection_result_id IS NULL AND selected_source_snapshot_id IS NULL AND selected_projection_schema_id IS NULL AND selected_projection_version IS NULL AND selected_normalized_configuration_sha256 IS NULL AND selected_normalized_source_sha256 IS NULL AND selected_canonical_output_sha256 IS NULL OR selected_projection_result_id ~ '^gpres_[a-f0-9]{64}$'::text AND selected_source_snapshot_id IS NOT NULL AND selected_projection_schema_id = 'graph_projection.v2'::text AND selected_projection_version IS NOT NULL AND selected_normalized_configuration_sha256 ~ '^[a-f0-9]{64}$'::text AND selected_normalized_source_sha256 ~ '^[a-f0-9]{64}$'::text AND selected_canonical_output_sha256 ~ '^[a-f0-9]{64}$'::text),
    CONSTRAINT network_flow_graph_views_selected_source_ck CHECK (
        (selected_projection_result_id IS NULL AND selected_source_binding_json IS NULL)
        OR (selected_projection_result_id IS NOT NULL AND selected_source_binding_json IS NOT NULL
            AND jsonb_typeof(selected_source_binding_json) = 'object')),
    CONSTRAINT network_flow_graph_views_semantic_query_ck CHECK (jsonb_typeof(semantic_query_json) = 'object'::text AND semantic_query_sha256 ~ '^[a-f0-9]{64}$'::text),
    CONSTRAINT network_flow_graph_views_source_snapshot_ck CHECK (char_length(desired_source_snapshot_id) >= 1 AND char_length(desired_source_snapshot_id) <= 255 AND desired_source_snapshot_id !~ '[[:cntrl:]]'::text),
    CONSTRAINT network_flow_graph_views_state_ck CHECK (declaration_state = ANY (ARRAY['active'::text, 'retired'::text])),
    CONSTRAINT network_flow_graph_views_state_time_ck CHECK (declaration_state = 'active'::text AND retired_at IS NULL OR declaration_state = 'retired'::text AND retired_at IS NOT NULL),
    CONSTRAINT network_flow_graph_views_times_ck CHECK (updated_at >= created_at AND (retired_at IS NULL OR retired_at >= created_at) AND (last_failed_at IS NULL OR last_failed_at >= created_at)),
    CONSTRAINT network_flow_graph_views_versions_ck CHECK (graph_view_version >= 1 AND materialization_generation >= 1)
);
REVOKE ALL ON TABLE public.network_flow_graph_views FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.network_flow_graph_views TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.network_flow_graph_views TO cartulary_recovery;
REVOKE ALL ON TYPE public.network_flow_graph_views FROM PUBLIC;
GRANT USAGE ON TYPE public.network_flow_graph_views TO cartulary_runtime, cartulary_recovery;
CREATE INDEX network_flow_graph_views_active_order_idx ON public.network_flow_graph_views USING btree (incident_id, normalized_display_name, graph_view_id) WHERE (declaration_state = 'active'::text);
CREATE INDEX network_flow_graph_views_created_by_user_id_fk_idx ON public.network_flow_graph_views USING btree (created_by_user_id);
CREATE INDEX network_flow_graph_views_latest_job_id_fk_idx ON public.network_flow_graph_views USING btree (latest_job_id);
CREATE INDEX network_flow_graph_views_latest_job_id_scope_idx ON public.network_flow_graph_views (incident_id, latest_job_id);
CREATE INDEX network_flow_graph_views_retained_count_idx ON public.network_flow_graph_views USING btree (incident_id, declaration_state, graph_view_id);
CREATE INDEX network_flow_graph_views_selected_result_idx ON public.network_flow_graph_views USING btree (selected_projection_result_id) WHERE (selected_projection_result_id IS NOT NULL);

CREATE TABLE public.network_flow_indicator_bindings (
    network_flow_indicator_binding_id text NOT NULL,
    incident_id uuid NOT NULL,
    target_indicator_record_id uuid NOT NULL,
    target_indicator_type text NOT NULL,
    target_indicator_value_kind text NOT NULL,
    target_indicator_normalized_value text NOT NULL,
    selector_kind text NOT NULL,
    candidate_value text NOT NULL,
    source_row_refs jsonb NOT NULL,
    source_row_ref_row_ids text[] NOT NULL,
    source_row_refs_truncated boolean DEFAULT false NOT NULL,
    source_row_refs_total_count bigint NOT NULL,
    created_by_user_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT network_flow_indicator_bindings_pkey PRIMARY KEY (network_flow_indicator_binding_id),
    CONSTRAINT network_flow_indicator_bindings_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT network_flow_indicator_bindings_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT network_flow_indicator_bindings_target_indicator_record_id_fkey FOREIGN KEY (incident_id, target_indicator_record_id) REFERENCES public.indicators(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT network_flow_indicator_bindings_candidate_ck CHECK (char_length(candidate_value) >= 1 AND char_length(candidate_value) <= 45 AND candidate_value = target_indicator_normalized_value),
    CONSTRAINT network_flow_indicator_bindings_id_ck CHECK (network_flow_indicator_binding_id ~ '^nfb_[a-f0-9]{32}$'::text),
    CONSTRAINT network_flow_indicator_bindings_selector_kind_ck CHECK (selector_kind = ANY (ARRAY['row_field_value'::text, 'row_refs'::text, 'graph_vertex'::text, 'graph_edge'::text])),
    CONSTRAINT network_flow_indicator_bindings_source_count_ck CHECK (source_row_refs_total_count >= cardinality(source_row_ref_row_ids) AND source_row_refs_total_count > 0),
    CONSTRAINT network_flow_indicator_bindings_source_refs_ck CHECK (jsonb_typeof(source_row_refs) = 'array'::text AND jsonb_array_length(source_row_refs) >= 1 AND cardinality(source_row_ref_row_ids) >= 1),
    CONSTRAINT network_flow_indicator_bindings_target_ck CHECK ((target_indicator_type = ANY (ARRAY['ipv4_addr'::text, 'ipv6_addr'::text])) AND target_indicator_value_kind = 'atomic'::text)
);
REVOKE ALL ON TABLE public.network_flow_indicator_bindings FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.network_flow_indicator_bindings TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.network_flow_indicator_bindings TO cartulary_recovery;
REVOKE ALL ON TYPE public.network_flow_indicator_bindings FROM PUBLIC;
CREATE INDEX network_flow_indicator_bindings_created_by_user_id_fk_idx ON public.network_flow_indicator_bindings USING btree (created_by_user_id);
CREATE UNIQUE INDEX network_flow_indicator_bindings_identity_uidx ON public.network_flow_indicator_bindings USING btree (incident_id, target_indicator_record_id, candidate_value, source_row_ref_row_ids);
CREATE INDEX network_flow_indicator_bindings_incident_created_idx ON public.network_flow_indicator_bindings USING btree (incident_id, created_at DESC, network_flow_indicator_binding_id);
CREATE INDEX network_flow_indicator_bindings_target_indicator_recor_e8bba056 ON public.network_flow_indicator_bindings USING btree (target_indicator_record_id);

-- +goose StatementBegin
CREATE FUNCTION public.network_flow_endpoints_are_valid_v1(a_ip text, a_port integer, b_ip text, b_port integer)
RETURNS boolean LANGUAGE plpgsql IMMUTABLE PARALLEL SAFE SET search_path = pg_catalog, public AS $$
BEGIN
    IF NOT public.network_flow_ip_literal_is_canonical_v1(a_ip)
       OR NOT public.network_flow_ip_literal_is_canonical_v1(b_ip)
       OR (a_port IS NOT NULL AND (a_port < 0 OR a_port > 65535))
       OR (b_port IS NOT NULL AND (b_port < 0 OR b_port > 65535)) THEN RETURN false; END IF;
    RETURN a_ip::inet < b_ip::inet OR
        (a_ip::inet = b_ip::inet AND
         (a_port IS NULL OR (b_port IS NOT NULL AND a_port <= b_port)));
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.network_flow_endpoints_are_valid_v1(text,integer,text,integer) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.network_flow_endpoints_are_valid_v1(text,integer,text,integer) TO cartulary_runtime, cartulary_recovery;

-- A row belongs to the table of its incident and creator. Statement triggers
-- enforce this once per statement. A foreign key would check it once per row,
-- which a large import cannot pay inside its time budget (NF-REQ-171a).
CREATE TABLE public.network_flow_rows (
    network_flow_row_id text NOT NULL,
    network_flow_table_id text NOT NULL,
    incident_id uuid NOT NULL,
    source_row_number bigint NOT NULL,
    source_row_digest_sha256 text NOT NULL,
    normalized_row_digest_sha256 text NOT NULL,
    mapping_fingerprint text NOT NULL,
    flow_start_utc timestamp with time zone NOT NULL,
    flow_end_utc timestamp with time zone NOT NULL,
    endpoint_a_ip text NOT NULL,
    endpoint_b_ip text NOT NULL,
    endpoint_a_port integer,
    endpoint_b_port integer,
    ip_protocol integer NOT NULL,
    bytes_count text NOT NULL,
    packets_count text NOT NULL,
    exporter_id text,
    input_interface text,
    output_interface text,
    tcp_flags integer,
    application_label text,
    unmapped_values jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by_user_id uuid NOT NULL,
    direction_kind text NOT NULL,
    from_endpoint text NOT NULL,
    direction_reason text NOT NULL,
    direction_first_endpoint text NOT NULL,
    direction_first_role text NOT NULL,
    direction_second_role text NOT NULL,
    direction_input_value_digests text NOT NULL,
    CONSTRAINT network_flow_rows_pkey PRIMARY KEY (network_flow_row_id),
    CONSTRAINT network_flow_rows_table_source_row_key UNIQUE (network_flow_table_id, source_row_number),
    CONSTRAINT network_flow_rows_direction_ck CHECK (
        (direction_kind IN ('client_to_server','source_to_destination')
         AND from_endpoint IN ('a','b') AND direction_reason = ''
         AND (endpoint_a_ip <> endpoint_b_ip OR endpoint_a_port IS DISTINCT FROM endpoint_b_port OR from_endpoint = 'a'))
        OR (direction_kind = 'unknown' AND from_endpoint = ''
            AND direction_reason IN ('missing_orientation','incomplete_orientation'))
    ),
    CONSTRAINT network_flow_rows_endpoints_ck CHECK (
        public.network_flow_endpoints_are_valid_v1(endpoint_a_ip,endpoint_a_port,endpoint_b_ip,endpoint_b_port) IS TRUE),
    CONSTRAINT network_flow_rows_id_ck CHECK (
        char_length(network_flow_row_id) = 68 AND network_flow_row_id ~ '^nfr_[a-f0-9]+$'::text),
    CONSTRAINT network_flow_rows_nullable_text_ck CHECK ((exporter_id IS NULL OR char_length(exporter_id) <= 256 AND exporter_id !~ '[[:cntrl:]]'::text) AND (input_interface IS NULL OR char_length(input_interface) <= 256 AND input_interface !~ '[[:cntrl:]]'::text) AND (output_interface IS NULL OR char_length(output_interface) <= 256 AND output_interface !~ '[[:cntrl:]]'::text) AND (application_label IS NULL OR char_length(application_label) <= 256 AND application_label !~ '[[:cntrl:]]'::text)),
    CONSTRAINT network_flow_rows_positive_row_ck CHECK (source_row_number > 0),
    CONSTRAINT network_flow_rows_protocol_flags_ck CHECK (ip_protocol >= 0 AND ip_protocol <= 255 AND (tcp_flags IS NULL OR tcp_flags >= 0 AND tcp_flags <= 255)),
    CONSTRAINT network_flow_rows_sha_ck CHECK (
        char_length(source_row_digest_sha256) = 64 AND source_row_digest_sha256 ~ '^[a-f0-9]+$'::text
        AND char_length(normalized_row_digest_sha256) = 64 AND normalized_row_digest_sha256 ~ '^[a-f0-9]+$'::text
        AND char_length(mapping_fingerprint) = 64 AND mapping_fingerprint ~ '^[a-f0-9]+$'::text),
    CONSTRAINT network_flow_rows_time_order_ck CHECK (flow_end_utc >= flow_start_utc),
    CONSTRAINT network_flow_rows_uint64_text_ck CHECK (bytes_count ~ '^(0|[1-9][0-9]{0,19})$'::text AND packets_count ~ '^(0|[1-9][0-9]{0,19})$'::text AND bytes_count::numeric <= '18446744073709551615'::numeric AND packets_count::numeric <= '18446744073709551615'::numeric),
    CONSTRAINT network_flow_rows_unmapped_values_object_ck
    CHECK (jsonb_typeof(unmapped_values) = 'object'::text),
    CONSTRAINT network_flow_rows_direction_evidence_ck CHECK (
        direction_first_endpoint IN ('a','b')
        AND direction_first_role IN ('','client','server')
        AND direction_second_role IN ('','client','server')
        AND (endpoint_a_ip <> endpoint_b_ip OR endpoint_a_port IS DISTINCT FROM endpoint_b_port OR direction_first_endpoint = 'a')
        AND direction_input_value_digests ~ '^[0-9a-f]+$'
        AND CASE direction_kind
            WHEN 'source_to_destination' THEN
                direction_first_role = '' AND direction_second_role = ''
                AND from_endpoint = direction_first_endpoint
                AND char_length(direction_input_value_digests) = 256
            WHEN 'client_to_server' THEN
                direction_first_role <> '' AND direction_second_role <> '' AND direction_first_role <> direction_second_role
                AND from_endpoint = CASE
                    WHEN endpoint_a_ip = endpoint_b_ip AND endpoint_a_port IS NOT DISTINCT FROM endpoint_b_port THEN 'a'
                    WHEN direction_first_role = 'client' THEN direction_first_endpoint
                    WHEN direction_first_endpoint = 'a' THEN 'b'
                    ELSE 'a' END
                AND char_length(direction_input_value_digests) = 384
            WHEN 'unknown' THEN
                (direction_first_role = '' OR direction_second_role = '')
                AND direction_reason = CASE WHEN direction_first_role = '' AND direction_second_role = '' THEN 'missing_orientation' ELSE 'incomplete_orientation' END
                AND char_length(direction_input_value_digests) = 384
            ELSE false END)
);
REVOKE ALL ON TABLE public.network_flow_rows FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.network_flow_rows TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.network_flow_rows TO cartulary_recovery;
REVOKE ALL ON TYPE public.network_flow_rows FROM PUBLIC;
CREATE INDEX network_flow_rows_direction_idx ON public.network_flow_rows USING btree (incident_id, network_flow_table_id, direction_kind, direction_reason);
CREATE INDEX network_flow_rows_incident_default_keyset_idx ON public.network_flow_rows USING btree (incident_id, flow_start_utc, flow_end_utc, source_row_number, network_flow_row_id, network_flow_table_id);
CREATE INDEX network_flow_rows_table_default_keyset_idx ON public.network_flow_rows USING btree (network_flow_table_id, flow_start_utc, flow_end_utc, source_row_number, network_flow_row_id);

-- The evidence inputs of a table are the inputs of its approved mapping: four
-- declared inputs or six Flow Search inputs, in the order of NF-REQ-080f. Each has
-- its own positive ordinal and a header digest.
-- +goose StatementBegin
CREATE FUNCTION public.network_flow_direction_evidence_inputs_are_valid_v1(inputs jsonb, source_profile text)
RETURNS boolean LANGUAGE plpgsql IMMUTABLE PARALLEL SAFE SET search_path = pg_catalog, public AS $$
DECLARE
    expected text[]; item jsonb; ordinals text[] := '{}';
BEGIN
    IF jsonb_typeof(inputs) IS DISTINCT FROM 'array' OR source_profile IS NULL THEN RETURN false; END IF;
    expected := CASE source_profile
        WHEN 'cisco_sna_flow_search_csv_v2' THEN ARRAY['network_flow.input_first_ip','network_flow.input_first_port','network_flow.input_first_orientation','network_flow.input_second_ip','network_flow.input_second_port','network_flow.input_second_orientation']
        WHEN 'cisco_sna_netflow_csv_v2' THEN ARRAY['network_flow.input_first_ip','network_flow.input_first_port','network_flow.input_second_ip','network_flow.input_second_port']
    END;
    IF expected IS NULL OR jsonb_array_length(inputs) <> cardinality(expected) THEN RETURN false; END IF;
    FOR input_index IN 1..cardinality(expected) LOOP
        item := inputs->(input_index-1);
        IF jsonb_typeof(item) IS DISTINCT FROM 'object'
           OR item - ARRAY['input_key','source_column_ordinal','raw_header_sha256'] <> '{}'::jsonb
           OR NOT (item ?& ARRAY['input_key','source_column_ordinal','raw_header_sha256'])
           OR jsonb_typeof(item->'input_key') <> 'string' OR item->>'input_key' <> expected[input_index]
           OR jsonb_typeof(item->'source_column_ordinal') <> 'number' OR (item->>'source_column_ordinal') !~ '^[1-9][0-9]*$'
           OR NOT pg_input_is_valid(item->>'source_column_ordinal', 'bigint')
           OR (item->>'source_column_ordinal') = ANY(ordinals)
           OR jsonb_typeof(item->'raw_header_sha256') <> 'string'
           OR NOT (char_length(item->>'raw_header_sha256') = 64 AND (item->>'raw_header_sha256') ~ '^[0-9a-f]+$') THEN RETURN false; END IF;
        ordinals := array_append(ordinals, item->>'source_column_ordinal');
    END LOOP;
    RETURN true;
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.network_flow_direction_evidence_inputs_are_valid_v1(jsonb,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.network_flow_direction_evidence_inputs_are_valid_v1(jsonb,text) TO cartulary_runtime, cartulary_recovery;

-- A table keeps its unmapped header text and its evidence inputs once. A row keeps
-- only what differs from row to row, and reads rebuild the public objects from
-- both (NF-REQ-080g, NF-REQ-106a, NF-REQ-109a).
CREATE TABLE public.network_flow_tables (
    network_flow_table_id text NOT NULL,
    incident_id uuid NOT NULL,
    display_name text NOT NULL,
    table_version bigint DEFAULT 1 NOT NULL,
    table_status text NOT NULL,
    source_content_sha256 text NOT NULL,
    source_filename_display text NOT NULL,
    source_filename_digest text NOT NULL,
    source_filename_digest_key_id text NOT NULL,
    mapping_fingerprint text NOT NULL,
    source_profile_id text NOT NULL,
    parser_profile_id text NOT NULL,
    row_count_accepted bigint NOT NULL,
    row_count_rejected bigint NOT NULL,
    diagnostics_truncated boolean DEFAULT false NOT NULL,
    created_by_user_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    committed_source_id uuid NOT NULL,
    source_interpretation_sha256 text NOT NULL,
    source_raw_cell_scalar_limit bigint NOT NULL,
    unmapped_source_columns jsonb DEFAULT '{}'::jsonb NOT NULL,
    direction_evidence_inputs jsonb NOT NULL,
    CONSTRAINT network_flow_tables_pkey PRIMARY KEY (network_flow_table_id),
    CONSTRAINT network_flow_tables_committed_source_key UNIQUE (committed_source_id),
    CONSTRAINT network_flow_tables_incident_identity_key UNIQUE (incident_id, network_flow_table_id),
    CONSTRAINT network_flow_tables_creator_identity_key UNIQUE (incident_id, network_flow_table_id, created_by_user_id),
    CONSTRAINT network_flow_tables_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT network_flow_tables_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT network_flow_tables_committed_source_fk FOREIGN KEY (incident_id, committed_source_id) REFERENCES public.import_committed_sources(incident_id, committed_source_id) ON UPDATE NO ACTION ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED,
    CONSTRAINT network_flow_tables_counts_ck CHECK (row_count_accepted > 0 AND row_count_rejected >= 0),
    CONSTRAINT network_flow_tables_display_name_ck CHECK (char_length(display_name) >= 1 AND char_length(display_name) <= 64 AND display_name !~ '[[:cntrl:]]'::text),
    CONSTRAINT network_flow_tables_id_ck CHECK (network_flow_table_id ~ '^nft_[a-f0-9]{32}$'::text),
    CONSTRAINT network_flow_tables_interpretation_ck CHECK (source_interpretation_sha256 ~ '^[0-9a-f]{64}$'),
    CONSTRAINT network_flow_tables_profile_ids_ck CHECK (char_length(source_profile_id) >= 1 AND char_length(source_profile_id) <= 128 AND source_profile_id !~ '[[:cntrl:]]'::text AND char_length(parser_profile_id) >= 1 AND char_length(parser_profile_id) <= 128 AND parser_profile_id !~ '[[:cntrl:]]'::text),
    CONSTRAINT network_flow_tables_safe_key_id_ck CHECK (source_filename_digest_key_id ~ '^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$'::text),
    CONSTRAINT network_flow_tables_sha_ck CHECK (source_content_sha256 ~ '^[a-f0-9]{64}$'::text AND source_filename_digest ~ '^[a-f0-9]{64}$'::text AND mapping_fingerprint ~ '^[a-f0-9]{64}$'::text),
    CONSTRAINT network_flow_tables_source_filename_display_ck CHECK (char_length(source_filename_display) >= 1 AND char_length(source_filename_display) <= 256 AND source_filename_display !~ '[[:cntrl:]]'::text),
    CONSTRAINT network_flow_tables_source_raw_cell_scalar_limit_ck CHECK (source_raw_cell_scalar_limit BETWEEN 1 AND 16384),
    CONSTRAINT network_flow_tables_status_ck CHECK (table_status = ANY (ARRAY['active'::text, 'soft_deleted'::text])),
    CONSTRAINT network_flow_tables_status_deleted_at_ck CHECK (table_status = 'active'::text AND deleted_at IS NULL OR table_status = 'soft_deleted'::text AND deleted_at IS NOT NULL),
    CONSTRAINT network_flow_tables_timestamps_ck CHECK (updated_at >= created_at AND (deleted_at IS NULL OR deleted_at >= created_at)),
    CONSTRAINT network_flow_tables_version_ck CHECK (table_version >= 1),
    CONSTRAINT network_flow_tables_unmapped_source_columns_object_ck
    CHECK (jsonb_typeof(unmapped_source_columns) = 'object'::text),
    CONSTRAINT network_flow_tables_direction_evidence_inputs_ck
    CHECK (public.network_flow_direction_evidence_inputs_are_valid_v1(direction_evidence_inputs, source_profile_id) IS TRUE)
);
REVOKE ALL ON TABLE public.network_flow_tables FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.network_flow_tables TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.network_flow_tables TO cartulary_recovery;
REVOKE ALL ON TYPE public.network_flow_tables FROM PUBLIC;
CREATE UNIQUE INDEX network_flow_tables_active_display_name_uidx ON public.network_flow_tables USING btree (incident_id, display_name) WHERE (table_status = 'active'::text);
CREATE INDEX network_flow_tables_committed_source_scope_idx ON public.network_flow_tables USING btree (incident_id, committed_source_id);
CREATE INDEX network_flow_tables_active_order_idx ON public.network_flow_tables USING btree (incident_id, created_at, network_flow_table_id) WHERE (table_status = 'active'::text);
CREATE INDEX network_flow_tables_created_by_user_id_fk_idx ON public.network_flow_tables USING btree (created_by_user_id);
CREATE INDEX network_flow_tables_retained_count_idx ON public.network_flow_tables USING btree (incident_id, table_status);

CREATE TABLE public.network_flow_rejected_row_diagnostics (
    diagnostic_id text NOT NULL,
    network_flow_table_id text NOT NULL,
    incident_id uuid NOT NULL,
    source_row_number bigint NOT NULL,
    source_column_ordinal bigint,
    raw_header_sha256 text,
    field_key text,
    error_code text NOT NULL,
    reason_code text NOT NULL,
    safe_sample text,
    raw_value_sha256 text,
    message_key text NOT NULL,
    message_args jsonb DEFAULT '{}'::jsonb NOT NULL,
    message text NOT NULL,
    limit_name text,
    limit_value bigint,
    actual_value bigint,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT network_flow_rejected_row_diagnostics_pkey PRIMARY KEY (network_flow_table_id, diagnostic_id),
    CONSTRAINT network_flow_rejected_row_diagnostics_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT network_flow_rejected_row_diagnostics_table_id_fkey FOREIGN KEY (incident_id, network_flow_table_id) REFERENCES public.network_flow_tables(incident_id, network_flow_table_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT network_flow_rejected_row_diagnostics_error_code_ck CHECK (error_code ~ '^network_flow_[a-z0-9_]+$'::text),
    CONSTRAINT network_flow_rejected_row_diagnostics_id_ck CHECK (diagnostic_id ~ '^nfd_[a-f0-9]{64}$'::text),
    CONSTRAINT network_flow_rejected_row_diagnostics_limit_ck CHECK ((limit_value IS NULL OR limit_value >= 0) AND (actual_value IS NULL OR actual_value >= 0)),
    CONSTRAINT network_flow_rejected_row_diagnostics_message_args_ck CHECK (jsonb_typeof(message_args) = 'object'::text),
    CONSTRAINT network_flow_rejected_row_diagnostics_message_ck CHECK (char_length(message) <= 1024),
    CONSTRAINT network_flow_rejected_row_diagnostics_message_key_ck CHECK (message_key ~ '^network_flow\.diagnostic\.[a-z0-9_]+\.[a-z0-9_]+$'::text),
    CONSTRAINT network_flow_rejected_row_diagnostics_reason_code_ck CHECK (reason_code ~ '^[a-z][a-z0-9_]*$'::text),
    CONSTRAINT network_flow_rejected_row_diagnostics_sample_ck CHECK (safe_sample IS NULL OR char_length(safe_sample) <= 64),
    CONSTRAINT network_flow_rejected_row_diagnostics_sha_ck CHECK ((raw_header_sha256 IS NULL OR raw_header_sha256 ~ '^[a-f0-9]{64}$'::text) AND (raw_value_sha256 IS NULL OR raw_value_sha256 ~ '^[a-f0-9]{64}$'::text)),
    CONSTRAINT network_flow_rejected_row_diagnostics_source_column_ck CHECK (source_column_ordinal IS NULL OR source_column_ordinal > 0),
    CONSTRAINT network_flow_rejected_row_diagnostics_source_row_ck CHECK (source_row_number > 0)
);
REVOKE ALL ON TABLE public.network_flow_rejected_row_diagnostics FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.network_flow_rejected_row_diagnostics TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.network_flow_rejected_row_diagnostics TO cartulary_recovery;
REVOKE ALL ON TYPE public.network_flow_rejected_row_diagnostics FROM PUBLIC;
CREATE INDEX network_flow_rejected_diagnostics_keyset_idx ON public.network_flow_rejected_row_diagnostics USING btree (network_flow_table_id, source_row_number, source_column_ordinal, field_key, error_code, reason_code, diagnostic_id);
CREATE INDEX network_flow_rejected_row_diagnostics_table_id_scope_idx ON public.network_flow_rejected_row_diagnostics (incident_id, network_flow_table_id);

-- PostgreSQL validates addresses. The owner supplies the canonical IPv4 grammar
-- and formats IPv6 from bytes; PostgreSQL display conventions are not the contract.
-- +goose StatementBegin
CREATE FUNCTION public.network_flow_ip_literal_is_canonical_v1(value text)
RETURNS boolean LANGUAGE plpgsql IMMUTABLE PARALLEL SAFE SET search_path = pg_catalog, public AS $$
DECLARE
    address inet; packed bytea; canonical text := ''; groups integer[] := '{}';
    i integer; run_start integer := 0; run_length integer := 0;
    best_start integer := 0; best_length integer := 0;
BEGIN
    IF value IS NULL OR octet_length(value) < 1 OR octet_length(value) > 45
       OR value COLLATE "C" ~ '[^0-9a-f:.]' THEN RETURN false; END IF;
    IF strpos(value, ':') = 0 THEN
        -- Four decimal octets without leading zeroes. PostgreSQL checks range;
        -- no byte-to-text round trip is needed for this unambiguous grammar.
        RETURN value COLLATE "C" ~ '^(0|[1-9][0-9]{0,2})([.](0|[1-9][0-9]{0,2})){3}$'
            AND pg_input_is_valid(value, 'inet');
    END IF;
    -- Avoid an exception subtransaction for every endpoint in bulk imports.
    -- PostgreSQL's soft-error input check preserves false-on-malformed input.
    IF NOT pg_input_is_valid(value, 'inet') THEN RETURN false; END IF;
    address := value::inet;
    packed := inet_send(address);
    IF substring(packed FROM 5 FOR 10) = decode(repeat('00',10),'hex')
          AND get_byte(packed,14) = 255 AND get_byte(packed,15) = 255 THEN
        canonical := '::ffff:';
        FOR i IN 16..19 LOOP
            IF i > 16 THEN canonical := canonical || '.'; END IF;
            canonical := canonical || get_byte(packed,i)::text;
        END LOOP;
    ELSE
        FOR i IN 1..8 LOOP
            groups := array_append(groups, get_byte(packed,2*i+2)*256 + get_byte(packed,2*i+3));
            IF groups[i] = 0 THEN
                IF run_length = 0 THEN run_start := i; END IF;
                run_length := run_length + 1;
                IF run_length >= 2 AND run_length > best_length THEN
                    best_start := run_start; best_length := run_length;
                END IF;
            ELSE run_length := 0;
            END IF;
        END LOOP;
        i := 1;
        WHILE i <= 8 LOOP
            IF i = best_start THEN
                canonical := canonical || '::'; i := i + best_length;
            ELSE
                IF canonical <> '' AND right(canonical,1) <> ':' THEN canonical := canonical || ':'; END IF;
                canonical := canonical || to_hex(groups[i]); i := i + 1;
            END IF;
        END LOOP;
    END IF;
    RETURN value COLLATE "C" = canonical COLLATE "C";
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.network_flow_ip_literal_is_canonical_v1(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.network_flow_ip_literal_is_canonical_v1(text) TO cartulary_runtime, cartulary_recovery;

-- +goose StatementBegin
CREATE FUNCTION public.network_flow_reject_immutable_update()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$
BEGIN
    RAISE EXCEPTION 'Network Flow committed analytical rows are immutable'
        USING ERRCODE = '23514';
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.network_flow_reject_immutable_update() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.network_flow_reject_immutable_update() TO cartulary_runtime, cartulary_recovery;

-- The tables that new rows name are share-locked, as a foreign key locks them, so
-- a concurrent delete or key update waits for this transaction.
-- +goose StatementBegin
CREATE FUNCTION public.network_flow_rows_require_table()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$
BEGIN
    PERFORM 1 FROM public.network_flow_tables t
     WHERE (t.incident_id, t.network_flow_table_id, t.created_by_user_id) IN
           (SELECT DISTINCT r.incident_id, r.network_flow_table_id, r.created_by_user_id FROM inserted_rows r)
       FOR KEY SHARE OF t;
    IF EXISTS (
        SELECT 1 FROM (SELECT DISTINCT incident_id, network_flow_table_id, created_by_user_id FROM inserted_rows) r
         WHERE NOT EXISTS (
            SELECT 1 FROM public.network_flow_tables t
             WHERE t.incident_id = r.incident_id
               AND t.network_flow_table_id = r.network_flow_table_id
               AND t.created_by_user_id = r.created_by_user_id)) THEN
        RAISE EXCEPTION 'Network Flow rows must belong to a table of their incident and creator'
            USING ERRCODE = '23503', CONSTRAINT = 'network_flow_rows_table_key',
                  SCHEMA = 'public', TABLE = 'network_flow_rows';
    END IF;
    RETURN NULL;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.network_flow_rows_require_table() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.network_flow_rows_require_table() TO cartulary_runtime, cartulary_recovery;

-- Deleting a table deletes its rows.
-- +goose StatementBegin
CREATE FUNCTION public.network_flow_tables_delete_rows()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$
BEGIN
    DELETE FROM public.network_flow_rows r
     USING deleted_tables d
     WHERE r.network_flow_table_id = d.network_flow_table_id
       AND r.incident_id = d.incident_id
       AND r.created_by_user_id = d.created_by_user_id;
    RETURN NULL;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.network_flow_tables_delete_rows() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.network_flow_tables_delete_rows() TO cartulary_runtime, cartulary_recovery;

-- The key of a table cannot change while rows name it, and truncating the tables
-- cannot leave rows behind.
-- +goose StatementBegin
CREATE FUNCTION public.network_flow_tables_keep_row_key()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$
BEGIN
    IF TG_OP = 'TRUNCATE' THEN
        IF EXISTS (SELECT 1 FROM public.network_flow_rows) THEN
            RAISE EXCEPTION 'Network Flow rows must belong to a table of their incident and creator'
                USING ERRCODE = '23503', CONSTRAINT = 'network_flow_rows_table_key',
                      SCHEMA = 'public', TABLE = 'network_flow_rows';
        END IF;
        RETURN NULL;
    END IF;
    IF (NEW.incident_id, NEW.network_flow_table_id, NEW.created_by_user_id)
           IS DISTINCT FROM (OLD.incident_id, OLD.network_flow_table_id, OLD.created_by_user_id)
       AND EXISTS (
           SELECT 1 FROM public.network_flow_rows r
            WHERE r.network_flow_table_id = OLD.network_flow_table_id
              AND r.incident_id = OLD.incident_id
              AND r.created_by_user_id = OLD.created_by_user_id) THEN
        RAISE EXCEPTION 'Network Flow rows must belong to a table of their incident and creator'
            USING ERRCODE = '23503', CONSTRAINT = 'network_flow_rows_table_key',
                  SCHEMA = 'public', TABLE = 'network_flow_tables';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.network_flow_tables_keep_row_key() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.network_flow_tables_keep_row_key() TO cartulary_runtime, cartulary_recovery;

-- A restore loads rows with triggers disabled. Recovery then proves with this
-- predicate that every row belongs to its table.
-- +goose StatementBegin
CREATE FUNCTION public.network_flow_rows_belong_to_tables_v1()
 RETURNS boolean
 LANGUAGE sql
 STABLE
 SET search_path = pg_catalog, public
AS $$
    SELECT NOT EXISTS (
        SELECT 1 FROM public.network_flow_rows r
         WHERE NOT EXISTS (
            SELECT 1 FROM public.network_flow_tables t
             WHERE t.incident_id = r.incident_id
               AND t.network_flow_table_id = r.network_flow_table_id
               AND t.created_by_user_id = r.created_by_user_id))
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.network_flow_rows_belong_to_tables_v1() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.network_flow_rows_belong_to_tables_v1() TO cartulary_recovery;

-- Claim and restore check each row against the evidence inputs of its table.
-- +goose StatementBegin
CREATE FUNCTION public.network_flow_orientation_state_is_valid_v2()
RETURNS boolean LANGUAGE sql STABLE SET search_path = pg_catalog, public AS $$
 SELECT NOT EXISTS (
   SELECT 1 FROM public.network_flow_tables
    WHERE source_profile_id NOT IN ('cisco_sna_netflow_csv_v2','cisco_sna_flow_search_csv_v2')
       OR public.network_flow_direction_evidence_inputs_are_valid_v1(direction_evidence_inputs, source_profile_id) IS NOT TRUE)
 AND NOT EXISTS (
   SELECT 1 FROM public.network_flow_rows r JOIN public.network_flow_tables t USING (network_flow_table_id)
   WHERE r.incident_id <> t.incident_id
      OR public.network_flow_endpoints_are_valid_v1(r.endpoint_a_ip,r.endpoint_a_port,r.endpoint_b_ip,r.endpoint_b_port) IS NOT TRUE
      OR (r.direction_kind = 'source_to_destination') <> (t.source_profile_id = 'cisco_sna_netflow_csv_v2')
      OR char_length(r.direction_input_value_digests) <> 64 * jsonb_array_length(t.direction_evidence_inputs)
 );
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.network_flow_orientation_state_is_valid_v2() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.network_flow_orientation_state_is_valid_v2() TO cartulary_runtime, cartulary_recovery;

CREATE TRIGGER network_flow_rejected_row_diagnostics_immutable_update BEFORE UPDATE ON public.network_flow_rejected_row_diagnostics FOR EACH ROW EXECUTE FUNCTION public.network_flow_reject_immutable_update();

CREATE TRIGGER network_flow_rows_immutable_update BEFORE UPDATE ON public.network_flow_rows FOR EACH ROW EXECUTE FUNCTION public.network_flow_reject_immutable_update();

CREATE TRIGGER network_flow_rows_table_key AFTER INSERT ON public.network_flow_rows
    REFERENCING NEW TABLE AS inserted_rows
    FOR EACH STATEMENT EXECUTE FUNCTION public.network_flow_rows_require_table();

CREATE TRIGGER network_flow_tables_delete_rows AFTER DELETE ON public.network_flow_tables
    REFERENCING OLD TABLE AS deleted_tables
    FOR EACH STATEMENT EXECUTE FUNCTION public.network_flow_tables_delete_rows();

CREATE TRIGGER network_flow_tables_keep_row_key BEFORE UPDATE OF incident_id, network_flow_table_id, created_by_user_id
    ON public.network_flow_tables
    FOR EACH ROW EXECUTE FUNCTION public.network_flow_tables_keep_row_key();

CREATE TRIGGER network_flow_tables_keep_row_key_on_truncate AFTER TRUNCATE ON public.network_flow_tables
    FOR EACH STATEMENT EXECUTE FUNCTION public.network_flow_tables_keep_row_key();

-- ==========================================================================
-- 8. Grid and graph projections
-- ==========================================================================

-- ---- Grid projections ----

CREATE TABLE public.artifact_grid_projection (
    record_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    row_version bigint NOT NULL,
    artifact_type text NOT NULL,
    title text,
    body text,
    timestamp_utc timestamp with time zone,
    updated_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone NOT NULL,
    created_by_user_id uuid,
    comm_id text,
    comm_type text,
    audience text,
    channel_or_meeting text,
    summary text,
    next_report_at timestamp with time zone,
    privilege_tag text,
    handoff_id text,
    outgoing_owner_user_id uuid,
    incoming_owner_user_id uuid,
    current_state_summary text,
    next_checks text,
    acknowledged_at timestamp with time zone,
    status_review_id text,
    review_owner_user_id uuid,
    active_risks_summary text,
    lesson_id text,
    owner_user_id uuid,
    closure_state text,
    finding_statement text,
    finding_kind text,
    finding_state text,
    finding_owner_user_id uuid,
    finding_confidence_score integer,
    finding_closed_at timestamp with time zone,
    finding_updated_at timestamp with time zone,
    finding_confidence_band text,
    investigative_query_query_id text,
    investigative_query_platform text,
    investigative_query_purpose text,
    investigative_query_query_text text,
    investigative_query_created_by_user_id uuid,
    investigative_query_created_at timestamp with time zone,
    investigative_query_created_day date,
    forensic_keyword_keyword_id text,
    forensic_keyword_pattern text,
    forensic_keyword_reason text,
    forensic_keyword_match_mode text,
    forensic_keyword_case_sensitive boolean,
    forensic_keyword_created_at timestamp with time zone,
    forensic_keyword_created_day date,
    timestamp_day date,
    next_report_day date,
    ack_state text NOT NULL,
    linked_record_count integer DEFAULT 0 NOT NULL,
    CONSTRAINT artifact_grid_projection_pkey PRIMARY KEY (record_id),
    CONSTRAINT artifact_grid_projection_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT artifact_grid_projection_finding_owner_user_id_fkey FOREIGN KEY (finding_owner_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT artifact_grid_projection_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT artifact_grid_projection_incoming_owner_user_id_fkey FOREIGN KEY (incoming_owner_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT artifact_grid_projection_investigative_query_created_by_us_fkey FOREIGN KEY (investigative_query_created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT artifact_grid_projection_outgoing_owner_user_id_fkey FOREIGN KEY (outgoing_owner_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT artifact_grid_projection_owner_user_id_fkey FOREIGN KEY (owner_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT artifact_grid_projection_record_id_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.artifacts(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT artifact_grid_projection_review_owner_user_id_fkey FOREIGN KEY (review_owner_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION
);
REVOKE ALL ON TABLE public.artifact_grid_projection FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.artifact_grid_projection TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.artifact_grid_projection TO cartulary_recovery;
REVOKE ALL ON TYPE public.artifact_grid_projection FROM PUBLIC;
CREATE INDEX artifact_grid_projection_created_by_user_id_fk_idx ON public.artifact_grid_projection USING btree (created_by_user_id);
CREATE INDEX artifact_grid_projection_finding_owner_user_id_fk_idx ON public.artifact_grid_projection USING btree (finding_owner_user_id);
CREATE INDEX artifact_grid_projection_finding_state_idx ON public.artifact_grid_projection USING btree (incident_id, artifact_type, finding_state, finding_kind, finding_owner_user_id, finding_updated_at DESC, record_id);
CREATE INDEX artifact_grid_projection_incident_type_updated_idx ON public.artifact_grid_projection USING btree (incident_id, artifact_type, updated_at DESC, record_id);
CREATE INDEX artifact_grid_projection_incoming_owner_user_id_fk_idx ON public.artifact_grid_projection USING btree (incoming_owner_user_id);
CREATE INDEX artifact_grid_projection_investigative_query_created_b_47384917 ON public.artifact_grid_projection USING btree (investigative_query_created_by_user_id);
CREATE INDEX artifact_grid_projection_keyword_mode_idx ON public.artifact_grid_projection USING btree (incident_id, artifact_type, forensic_keyword_match_mode, forensic_keyword_case_sensitive, forensic_keyword_created_at DESC, record_id);
CREATE INDEX artifact_grid_projection_note_linked_idx ON public.artifact_grid_projection USING btree (incident_id, artifact_type, linked_record_count DESC, updated_at DESC, record_id);
CREATE INDEX artifact_grid_projection_outgoing_owner_user_id_fk_idx ON public.artifact_grid_projection USING btree (outgoing_owner_user_id);
CREATE INDEX artifact_grid_projection_owner_user_id_fk_idx ON public.artifact_grid_projection USING btree (owner_user_id);
CREATE INDEX artifact_grid_projection_query_platform_idx ON public.artifact_grid_projection USING btree (incident_id, artifact_type, investigative_query_platform, investigative_query_created_by_user_id, investigative_query_created_at DESC, record_id);
CREATE INDEX artifact_grid_projection_record_id_scope_idx ON public.artifact_grid_projection (incident_id, record_id);
CREATE INDEX artifact_grid_projection_review_owner_user_id_fk_idx ON public.artifact_grid_projection USING btree (review_owner_user_id);

CREATE TABLE public.assessment_grid_projection (
    record_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    row_version bigint NOT NULL,
    subject_ref uuid NOT NULL,
    subject_type text NOT NULL,
    assessment_state text NOT NULL,
    confidence_score integer,
    confidence_band text NOT NULL,
    rationale text NOT NULL,
    assessor uuid NOT NULL,
    assessed_at timestamp with time zone NOT NULL,
    supporting_link_count integer DEFAULT 0 NOT NULL,
    CONSTRAINT assessment_grid_projection_pkey PRIMARY KEY (record_id),
    CONSTRAINT assessment_grid_projection_assessor_fkey FOREIGN KEY (assessor) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT assessment_grid_projection_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT assessment_grid_projection_record_id_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.assessments(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT assessment_grid_projection_assessment_state_check CHECK (assessment_state = ANY (ARRAY['unknown'::text, 'suspected'::text, 'confirmed'::text, 'disproven'::text, 'cleared'::text])),
    CONSTRAINT assessment_grid_projection_confidence_band_check CHECK (confidence_band = ANY (ARRAY['unset'::text, 'low'::text, 'medium'::text, 'high'::text])),
    CONSTRAINT assessment_grid_projection_confidence_score_check CHECK (confidence_score IS NULL OR confidence_score >= 0 AND confidence_score <= 100),
    CONSTRAINT assessment_grid_projection_subject_type_check CHECK (subject_type = ANY (ARRAY['host'::text, 'identity'::text]))
);
REVOKE ALL ON TABLE public.assessment_grid_projection FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.assessment_grid_projection TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.assessment_grid_projection TO cartulary_recovery;
REVOKE ALL ON TYPE public.assessment_grid_projection FROM PUBLIC;
CREATE INDEX assessment_grid_projection_assessor_fk_idx ON public.assessment_grid_projection USING btree (assessor);
CREATE INDEX assessment_grid_projection_incident_confidence_band_idx ON public.assessment_grid_projection USING btree (incident_id, confidence_band, assessed_at DESC, record_id);
CREATE INDEX assessment_grid_projection_incident_sort_idx ON public.assessment_grid_projection USING btree (incident_id, assessed_at DESC, record_id);
CREATE INDEX assessment_grid_projection_incident_state_idx ON public.assessment_grid_projection USING btree (incident_id, assessment_state, assessed_at DESC, record_id);
CREATE INDEX assessment_grid_projection_record_id_scope_idx ON public.assessment_grid_projection (incident_id, record_id);

CREATE TABLE public.decision_grid_projection (
    record_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    row_version bigint NOT NULL,
    summary text,
    status text NOT NULL,
    owner_user_id uuid,
    decision_type text,
    decided_at timestamp with time zone,
    rationale text,
    affected_record_count integer DEFAULT 0 NOT NULL,
    supersedes_record_id uuid,
    updated_at timestamp with time zone NOT NULL,
    is_superseded boolean DEFAULT false NOT NULL,
    CONSTRAINT decision_grid_projection_pkey PRIMARY KEY (record_id),
    CONSTRAINT decision_grid_projection_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT decision_grid_projection_owner_user_id_fkey FOREIGN KEY (owner_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT decision_grid_projection_record_id_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.decisions(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION
);
REVOKE ALL ON TABLE public.decision_grid_projection FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.decision_grid_projection TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.decision_grid_projection TO cartulary_recovery;
REVOKE ALL ON TYPE public.decision_grid_projection FROM PUBLIC;
CREATE INDEX decision_grid_projection_incident_decided_idx ON public.decision_grid_projection USING btree (incident_id, decided_at DESC, record_id);
CREATE INDEX decision_grid_projection_owner_user_id_fk_idx ON public.decision_grid_projection USING btree (owner_user_id);
CREATE INDEX decision_grid_projection_record_id_scope_idx ON public.decision_grid_projection (incident_id, record_id);
CREATE INDEX decision_grid_projection_review_queue_idx ON public.decision_grid_projection USING btree (incident_id, status, owner_user_id, decision_type, decided_at, record_id);
CREATE INDEX decision_grid_projection_superseded_idx ON public.decision_grid_projection USING btree (incident_id, is_superseded, decided_at DESC, record_id);

CREATE TABLE public.evidence_grid_projection (
    record_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    row_version bigint NOT NULL,
    title text,
    lifecycle_state text NOT NULL,
    requested_at timestamp with time zone,
    received_at timestamp with time zone,
    storage_ref text,
    blob_hash text,
    collector_party_text text,
    collector_party_id uuid,
    source_party_text text,
    source_party_id uuid,
    upload_state text NOT NULL,
    linked_record_count integer DEFAULT 0 NOT NULL,
    edited_at timestamp with time zone NOT NULL,
    owner_user_id uuid,
    CONSTRAINT evidence_grid_projection_pkey PRIMARY KEY (record_id),
    CONSTRAINT evidence_grid_projection_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT evidence_grid_projection_record_id_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.evidence(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION
);
REVOKE ALL ON TABLE public.evidence_grid_projection FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.evidence_grid_projection TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.evidence_grid_projection TO cartulary_recovery;
REVOKE ALL ON TYPE public.evidence_grid_projection FROM PUBLIC;
CREATE INDEX evidence_grid_projection_incident_requested_idx ON public.evidence_grid_projection USING btree (incident_id, requested_at DESC, record_id);
CREATE INDEX evidence_grid_projection_lifecycle_idx ON public.evidence_grid_projection USING btree (incident_id, lifecycle_state, upload_state, edited_at DESC, record_id);
CREATE INDEX evidence_grid_projection_record_id_scope_idx ON public.evidence_grid_projection (incident_id, record_id);

CREATE TABLE public.host_grid_projection (
    record_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    row_version bigint NOT NULL,
    display_name text NOT NULL,
    hostname text,
    host_state text NOT NULL,
    linked_event_count integer DEFAULT 0 NOT NULL,
    evidence_count integer DEFAULT 0 NOT NULL,
    location text,
    os_platform text,
    business_owner text,
    criticality text,
    containment_status text,
    edited_at timestamp with time zone NOT NULL,
    fqdn text,
    CONSTRAINT host_grid_projection_pkey PRIMARY KEY (record_id),
    CONSTRAINT host_grid_projection_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT host_grid_projection_record_id_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.hosts(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT host_grid_projection_host_state_check CHECK (host_state = ANY (ARRAY['stub'::text, 'canonical'::text, 'merged'::text]))
);
REVOKE ALL ON TABLE public.host_grid_projection FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.host_grid_projection TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.host_grid_projection TO cartulary_recovery;
REVOKE ALL ON TYPE public.host_grid_projection FROM PUBLIC;
CREATE INDEX host_grid_projection_incident_sort_idx ON public.host_grid_projection USING btree (incident_id, display_name, record_id);
CREATE INDEX host_grid_projection_record_id_scope_idx ON public.host_grid_projection (incident_id, record_id);

CREATE TABLE public.identity_grid_projection (
    record_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    row_version bigint NOT NULL,
    display_name text NOT NULL,
    upn text,
    email public.citext,
    sam_account_name text,
    identity_state text NOT NULL,
    linked_event_count integer DEFAULT 0 NOT NULL,
    evidence_count integer DEFAULT 0 NOT NULL,
    privilege_level text,
    mfa_state text,
    reset_status text,
    edited_at timestamp with time zone NOT NULL,
    CONSTRAINT identity_grid_projection_pkey PRIMARY KEY (record_id),
    CONSTRAINT identity_grid_projection_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT identity_grid_projection_record_id_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.identities(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT identity_grid_projection_identity_state_check CHECK (identity_state = ANY (ARRAY['stub'::text, 'canonical'::text, 'merged'::text]))
);
REVOKE ALL ON TABLE public.identity_grid_projection FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.identity_grid_projection TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.identity_grid_projection TO cartulary_recovery;
REVOKE ALL ON TYPE public.identity_grid_projection FROM PUBLIC;
CREATE INDEX identity_grid_projection_incident_sort_idx ON public.identity_grid_projection USING btree (incident_id, display_name, record_id);
CREATE INDEX identity_grid_projection_record_id_scope_idx ON public.identity_grid_projection (incident_id, record_id);

CREATE TABLE public.indicator_grid_projection (
    record_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    row_version bigint NOT NULL,
    indicator_type text NOT NULL,
    value_kind text NOT NULL,
    display_value text NOT NULL,
    normalized_value text,
    dedupe_key text NOT NULL,
    defanged_value text,
    hash_algorithm text,
    hash_value text,
    stix_pattern text,
    first_observed_at timestamp with time zone,
    last_observed_at timestamp with time zone,
    observation_count integer DEFAULT 0 NOT NULL,
    lifecycle_summary text,
    supporting_link_count integer DEFAULT 0 NOT NULL,
    edited_at timestamp with time zone NOT NULL,
    CONSTRAINT indicator_grid_projection_pkey PRIMARY KEY (record_id),
    CONSTRAINT indicator_grid_projection_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT indicator_grid_projection_record_id_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.indicators(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION
);
REVOKE ALL ON TABLE public.indicator_grid_projection FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.indicator_grid_projection TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.indicator_grid_projection TO cartulary_recovery;
REVOKE ALL ON TYPE public.indicator_grid_projection FROM PUBLIC;
CREATE INDEX indicator_grid_projection_incident_lifecycle_idx ON public.indicator_grid_projection USING btree (incident_id, lifecycle_summary, record_id);
CREATE INDEX indicator_grid_projection_incident_sort_idx ON public.indicator_grid_projection USING btree (incident_id, indicator_type, display_value, record_id);
CREATE INDEX indicator_grid_projection_record_id_scope_idx ON public.indicator_grid_projection (incident_id, record_id);

CREATE TABLE public.party_grid_projection (
    record_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    row_version bigint NOT NULL,
    display_name text,
    party_kind text,
    organization_name text,
    role_title text,
    primary_email text,
    timezone_name text,
    external_ref text,
    notes text,
    updated_at timestamp with time zone NOT NULL,
    CONSTRAINT party_grid_projection_pkey PRIMARY KEY (record_id),
    CONSTRAINT party_grid_projection_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT party_grid_projection_record_id_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.parties(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION
);
REVOKE ALL ON TABLE public.party_grid_projection FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.party_grid_projection TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.party_grid_projection TO cartulary_recovery;
REVOKE ALL ON TYPE public.party_grid_projection FROM PUBLIC;
CREATE INDEX party_grid_projection_incident_display_name_idx ON public.party_grid_projection USING btree (incident_id, display_name, record_id);
CREATE INDEX party_grid_projection_kind_idx ON public.party_grid_projection USING btree (incident_id, party_kind, updated_at DESC, record_id);
CREATE INDEX party_grid_projection_record_id_scope_idx ON public.party_grid_projection (incident_id, record_id);

CREATE TABLE public.task_request_grid_projection (
    record_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    row_version bigint NOT NULL,
    title text,
    status text NOT NULL,
    owner_user_id uuid,
    priority text,
    task_kind text,
    workstream text,
    due_at timestamp with time zone,
    requester_party_text text,
    requester_party_id uuid,
    blocked_reason text,
    completed_at timestamp with time zone,
    external_ticket_ref text,
    closure_summary text,
    decision_record_id uuid,
    linked_record_count integer DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    no_owner boolean DEFAULT false NOT NULL,
    CONSTRAINT task_request_grid_projection_pkey PRIMARY KEY (record_id),
    CONSTRAINT task_request_grid_projection_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT task_request_grid_projection_owner_user_id_fkey FOREIGN KEY (owner_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT task_request_grid_projection_record_id_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.task_requests(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION
);
REVOKE ALL ON TABLE public.task_request_grid_projection FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.task_request_grid_projection TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.task_request_grid_projection TO cartulary_recovery;
REVOKE ALL ON TYPE public.task_request_grid_projection FROM PUBLIC;
CREATE INDEX task_request_grid_projection_due_idx ON public.task_request_grid_projection USING btree (incident_id, due_at, record_id);
CREATE INDEX task_request_grid_projection_incident_updated_idx ON public.task_request_grid_projection USING btree (incident_id, updated_at DESC, record_id);
CREATE INDEX task_request_grid_projection_no_owner_idx ON public.task_request_grid_projection USING btree (incident_id, no_owner, updated_at DESC, record_id);
CREATE INDEX task_request_grid_projection_owner_user_id_fk_idx ON public.task_request_grid_projection USING btree (owner_user_id);
CREATE INDEX task_request_grid_projection_queue_idx ON public.task_request_grid_projection USING btree (incident_id, status, owner_user_id, priority, due_at, record_id);
CREATE INDEX task_request_grid_projection_record_id_scope_idx ON public.task_request_grid_projection (incident_id, record_id);

CREATE TABLE public.timeline_grid_projection (
    record_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    row_version bigint NOT NULL,
    recorded_at timestamp with time zone NOT NULL,
    edited_at timestamp with time zone NOT NULL,
    capture_state text NOT NULL,
    replacement_record_id uuid,
    evidence_count integer DEFAULT 0 NOT NULL,
    has_evidence boolean DEFAULT false NOT NULL,
    has_unresolved_mentions boolean DEFAULT false NOT NULL,
    date_entered_text text,
    analyst_text text,
    mitre_stage_text text,
    device_object_text text,
    ip_address_text text,
    activity_utc_text text,
    activity_local_text text,
    raw_activity_text text,
    activity_synopsis_text text,
    data_source_text text,
    activity_sort_ts timestamp with time zone,
    date_entered_sort_day date,
    activity_time_pair_state text DEFAULT 'disabled'::text NOT NULL,
    host_refs jsonb DEFAULT '[]'::jsonb NOT NULL,
    identity_refs jsonb DEFAULT '[]'::jsonb NOT NULL,
    tags jsonb DEFAULT '[]'::jsonb NOT NULL,
    attached_evidence_refs jsonb DEFAULT '[]'::jsonb NOT NULL,
    CONSTRAINT timeline_grid_projection_pkey PRIMARY KEY (record_id),
    CONSTRAINT timeline_grid_projection_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT timeline_grid_projection_record_id_fkey FOREIGN KEY (incident_id, record_id) REFERENCES public.timeline_events(incident_id, record_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT timeline_grid_projection_replacement_record_id_fkey FOREIGN KEY (incident_id, replacement_record_id) REFERENCES public.timeline_events(incident_id, record_id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT timeline_grid_projection_activity_time_pair_state_check CHECK (activity_time_pair_state = ANY (ARRAY['disabled'::text, 'empty'::text, 'paired_generated'::text, 'paired_user_preserved'::text, 'paired_mismatch'::text, 'conversion_unavailable'::text])),
    CONSTRAINT timeline_grid_projection_attached_evidence_refs_array_ck CHECK (jsonb_typeof(attached_evidence_refs) = 'array'::text),
    CONSTRAINT timeline_grid_projection_capture_state_check CHECK (capture_state = ANY (ARRAY['rough'::text, 'enriched'::text, 'reviewed'::text, 'superseded'::text])),
    CONSTRAINT timeline_grid_projection_host_refs_array_ck CHECK (jsonb_typeof(host_refs) = 'array'::text),
    CONSTRAINT timeline_grid_projection_identity_refs_array_ck CHECK (jsonb_typeof(identity_refs) = 'array'::text),
    CONSTRAINT timeline_grid_projection_tags_array_ck CHECK (jsonb_typeof(tags) = 'array'::text)
);
REVOKE ALL ON TABLE public.timeline_grid_projection FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.timeline_grid_projection TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.timeline_grid_projection TO cartulary_recovery;
REVOKE ALL ON TYPE public.timeline_grid_projection FROM PUBLIC;
CREATE INDEX timeline_grid_projection_incident_activity_sort_idx ON public.timeline_grid_projection USING btree (incident_id, activity_sort_ts, record_id);
CREATE INDEX timeline_grid_projection_record_id_scope_idx ON public.timeline_grid_projection (incident_id, record_id);
CREATE INDEX timeline_grid_projection_replacement_record_id_fk_idx ON public.timeline_grid_projection USING btree (replacement_record_id);
CREATE INDEX timeline_grid_projection_replacement_record_id_scope_idx ON public.timeline_grid_projection (incident_id, replacement_record_id);

-- ---- Graph projection ----

CREATE TABLE public.graph_projection_results (
    projection_result_id text NOT NULL,
    graph_view_id text NOT NULL,
    source_owner_id text NOT NULL,
    source_snapshot_id text NOT NULL,
    projection_schema_id text NOT NULL,
    projection_version text NOT NULL,
    normalized_configuration_sha256 text NOT NULL,
    normalized_source_sha256 text NOT NULL,
    canonical_output_sha256 text NOT NULL,
    vertex_count bigint NOT NULL,
    edge_count bigint NOT NULL,
    result_json bytea NOT NULL,
    published_at timestamp with time zone NOT NULL,
    CONSTRAINT graph_projection_results_pkey PRIMARY KEY (projection_result_id),
    CONSTRAINT graph_projection_results_binding_key UNIQUE (projection_result_id, graph_view_id, source_owner_id, source_snapshot_id, projection_schema_id, projection_version, normalized_configuration_sha256, normalized_source_sha256, canonical_output_sha256),
    CONSTRAINT graph_projection_results_counts_ck CHECK (vertex_count >= 0 AND vertex_count <= 100000 AND edge_count >= 0 AND edge_count <= 250000),
    CONSTRAINT graph_projection_results_id_ck CHECK (projection_result_id ~ '^gpres_[a-f0-9]{64}$'::text),
    CONSTRAINT graph_projection_results_identity_ck CHECK (char_length(graph_view_id) >= 1 AND char_length(graph_view_id) <= 255 AND char_length(source_owner_id) >= 1 AND char_length(source_owner_id) <= 255 AND char_length(source_snapshot_id) >= 1 AND char_length(source_snapshot_id) <= 255 AND projection_schema_id = 'graph_projection.v2'::text AND char_length(projection_version) >= 1 AND char_length(projection_version) <= 255 AND normalized_configuration_sha256 ~ '^[a-f0-9]{64}$'::text AND normalized_source_sha256 ~ '^[a-f0-9]{64}$'::text AND canonical_output_sha256 ~ '^[a-f0-9]{64}$'::text),
    CONSTRAINT graph_projection_results_json_ck CHECK (octet_length(result_json) >= 2)
);
REVOKE ALL ON TABLE public.graph_projection_results FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.graph_projection_results TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.graph_projection_results TO cartulary_recovery;
REVOKE ALL ON TYPE public.graph_projection_results FROM PUBLIC;
GRANT USAGE ON TYPE public.graph_projection_results TO cartulary_runtime, cartulary_recovery;
CREATE INDEX graph_projection_results_cleanup_candidate_idx ON public.graph_projection_results USING btree (source_owner_id, published_at, projection_result_id);

CREATE TABLE public.graph_projection_result_vertices (
    projection_result_id text NOT NULL,
    vertex_id text NOT NULL,
    vertex_kind text NOT NULL,
    sort_ordinal bigint NOT NULL,
    sort_key text NOT NULL,
    vertex_json bytea NOT NULL,
    CONSTRAINT graph_projection_result_vertices_pkey PRIMARY KEY (projection_result_id, vertex_id),
    CONSTRAINT graph_projection_result_vertices_result_ordinal_key UNIQUE (projection_result_id, sort_ordinal),
    CONSTRAINT graph_projection_result_vertices_result_id_fkey FOREIGN KEY (projection_result_id) REFERENCES public.graph_projection_results(projection_result_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT graph_projection_result_vertices_id_ck CHECK (vertex_id ~ '^vx_[a-f0-9]{64}$'::text),
    CONSTRAINT graph_projection_result_vertices_json_ck CHECK (octet_length(vertex_json) >= 2),
    CONSTRAINT graph_projection_result_vertices_kind_ck CHECK (char_length(vertex_kind) >= 1 AND char_length(vertex_kind) <= 255),
    CONSTRAINT graph_projection_result_vertices_ordinal_ck CHECK (sort_ordinal >= 0)
);
REVOKE ALL ON TABLE public.graph_projection_result_vertices FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.graph_projection_result_vertices TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.graph_projection_result_vertices TO cartulary_recovery;
REVOKE ALL ON TYPE public.graph_projection_result_vertices FROM PUBLIC;
GRANT USAGE ON TYPE public.graph_projection_result_vertices TO cartulary_runtime, cartulary_recovery;
CREATE INDEX graph_projection_result_vertices_order_idx ON public.graph_projection_result_vertices USING btree (projection_result_id, sort_key, vertex_id);

CREATE TABLE public.graph_projection_result_edges (
    projection_result_id text NOT NULL,
    edge_id text NOT NULL,
    edge_kind text NOT NULL,
    src_vertex_id text NOT NULL,
    dst_vertex_id text NOT NULL,
    direction text NOT NULL,
    sort_ordinal bigint NOT NULL,
    sort_key text NOT NULL,
    edge_json bytea NOT NULL,
    CONSTRAINT graph_projection_result_edges_pkey PRIMARY KEY (projection_result_id, edge_id),
    CONSTRAINT graph_projection_result_edges_result_ordinal_key UNIQUE (projection_result_id, sort_ordinal),
    CONSTRAINT graph_projection_result_edges_dst_vertex_fkey FOREIGN KEY (projection_result_id, dst_vertex_id) REFERENCES public.graph_projection_result_vertices(projection_result_id, vertex_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT graph_projection_result_edges_result_id_fkey FOREIGN KEY (projection_result_id) REFERENCES public.graph_projection_results(projection_result_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT graph_projection_result_edges_src_vertex_fkey FOREIGN KEY (projection_result_id, src_vertex_id) REFERENCES public.graph_projection_result_vertices(projection_result_id, vertex_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT graph_projection_result_edges_direction_ck CHECK (direction = ANY (ARRAY['directed'::text, 'undirected'::text, 'bidirectional'::text])),
    CONSTRAINT graph_projection_result_edges_id_ck CHECK (edge_id ~ '^ed_[a-f0-9]{64}$'::text),
    CONSTRAINT graph_projection_result_edges_json_ck CHECK (octet_length(edge_json) >= 2),
    CONSTRAINT graph_projection_result_edges_kind_ck CHECK (char_length(edge_kind) >= 1 AND char_length(edge_kind) <= 255),
    CONSTRAINT graph_projection_result_edges_ordinal_ck CHECK (sort_ordinal >= 0)
);
REVOKE ALL ON TABLE public.graph_projection_result_edges FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.graph_projection_result_edges TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.graph_projection_result_edges TO cartulary_recovery;
REVOKE ALL ON TYPE public.graph_projection_result_edges FROM PUBLIC;
GRANT USAGE ON TYPE public.graph_projection_result_edges TO cartulary_runtime, cartulary_recovery;
CREATE INDEX graph_projection_result_edges_dst_traversal_idx ON public.graph_projection_result_edges USING btree (projection_result_id, dst_vertex_id, sort_ordinal, edge_id);
CREATE INDEX graph_projection_result_edges_order_idx ON public.graph_projection_result_edges USING btree (projection_result_id, sort_key, edge_id);
CREATE INDEX graph_projection_result_edges_src_traversal_idx ON public.graph_projection_result_edges USING btree (projection_result_id, src_vertex_id, sort_ordinal, edge_id);

-- +goose StatementBegin
CREATE FUNCTION public.graph_projection_reject_immutable_result_update()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$
BEGIN
    RAISE EXCEPTION 'Graph Projection v2 result rows are immutable'
        USING ERRCODE = '23514';
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.graph_projection_reject_immutable_result_update() FROM PUBLIC;

CREATE TRIGGER graph_projection_result_edges_immutable_update BEFORE UPDATE ON public.graph_projection_result_edges FOR EACH ROW EXECUTE FUNCTION public.graph_projection_reject_immutable_result_update();

CREATE TRIGGER graph_projection_result_vertices_immutable_update BEFORE UPDATE ON public.graph_projection_result_vertices FOR EACH ROW EXECUTE FUNCTION public.graph_projection_reject_immutable_result_update();

CREATE TRIGGER graph_projection_results_immutable_update BEFORE UPDATE ON public.graph_projection_results FOR EACH ROW EXECUTE FUNCTION public.graph_projection_reject_immutable_result_update();

-- ==========================================================================
-- 9. Reporting and decks
-- ==========================================================================

-- ---- Reporting ----

CREATE TABLE public.reporting_imported_artifact_files (
    incident_id uuid NOT NULL,
    bundle_path text NOT NULL,
    operation_id uuid NOT NULL,
    size_bytes bigint NOT NULL,
    sha256 text NOT NULL,
    CONSTRAINT reporting_imported_artifact_files_pk PRIMARY KEY (incident_id, bundle_path),
    CONSTRAINT reporting_imported_artifact_incident_fk FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON UPDATE RESTRICT ON DELETE CASCADE,
    CONSTRAINT reporting_imported_artifact_operation_fk FOREIGN KEY (operation_id) REFERENCES public.jobs(job_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT reporting_imported_artifact_path_ck CHECK (bundle_path ~~ 'ext/snapshots/%'::text AND octet_length(bundle_path) <= 640 AND bundle_path !~ '(^/|(^|/)\.\.?(/|$)|//)'::text AND POSITION((chr(92)) IN (bundle_path)) = 0),
    CONSTRAINT reporting_imported_artifact_sha256_ck CHECK (sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT reporting_imported_artifact_size_ck CHECK (size_bytes >= 0)
);
REVOKE ALL ON TABLE public.reporting_imported_artifact_files FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reporting_imported_artifact_files TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reporting_imported_artifact_files TO cartulary_recovery;
REVOKE ALL ON TYPE public.reporting_imported_artifact_files FROM PUBLIC;
GRANT USAGE ON TYPE public.reporting_imported_artifact_files TO cartulary_runtime, cartulary_recovery;
CREATE INDEX reporting_imported_artifact_files_operation_id_fk_idx ON public.reporting_imported_artifact_files USING btree (operation_id);

CREATE TABLE public.reporting_imported_artifact_chunks (
    incident_id uuid NOT NULL,
    bundle_path text NOT NULL,
    chunk_ordinal bigint NOT NULL,
    content bytea NOT NULL,
    CONSTRAINT reporting_imported_artifact_chunks_pk PRIMARY KEY (incident_id, bundle_path, chunk_ordinal),
    CONSTRAINT reporting_imported_artifact_chunks_file_fk FOREIGN KEY (incident_id, bundle_path) REFERENCES public.reporting_imported_artifact_files(incident_id, bundle_path) ON UPDATE RESTRICT ON DELETE CASCADE,
    CONSTRAINT reporting_imported_artifact_chunks_ordinal_ck CHECK (chunk_ordinal >= 0),
    CONSTRAINT reporting_imported_artifact_chunks_bytes_ck CHECK (octet_length(content) BETWEEN 1 AND 65536)
);
ALTER TABLE public.reporting_imported_artifact_chunks ALTER COLUMN content SET STORAGE EXTERNAL;
REVOKE ALL ON TABLE public.reporting_imported_artifact_chunks FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reporting_imported_artifact_chunks TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reporting_imported_artifact_chunks TO cartulary_recovery;
REVOKE ALL ON TYPE public.reporting_imported_artifact_chunks FROM PUBLIC;

-- A release v5 Job keeps a v2 recipe. A recipe that a release v4 Job retained has
-- its v1 form.
CREATE TABLE public.reporting_job_payloads (
    job_id uuid NOT NULL,
    job_kind text NOT NULL,
    incident_id uuid NOT NULL,
    actor_user_id uuid NOT NULL,
    request_json jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    admitted_profile_sha256 text,
    admitted_graph_sources_sha256 text,
    admitted_template_manifest_sha256 text,
    snapshot_admission_json jsonb,
    snapshot_admission_sha256 text,
    render_admission_sha256 text,
    render_preparation_json jsonb,
    render_preparation_sha256 text,
    CONSTRAINT reporting_job_payloads_pkey PRIMARY KEY (job_id),
    CONSTRAINT reporting_job_payloads_actor_user_id_fkey FOREIGN KEY (actor_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT reporting_job_payloads_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT reporting_job_payloads_job_id_fkey FOREIGN KEY (incident_id, job_id) REFERENCES public.jobs(incident_id, job_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT reporting_graph_input_v2_ck CHECK (
        (job_kind = 'snapshot_create' AND admitted_graph_sources_sha256 IS NULL
         OR job_kind <> 'snapshot_create'
            AND admitted_graph_sources_sha256 ~ '^[0-9a-f]{64}$'
            AND request_json->'graph_sources'->>'schema_id' = 'cartulary.reporting_graph_input.v2'
            AND jsonb_typeof(request_json->'graph_sources'->'results') = 'array') IS TRUE
    ),
    CONSTRAINT reporting_snapshot_admission_v1_ck CHECK (job_kind = 'snapshot_create'::text AND (jsonb_typeof(snapshot_admission_json) = 'object'::text AND (snapshot_admission_json ->> 'schema_id'::text) = 'cartulary.reporting_snapshot_admission.v1'::text AND snapshot_admission_sha256 ~ '^[a-f0-9]{64}$'::text AND (request_json IS NULL OR jsonb_typeof(request_json) = 'object'::text)) IS TRUE OR job_kind <> 'snapshot_create'::text AND request_json IS NOT NULL AND snapshot_admission_json IS NULL AND snapshot_admission_sha256 IS NULL),
    CONSTRAINT reporting_template_manifest_admission_v1_ck CHECK (job_kind = 'snapshot_create'::text AND admitted_template_manifest_sha256 IS NULL OR job_kind <> 'snapshot_create'::text AND (admitted_template_manifest_sha256 ~ '^[0-9a-f]{64}$'::text) IS TRUE),
    CONSTRAINT reporting_job_payloads_job_kind_check CHECK (job_kind = ANY (ARRAY['snapshot_create'::text, 'release_create'::text])),
    CONSTRAINT reporting_render_recipe_v2_ck CHECK (job_kind = 'snapshot_create'::text AND admitted_profile_sha256 IS NULL AND render_admission_sha256 IS NULL AND render_preparation_json IS NULL AND render_preparation_sha256 IS NULL OR job_kind = 'release_create'::text AND ((request_json ->> 'preparation_algorithm'::text) = 'materialize_retained_reporting_render_v1'::text AND render_admission_sha256 ~ '^[a-f0-9]{64}$'::text AND (request_json ->> 'source_capture_sha256'::text) ~ '^[a-f0-9]{64}$'::text AND (request_json ->> 'authored_redaction_profile_sha256'::text) = admitted_profile_sha256 AND admitted_profile_sha256 ~ '^[a-f0-9]{64}$'::text AND ((request_json -> 'authored_redaction_profile'::text) -> 'allowed_release_scopes'::text) ? (request_json ->> 'release_scope'::text) AND ((request_json ->> 'release_scope'::text) <> 'external_release'::text OR ((request_json -> 'authored_redaction_profile'::text) ->> 'profile_status'::text) = 'adopted_current'::text) AND ((request_json -> 'template_contract'::text) ->> 'schema_id'::text) = 'cartulary.reporting_template_pack_manifest.v3'::text AND (request_json ->> 'template_sha256'::text) = admitted_template_manifest_sha256 AND (request_json ->> 'graph_sources_sha256'::text) = admitted_graph_sources_sha256 AND NOT request_json ?| ARRAY['export_model'::text, 'redaction_profile'::text, 'source_facts'::text] AND jsonb_typeof((request_json -> 'identity'::text) -> 'release_id'::text) = 'string'::text AND ((request_json ->> 'schema_id'::text) = 'cartulary.reporting_render_admission.v2'::text AND ((request_json -> 'authored_redaction_profile'::text) ->> 'schema_id'::text) = 'cartulary.redaction_profile.v4'::text AND ((request_json -> 'authored_redaction_profile'::text) ->> 'version'::text) = '6'::text AND NOT (request_json -> 'identity'::text) ? 'preview_attempt_id'::text AND NOT request_json ?| ARRAY['composition_json'::text, 'composition_id'::text, 'composition_version'::text, 'composition_sha256'::text, 'expected_materialized_profile_sha256'::text] OR (request_json ->> 'schema_id'::text) = 'cartulary.reporting_render_admission.v1'::text AND ((request_json -> 'authored_redaction_profile'::text) ->> 'schema_id'::text) = 'cartulary.redaction_profile.v3'::text AND ((request_json -> 'authored_redaction_profile'::text) ->> 'version'::text) = '5'::text AND ((request_json -> 'identity'::text) -> 'preview_attempt_id'::text) = 'null'::jsonb) AND (render_preparation_json IS NULL AND render_preparation_sha256 IS NULL OR (render_preparation_sha256 ~ '^[a-f0-9]{64}$'::text AND (render_preparation_json ->> 'schema_id'::text) = 'cartulary.reporting_render_preparation.v1'::text AND (render_preparation_json ->> 'admission_sha256'::text) = render_admission_sha256 AND (render_preparation_json ->> 'source_capture_sha256'::text) = (request_json ->> 'source_capture_sha256'::text) AND (render_preparation_json ->> 'export_model_sha256'::text) ~ '^[a-f0-9]{64}$'::text AND (render_preparation_json ->> 'source_facts_sha256'::text) ~ '^[a-f0-9]{64}$'::text AND (render_preparation_json ->> 'redaction_profile_sha256'::text) ~ '^[a-f0-9]{64}$'::text) IS TRUE)) IS TRUE)
);
REVOKE ALL ON TABLE public.reporting_job_payloads FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.reporting_job_payloads TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reporting_job_payloads TO cartulary_recovery;
REVOKE ALL ON TYPE public.reporting_job_payloads FROM PUBLIC;
CREATE INDEX reporting_job_payloads_actor_user_id_fk_idx ON public.reporting_job_payloads USING btree (actor_user_id);
CREATE INDEX reporting_job_payloads_incident_lookup_idx ON public.reporting_job_payloads USING btree (incident_id, created_at DESC, job_id);
CREATE INDEX reporting_job_payloads_job_id_scope_idx ON public.reporting_job_payloads (incident_id, job_id);

CREATE TABLE public.reporting_render_failure_records (
    job_id uuid NOT NULL,
    record_json bytea NOT NULL,
    record_sha256 text NOT NULL,
    CONSTRAINT reporting_render_failure_records_pkey PRIMARY KEY (job_id),
    CONSTRAINT reporting_render_failure_records_job_fk FOREIGN KEY (job_id) REFERENCES public.jobs(job_id) ON DELETE RESTRICT ON UPDATE NO ACTION,
    CONSTRAINT reporting_render_failure_records_bytes_ck CHECK (octet_length(record_json) BETWEEN 1 AND 2097152),
    CONSTRAINT reporting_render_failure_records_digest_ck CHECK (record_sha256 ~ '^[0-9a-f]{64}$'::text)
);
REVOKE ALL ON TABLE public.reporting_render_failure_records FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.reporting_render_failure_records TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reporting_render_failure_records TO cartulary_recovery;
REVOKE ALL ON TYPE public.reporting_render_failure_records FROM PUBLIC;
GRANT USAGE ON TYPE public.reporting_render_failure_records TO cartulary_runtime, cartulary_recovery;

CREATE TABLE public.reporting_snapshots (
    snapshot_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    created_by_user_id uuid NOT NULL,
    client_txn_id text NOT NULL,
    snapshot_at timestamp with time zone NOT NULL,
    source_change_set_high_watermark text NOT NULL,
    source_boundary_json jsonb NOT NULL,
    derivation_version text NOT NULL,
    source_capture_sha256 text NOT NULL,
    create_job_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT reporting_snapshots_pkey PRIMARY KEY (snapshot_id),
    CONSTRAINT reporting_snapshots_incident_identity_key UNIQUE (incident_id, snapshot_id),
    CONSTRAINT reporting_snapshots_create_job_id_fkey FOREIGN KEY (incident_id, create_job_id) REFERENCES public.jobs(incident_id, job_id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT reporting_snapshots_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT reporting_snapshots_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT reporting_snapshot_capture_v1_ck CHECK (source_capture_sha256 ~ '^[a-f0-9]{64}$'::text),
    CONSTRAINT reporting_snapshots_source_boundary_json_check CHECK (jsonb_typeof(source_boundary_json) = 'object'::text),
    CONSTRAINT reporting_snapshots_source_boundary_json_ck CHECK (jsonb_typeof(source_boundary_json) = 'object'::text)
);
REVOKE ALL ON TABLE public.reporting_snapshots FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.reporting_snapshots TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reporting_snapshots TO cartulary_recovery;
REVOKE ALL ON TYPE public.reporting_snapshots FROM PUBLIC;
CREATE INDEX reporting_snapshots_create_job_id_fk_idx ON public.reporting_snapshots USING btree (create_job_id);
CREATE INDEX reporting_snapshots_create_job_id_scope_idx ON public.reporting_snapshots (incident_id, create_job_id);
CREATE INDEX reporting_snapshots_created_by_lookup_idx ON public.reporting_snapshots USING btree (created_by_user_id, created_at DESC, snapshot_id);
CREATE INDEX reporting_snapshots_incident_lookup_idx ON public.reporting_snapshots USING btree (incident_id, created_at DESC, snapshot_id);

-- A release writes redaction manifest v6. A release recorded before Reporting
-- REQ-RPT-039b has manifest v5.
CREATE TABLE public.reporting_releases (
    release_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    snapshot_id uuid NOT NULL,
    created_by_user_id uuid NOT NULL,
    client_txn_id text NOT NULL,
    release_scope text NOT NULL,
    release_state text NOT NULL,
    snapshot_at timestamp with time zone NOT NULL,
    source_change_set_high_watermark text NOT NULL,
    derivation_version text NOT NULL,
    export_model_sha256 text NOT NULL,
    template_id text NOT NULL,
    template_version text NOT NULL,
    redaction_profile_id text NOT NULL,
    redaction_profile_version text NOT NULL,
    redaction_profile_sha256 text NOT NULL,
    output_kind text NOT NULL,
    output_media_type text,
    output_sha256 text,
    redaction_manifest_sha256 text,
    redaction_manifest_json jsonb,
    create_job_id uuid NOT NULL,
    render_failed_reason_code text,
    approved_at timestamp with time zone,
    published_at timestamp with time zone,
    invalidated_at timestamp with time zone,
    invalidation_reason text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    recipient_partition_refs jsonb DEFAULT '[]'::jsonb NOT NULL,
    output_options jsonb DEFAULT '{}'::jsonb NOT NULL,
    graph_projection_refs jsonb DEFAULT '[]'::jsonb NOT NULL,
    render_admitted_at timestamp with time zone NOT NULL,
    CONSTRAINT reporting_releases_pkey PRIMARY KEY (release_id),
    CONSTRAINT reporting_releases_create_job_id_fkey FOREIGN KEY (incident_id, create_job_id) REFERENCES public.jobs(incident_id, job_id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT reporting_releases_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT reporting_releases_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT reporting_releases_snapshot_id_fkey FOREIGN KEY (incident_id, snapshot_id) REFERENCES public.reporting_snapshots(incident_id, snapshot_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT reporting_releases_graph_projection_refs_ck CHECK (jsonb_typeof(graph_projection_refs) = 'array'::text),
    CONSTRAINT reporting_releases_output_kind_check CHECK (output_kind = ANY (ARRAY['slidev'::text, 'mermaid'::text])),
    CONSTRAINT reporting_releases_output_options_ck CHECK (jsonb_typeof(output_options) = 'object'::text),
    CONSTRAINT reporting_releases_recipient_partition_refs_ck CHECK (jsonb_typeof(recipient_partition_refs) = 'array'::text AND (release_scope = 'external_release'::text OR recipient_partition_refs = '[]'::jsonb)),
    CONSTRAINT reporting_releases_release_scope_check CHECK (release_scope = ANY (ARRAY['internal_draft'::text, 'internal_review'::text, 'external_release'::text])),
    CONSTRAINT reporting_releases_release_state_check CHECK (release_state = ANY (ARRAY['pending_approval'::text, 'approved'::text, 'published'::text, 'invalidated'::text, 'render_failed'::text])),
    CONSTRAINT reporting_redaction_manifest_v6_ck CHECK (redaction_manifest_json IS NULL OR ((redaction_manifest_json ->> 'schema_id'::text) = ANY (ARRAY['cartulary.redaction_manifest.v6'::text, 'cartulary.redaction_manifest.v5'::text]) AND jsonb_typeof(redaction_manifest_json -> 'container_decisions'::text) = 'array'::text) IS TRUE)
);
REVOKE ALL ON TABLE public.reporting_releases FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.reporting_releases TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reporting_releases TO cartulary_recovery;
REVOKE ALL ON TYPE public.reporting_releases FROM PUBLIC;
CREATE INDEX reporting_releases_create_job_id_fk_idx ON public.reporting_releases USING btree (create_job_id);
CREATE INDEX reporting_releases_create_job_id_scope_idx ON public.reporting_releases (incident_id, create_job_id);
CREATE INDEX reporting_releases_created_by_lookup_idx ON public.reporting_releases USING btree (created_by_user_id, created_at DESC, release_id);
CREATE INDEX reporting_releases_incident_lookup_idx ON public.reporting_releases USING btree (incident_id, created_at DESC, release_id);
CREATE INDEX reporting_releases_snapshot_id_scope_idx ON public.reporting_releases (incident_id, snapshot_id);
CREATE INDEX reporting_releases_snapshot_lookup_idx ON public.reporting_releases USING btree (snapshot_id, created_at DESC, release_id);

CREATE TABLE public.reporting_release_approvals (
    approval_id uuid DEFAULT gen_random_uuid() NOT NULL,
    release_id uuid NOT NULL,
    actor_user_id uuid NOT NULL,
    approval_role text NOT NULL,
    reason text,
    approval_tuple_json jsonb NOT NULL,
    redaction_profile_sha256 text NOT NULL,
    output_sha256 text NOT NULL,
    redaction_manifest_sha256 text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT reporting_release_approvals_pkey PRIMARY KEY (approval_id),
    CONSTRAINT reporting_release_approvals_release_id_actor_user_id_approv_key UNIQUE (release_id, actor_user_id, approval_role),
    CONSTRAINT reporting_release_approvals_actor_user_id_fkey FOREIGN KEY (actor_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT reporting_release_approvals_release_id_fkey FOREIGN KEY (release_id) REFERENCES public.reporting_releases(release_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT reporting_release_approvals_approval_role_check CHECK (approval_role = ANY (ARRAY['reviewer'::text, 'admin'::text]))
);
REVOKE ALL ON TABLE public.reporting_release_approvals FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.reporting_release_approvals TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reporting_release_approvals TO cartulary_recovery;
REVOKE ALL ON TYPE public.reporting_release_approvals FROM PUBLIC;
CREATE INDEX reporting_release_approvals_actor_user_id_fk_idx ON public.reporting_release_approvals USING btree (actor_user_id);
CREATE INDEX reporting_release_approvals_release_lookup_idx ON public.reporting_release_approvals USING btree (release_id, approval_role, created_at, approval_id);

-- A release writes bundle manifest v4, which names its release. A release recorded
-- before Reporting REQ-RPT-039b has manifest v3.
CREATE TABLE public.reporting_render_bundles (
    release_id uuid NOT NULL,
    bundle_manifest_sha256 text NOT NULL,
    bundle_manifest_json jsonb NOT NULL,
    primary_bundle_path text NOT NULL,
    primary_media_type text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT reporting_render_bundles_pkey PRIMARY KEY (release_id),
    CONSTRAINT reporting_render_bundles_release_id_fkey FOREIGN KEY (release_id) REFERENCES public.reporting_releases(release_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT reporting_render_bundles_bundle_manifest_sha256_check CHECK (bundle_manifest_sha256 ~ '^[a-f0-9]{64}$'::text),
    CONSTRAINT reporting_render_bundles_primary_bundle_path_check CHECK (primary_bundle_path <> ''::text),
    CONSTRAINT reporting_render_bundles_primary_media_type_check CHECK (primary_media_type <> ''::text),
    CONSTRAINT reporting_structured_redaction_v1_ck CHECK (((bundle_manifest_json ->> 'renderer_version'::text) = '21'::text) IS TRUE),
    CONSTRAINT reporting_bundle_model_identity_v4_ck CHECK ((jsonb_typeof(bundle_manifest_json) = 'object'::text AND ((bundle_manifest_json ->> 'schema_id'::text) = 'cartulary.render_bundle_manifest.v4'::text AND (bundle_manifest_json ->> 'manifest_version'::text) = '4'::text AND jsonb_typeof(bundle_manifest_json -> 'release_id'::text) = 'string'::text AND NOT bundle_manifest_json ? 'preview_attempt_id'::text OR (bundle_manifest_json ->> 'schema_id'::text) = 'cartulary.render_bundle_manifest.v3'::text AND (bundle_manifest_json ->> 'manifest_version'::text) = '3'::text) AND (bundle_manifest_json ->> 'admitted_export_model_sha256'::text) ~ '^[0-9a-f]{64}$'::text AND (bundle_manifest_json ->> 'export_model_sha256'::text) ~ '^[0-9a-f]{64}$'::text AND jsonb_typeof(bundle_manifest_json -> 'reference_packs'::text) = 'object'::text AND ((bundle_manifest_json -> 'reference_packs'::text) ->> 'pack_set_id'::text) ~ '^rpset_[0-9a-f]{64}$'::text AND ((bundle_manifest_json -> 'reference_packs'::text) ->> 'pack_set_sha256'::text) ~ '^[0-9a-f]{64}$'::text AND jsonb_typeof((bundle_manifest_json -> 'reference_packs'::text) -> 'provenance'::text) = 'array'::text AND ((bundle_manifest_json -> 'reference_packs'::text) ->> 'pack_set_id'::text) = ('rpset_'::text || ((bundle_manifest_json -> 'reference_packs'::text) ->> 'pack_set_sha256'::text)) AND (bundle_manifest_json -> 'reference_packs'::text) ?& ARRAY['pack_set_id'::text, 'pack_set_sha256'::text, 'provenance'::text]) IS TRUE)
);
REVOKE ALL ON TABLE public.reporting_render_bundles FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.reporting_render_bundles TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reporting_render_bundles TO cartulary_recovery;
REVOKE ALL ON TYPE public.reporting_render_bundles FROM PUBLIC;

CREATE TABLE public.reporting_release_reveal_maps (
    release_id uuid NOT NULL,
    reveal_map_sha256 text NOT NULL,
    canonical_bytes bytea NOT NULL,
    created_at timestamp with time zone NOT NULL,
    CONSTRAINT reporting_release_reveal_maps_pk PRIMARY KEY (release_id),
    CONSTRAINT reporting_release_reveal_maps_parent_fk FOREIGN KEY (release_id) REFERENCES public.reporting_render_bundles(release_id) ON UPDATE RESTRICT ON DELETE CASCADE,
    CONSTRAINT reporting_release_reveal_maps_bytes_ck CHECK (octet_length(canonical_bytes) > 0),
    CONSTRAINT reporting_release_reveal_maps_digest_ck CHECK (reveal_map_sha256 ~ '^[a-f0-9]{64}$'::text)
);
REVOKE ALL ON TABLE public.reporting_release_reveal_maps FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reporting_release_reveal_maps TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reporting_release_reveal_maps TO cartulary_recovery;
REVOKE ALL ON TYPE public.reporting_release_reveal_maps FROM PUBLIC;
GRANT USAGE ON TYPE public.reporting_release_reveal_maps TO cartulary_runtime, cartulary_recovery;

CREATE TABLE public.reporting_render_bundle_files (
    release_id uuid NOT NULL,
    bundle_path text NOT NULL,
    role text NOT NULL,
    media_type text NOT NULL,
    file_sha256 text NOT NULL,
    size_bytes bigint NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT reporting_render_bundle_files_pkey PRIMARY KEY (release_id, bundle_path),
    CONSTRAINT reporting_render_bundle_files_release_id_fkey FOREIGN KEY (release_id) REFERENCES public.reporting_render_bundles(release_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT reporting_bundle_public_members_ck CHECK (role <> 'sensitive_reveal_map'::text AND bundle_path !~~ 'internal/%'::text AND media_type <> 'application/vnd.cartulary.reporting-reveal-map+json'::text),
    CONSTRAINT reporting_render_bundle_files_bundle_path_check CHECK (bundle_path <> ''::text AND bundle_path !~ '(^/|(^|/)\.\.?(/|$))'::text),
    CONSTRAINT reporting_render_bundle_files_file_sha256_check CHECK (file_sha256 ~ '^[a-f0-9]{64}$'::text),
    CONSTRAINT reporting_render_bundle_files_media_type_check CHECK (media_type <> ''::text),
    CONSTRAINT reporting_render_bundle_files_role_check CHECK (role <> ''::text),
    CONSTRAINT reporting_render_bundle_files_size_bytes_check CHECK (size_bytes >= 0)
);
REVOKE ALL ON TABLE public.reporting_render_bundle_files FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.reporting_render_bundle_files TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reporting_render_bundle_files TO cartulary_recovery;
REVOKE ALL ON TYPE public.reporting_render_bundle_files FROM PUBLIC;
CREATE INDEX reporting_render_bundle_files_release_idx ON public.reporting_render_bundle_files USING btree (release_id, role, bundle_path);

-- The bytes of a release file are 64 KiB chunks, so a download reads one chunk at
-- a time. Chunk n holds bytes [65536*n, 65536*(n+1)). An empty file has no chunk.
CREATE TABLE public.reporting_render_bundle_file_chunks (
    release_id uuid NOT NULL,
    bundle_path text NOT NULL,
    chunk_ordinal bigint NOT NULL,
    content bytea NOT NULL,
    CONSTRAINT reporting_render_bundle_file_chunks_pkey PRIMARY KEY (release_id, bundle_path, chunk_ordinal),
    CONSTRAINT reporting_render_bundle_file_chunks_file_fk FOREIGN KEY (release_id, bundle_path) REFERENCES public.reporting_render_bundle_files(release_id, bundle_path) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT reporting_render_bundle_file_chunks_ordinal_ck CHECK (chunk_ordinal >= 0),
    CONSTRAINT reporting_render_bundle_file_chunks_bytes_ck CHECK (octet_length(content) BETWEEN 1 AND 65536)
);
ALTER TABLE public.reporting_render_bundle_file_chunks ALTER COLUMN content SET STORAGE EXTERNAL;
REVOKE ALL ON TABLE public.reporting_render_bundle_file_chunks FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reporting_render_bundle_file_chunks TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reporting_render_bundle_file_chunks TO cartulary_recovery;
REVOKE ALL ON TYPE public.reporting_render_bundle_file_chunks FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.reporting_reject_imported_artifact_update()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$ BEGIN
    RAISE EXCEPTION 'reporting imported artifacts are immutable' USING ERRCODE='55000';
END $$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.reporting_reject_imported_artifact_update() FROM PUBLIC;

CREATE TRIGGER reporting_imported_artifact_chunks_immutable BEFORE UPDATE ON public.reporting_imported_artifact_chunks FOR EACH ROW EXECUTE FUNCTION public.reporting_reject_imported_artifact_update();

CREATE TRIGGER reporting_imported_artifacts_immutable BEFORE UPDATE ON public.reporting_imported_artifact_files FOR EACH ROW EXECUTE FUNCTION public.reporting_reject_imported_artifact_update();

-- ---- Decks ----

-- A deck is its title and its document, stored as the canonical bytes that its
-- digest covers. The runtime retires a deck and never deletes the row.
CREATE TABLE public.report_compositions (
    composition_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    created_by_user_id uuid NOT NULL,
    draft_version bigint DEFAULT 1 NOT NULL,
    retired_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    title text NOT NULL,
    document_bytes bytea NOT NULL,
    document_sha256 text NOT NULL,
    updated_by_user_id uuid NOT NULL,
    CONSTRAINT report_compositions_pkey PRIMARY KEY (composition_id),
    CONSTRAINT report_compositions_incident_identity_key UNIQUE (incident_id, composition_id),
    CONSTRAINT report_compositions_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT report_compositions_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT report_compositions_updated_by_user_id_fkey FOREIGN KEY (updated_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT report_compositions_draft_version_check CHECK (draft_version > 0),
    CONSTRAINT report_compositions_title_ck CHECK (char_length(title) <= 200),
    CONSTRAINT report_compositions_document_bytes_ck CHECK (octet_length(document_bytes) > 0 AND octet_length(document_bytes) <= 4194304),
    CONSTRAINT report_compositions_document_sha256_ck CHECK (document_sha256 ~ '^[a-f0-9]{64}$'::text),
    CONSTRAINT report_compositions_document_digest_ck CHECK (document_sha256 = encode(sha256(document_bytes), 'hex'::text))
);
REVOKE ALL ON TABLE public.report_compositions FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON TABLE public.report_compositions TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.report_compositions TO cartulary_recovery;
REVOKE ALL ON TYPE public.report_compositions FROM PUBLIC;
CREATE INDEX report_compositions_created_by_lookup_idx ON public.report_compositions USING btree (created_by_user_id, created_at DESC, composition_id);
CREATE INDEX report_compositions_updated_by_user_id_fk_idx ON public.report_compositions USING btree (updated_by_user_id);
-- The list has active decks first, then the latest change, then the ID.
CREATE INDEX report_compositions_list_order_idx ON public.report_compositions USING btree (incident_id, (retired_at IS NOT NULL), updated_at DESC, composition_id);

-- Starting an export freezes the document of the deck beside the Job (REQ-RC-130).
-- The row leaves when the Job ends.
CREATE TABLE public.report_composition_export_jobs (
    job_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    composition_id uuid NOT NULL,
    export_id uuid NOT NULL,
    draft_version bigint NOT NULL,
    pages text NOT NULL,
    document_bytes bytea NOT NULL,
    document_sha256 text NOT NULL,
    CONSTRAINT report_composition_export_jobs_pkey PRIMARY KEY (job_id),
    CONSTRAINT report_composition_export_jobs_export_id_key UNIQUE (export_id),
    CONSTRAINT report_composition_export_jobs_job_fk FOREIGN KEY (incident_id, job_id) REFERENCES public.jobs(incident_id, job_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT report_composition_export_jobs_composition_fk FOREIGN KEY (incident_id, composition_id) REFERENCES public.report_compositions(incident_id, composition_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT report_composition_export_jobs_draft_version_ck CHECK (draft_version > 0),
    CONSTRAINT report_composition_export_jobs_pages_ck CHECK (pages = ANY (ARRAY['slides'::text, 'steps'::text])),
    CONSTRAINT report_composition_export_jobs_document_bytes_ck CHECK (octet_length(document_bytes) > 0 AND octet_length(document_bytes) <= 4194304),
    CONSTRAINT report_composition_export_jobs_document_sha256_ck CHECK (document_sha256 ~ '^[a-f0-9]{64}$'::text)
);
ALTER TABLE public.report_composition_export_jobs ALTER COLUMN document_bytes SET STORAGE EXTERNAL;
REVOKE ALL ON TABLE public.report_composition_export_jobs FROM PUBLIC;
GRANT SELECT, INSERT, DELETE ON TABLE public.report_composition_export_jobs TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.report_composition_export_jobs TO cartulary_recovery;
REVOKE ALL ON TYPE public.report_composition_export_jobs FROM PUBLIC;
CREATE INDEX report_composition_export_jobs_job_scope_idx ON public.report_composition_export_jobs USING btree (incident_id, job_id);
CREATE INDEX report_composition_export_jobs_composition_fk_idx ON public.report_composition_export_jobs USING btree (incident_id, composition_id);

-- An export is one PDF of a deck, kept with the exact document it was made from
-- (REQ-RC-135 and REQ-RC-136).
CREATE TABLE public.report_composition_exports (
    export_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    composition_id uuid NOT NULL,
    draft_version bigint NOT NULL,
    pages text NOT NULL,
    document_bytes bytea NOT NULL,
    document_sha256 text NOT NULL,
    page_count integer NOT NULL,
    byte_size bigint NOT NULL,
    pdf_sha256 text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    created_by_user_id uuid NOT NULL,
    CONSTRAINT report_composition_exports_pkey PRIMARY KEY (export_id),
    CONSTRAINT report_composition_exports_composition_fk FOREIGN KEY (incident_id, composition_id) REFERENCES public.report_compositions(incident_id, composition_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT report_composition_exports_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT report_composition_exports_draft_version_ck CHECK (draft_version > 0),
    CONSTRAINT report_composition_exports_pages_ck CHECK (pages = ANY (ARRAY['slides'::text, 'steps'::text])),
    CONSTRAINT report_composition_exports_document_bytes_ck CHECK (octet_length(document_bytes) > 0 AND octet_length(document_bytes) <= 4194304),
    CONSTRAINT report_composition_exports_document_sha256_ck CHECK (document_sha256 ~ '^[a-f0-9]{64}$'::text),
    CONSTRAINT report_composition_exports_page_count_ck CHECK (page_count > 0),
    CONSTRAINT report_composition_exports_byte_size_ck CHECK (byte_size > 0 AND byte_size <= 262144000),
    CONSTRAINT report_composition_exports_pdf_sha256_ck CHECK (pdf_sha256 ~ '^[a-f0-9]{64}$'::text)
);
ALTER TABLE public.report_composition_exports ALTER COLUMN document_bytes SET STORAGE EXTERNAL;
REVOKE ALL ON TABLE public.report_composition_exports FROM PUBLIC;
GRANT SELECT, INSERT, DELETE ON TABLE public.report_composition_exports TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.report_composition_exports TO cartulary_recovery;
REVOKE ALL ON TYPE public.report_composition_exports FROM PUBLIC;
CREATE INDEX report_composition_exports_list_order_idx ON public.report_composition_exports USING btree (incident_id, composition_id, created_at DESC, export_id);
CREATE INDEX report_composition_exports_created_by_user_id_fk_idx ON public.report_composition_exports USING btree (created_by_user_id);

-- The bytes of a PDF are 64 KiB chunks, as for release files.
CREATE TABLE public.report_composition_export_chunks (
    export_id uuid NOT NULL,
    chunk_ordinal bigint NOT NULL,
    content bytea NOT NULL,
    CONSTRAINT report_composition_export_chunks_pkey PRIMARY KEY (export_id, chunk_ordinal),
    CONSTRAINT report_composition_export_chunks_export_fk FOREIGN KEY (export_id) REFERENCES public.report_composition_exports(export_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT report_composition_export_chunks_ordinal_ck CHECK (chunk_ordinal >= 0),
    CONSTRAINT report_composition_export_chunks_bytes_ck CHECK (octet_length(content) BETWEEN 1 AND 65536)
);
ALTER TABLE public.report_composition_export_chunks ALTER COLUMN content SET STORAGE EXTERNAL;
REVOKE ALL ON TABLE public.report_composition_export_chunks FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.report_composition_export_chunks TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.report_composition_export_chunks TO cartulary_recovery;
REVOKE ALL ON TYPE public.report_composition_export_chunks FROM PUBLIC;

-- ==========================================================================
-- 10. Incident bundles
-- ==========================================================================

-- The runtime adds a descriptor, and retention removes an expired one. The
-- bundle ID is the one that the export recorded as its intent.
CREATE TABLE public.incident_bundle_exports (
    bundle_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    export_job_id uuid NOT NULL,
    exported_at timestamp with time zone NOT NULL,
    manifest_sha256 text NOT NULL,
    reference_pack_mode text NOT NULL,
    history_mode text DEFAULT 'full'::text NOT NULL,
    blob_mode text DEFAULT 'full'::text NOT NULL,
    optional_sections text[] DEFAULT '{}'::text[] NOT NULL,
    required_capabilities text[] DEFAULT '{}'::text[] NOT NULL,
    bundle_sha256 text NOT NULL,
    bundle_byte_size bigint NOT NULL,
    bundle_storage_ref text NOT NULL,
    CONSTRAINT incident_bundle_exports_pkey PRIMARY KEY (bundle_id),
    CONSTRAINT incident_bundle_exports_export_job_id_key UNIQUE (export_job_id),
    CONSTRAINT incident_bundle_exports_bundle_storage_ref_key UNIQUE (bundle_storage_ref),
    CONSTRAINT incident_bundle_exports_export_job_id_fkey FOREIGN KEY (incident_id, export_job_id) REFERENCES public.jobs(incident_id, job_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT incident_bundle_exports_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT incident_bundle_exports_blob_mode_check CHECK (blob_mode = 'full'::text),
    CONSTRAINT incident_bundle_exports_bundle_sha256_check CHECK (bundle_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT incident_bundle_exports_history_mode_check CHECK (history_mode = 'full'::text),
    CONSTRAINT incident_bundle_exports_manifest_sha256_check CHECK (manifest_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT incident_bundle_exports_reference_pack_mode_check CHECK (reference_pack_mode = ANY (ARRAY['refs_only'::text, 'embedded'::text])),
    CONSTRAINT incident_bundle_exports_storage_ref_ck CHECK (bundle_storage_ref <> ''::text AND bundle_storage_ref !~ '^/'::text AND strpos(bundle_storage_ref, '\'::text) = 0 AND bundle_storage_ref !~ '(^|/)\.\.?(/|$)'::text AND bundle_storage_ref !~ '//'::text AND bundle_storage_ref !~ '/$'::text),
    CONSTRAINT incident_bundle_exports_bundle_byte_size_check CHECK (bundle_byte_size > 0),
    CONSTRAINT incident_bundle_exports_required_capabilities_check CHECK (required_capabilities = '{}'::text[]),
    CONSTRAINT incident_bundle_exports_optional_sections_check CHECK (optional_sections <@ ARRAY['reference_packs'::text, 'snapshots'::text])
);
REVOKE ALL ON TABLE public.incident_bundle_exports FROM PUBLIC;
GRANT SELECT, INSERT, DELETE ON TABLE public.incident_bundle_exports TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.incident_bundle_exports TO cartulary_recovery;
REVOKE ALL ON TYPE public.incident_bundle_exports FROM PUBLIC;
CREATE INDEX incident_bundle_exports_export_job_id_scope_idx ON public.incident_bundle_exports (incident_id, export_job_id);

-- The runtime adds imported actors and never changes them.
CREATE TABLE public.incident_bundle_imported_actors (
    imported_actor_descriptor_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    source_actor_id text NOT NULL,
    display_name text,
    email_hint text,
    imported_at timestamp with time zone DEFAULT now() NOT NULL,
    provider_subject_hint text,
    CONSTRAINT incident_bundle_imported_actors_pkey PRIMARY KEY (imported_actor_descriptor_id),
    CONSTRAINT incident_bundle_imported_actors_incident_id_source_actor_id_key UNIQUE (incident_id, source_actor_id),
    CONSTRAINT incident_bundle_imported_actors_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION
);
REVOKE ALL ON TABLE public.incident_bundle_imported_actors FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.incident_bundle_imported_actors TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.incident_bundle_imported_actors TO cartulary_recovery;
REVOKE ALL ON TYPE public.incident_bundle_imported_actors FROM PUBLIC;

-- The runtime adds imported attributions. A trigger removes one when the
-- attributed value changes.
CREATE TABLE public.incident_bundle_imported_attributions (
    imported_attribution_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    source_table text NOT NULL,
    source_row_id text NOT NULL,
    source_column text NOT NULL,
    source_actor_id text NOT NULL,
    local_user_id uuid NOT NULL,
    imported_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT incident_bundle_imported_attributions_pkey PRIMARY KEY (imported_attribution_id),
    CONSTRAINT incident_bundle_imported_attr_incident_id_source_table_sour_key UNIQUE (incident_id, source_table, source_row_id, source_column),
    CONSTRAINT incident_bundle_imported_attributions_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT incident_bundle_imported_attributions_local_user_id_fkey FOREIGN KEY (local_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION
);
REVOKE ALL ON TABLE public.incident_bundle_imported_attributions FROM PUBLIC;
GRANT SELECT, INSERT, DELETE ON TABLE public.incident_bundle_imported_attributions TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.incident_bundle_imported_attributions TO cartulary_recovery;
REVOKE ALL ON TYPE public.incident_bundle_imported_attributions FROM PUBLIC;
CREATE INDEX incident_bundle_imported_attributions_local_user_id_fk_idx ON public.incident_bundle_imported_attributions USING btree (local_user_id);

-- Each kind of payload has its own columns. An export never holds a staged upload,
-- and an import never names a bundle. An import Job has no incident, so its key to
-- the Job is the Job ID alone. The composite key binds an export to its incident.
CREATE TABLE public.incident_bundle_job_payloads (
    job_id uuid NOT NULL,
    job_kind text NOT NULL,
    actor_user_id uuid NOT NULL,
    incident_id uuid,
    bundle_id uuid,
    uploaded_sha256 text,
    bundle_staging_ref text,
    request_json jsonb,
    CONSTRAINT incident_bundle_job_payloads_pkey PRIMARY KEY (job_id),
    CONSTRAINT incident_bundle_job_payloads_actor_user_id_fkey FOREIGN KEY (actor_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT incident_bundle_job_payloads_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT incident_bundle_job_payloads_job_id_fkey FOREIGN KEY (job_id) REFERENCES public.jobs(job_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT incident_bundle_job_payloads_incident_job_fkey FOREIGN KEY (incident_id, job_id) REFERENCES public.jobs(incident_id, job_id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT incident_bundle_job_payloads_job_kind_check CHECK (job_kind = ANY (ARRAY['export'::text, 'import'::text])),
    CONSTRAINT incident_bundle_job_payloads_staging_ref_ck CHECK (bundle_staging_ref IS NULL OR bundle_staging_ref <> ''::text AND bundle_staging_ref !~ '^/'::text AND strpos(bundle_staging_ref, '\'::text) = 0 AND bundle_staging_ref !~ '(^|/)\.\.?(/|$)'::text AND bundle_staging_ref !~ '//'::text AND bundle_staging_ref !~ '/$'::text),
    CONSTRAINT incident_bundle_job_payloads_uploaded_sha256_check CHECK (uploaded_sha256 IS NULL OR uploaded_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT incident_bundle_payload_kind_ck CHECK (
    job_kind = 'export'::text AND incident_id IS NOT NULL AND uploaded_sha256 IS NULL
        AND bundle_staging_ref IS NULL AND request_json IS NOT NULL
    OR job_kind = 'import'::text AND incident_id IS NULL AND uploaded_sha256 IS NOT NULL
        AND bundle_id IS NULL AND request_json IS NULL
)
);
REVOKE ALL ON TABLE public.incident_bundle_job_payloads FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.incident_bundle_job_payloads TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.incident_bundle_job_payloads TO cartulary_recovery;
REVOKE ALL ON TYPE public.incident_bundle_job_payloads FROM PUBLIC;
CREATE INDEX incident_bundle_job_payloads_job_id_scope_idx ON public.incident_bundle_job_payloads (incident_id, job_id);
CREATE INDEX incident_bundle_job_payloads_actor_user_id_fk_idx ON public.incident_bundle_job_payloads USING btree (actor_user_id);
-- Reconciliation reads the payloads that name a staged upload every minute. Only
-- an import in progress has one.
CREATE INDEX incident_bundle_job_payloads_staging_ref_idx ON public.incident_bundle_job_payloads USING btree (bundle_staging_ref) WHERE bundle_staging_ref IS NOT NULL;

-- Incident Bundles owns imported attribution. Each trigger below names the exact
-- columns of one mutable attribution. A mutation that changes them removes only
-- the matching override, in its own transaction.
-- +goose StatementBegin
CREATE FUNCTION public.incident_bundle_retire_mutated_attribution() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog, public AS $$
DECLARE
    before_row jsonb := to_jsonb(OLD);
    after_row jsonb := to_jsonb(NEW);
    changed boolean := false;
    position integer;
    scoped_incident uuid;
BEGIN
    IF TG_OP <> 'UPDATE' OR TG_NARGS < 3 THEN
        RAISE EXCEPTION 'invalid historical attribution mutation binding';
    END IF;
    FOR position IN 2..TG_NARGS-1 LOOP
        IF NOT (before_row ? TG_ARGV[position]) OR NOT (after_row ? TG_ARGV[position]) THEN
            RAISE EXCEPTION 'historical attribution mutation field absent';
        END IF;
        changed := changed OR (before_row -> TG_ARGV[position]) IS DISTINCT FROM (after_row -> TG_ARGV[position]);
    END LOOP;
    IF changed THEN
        IF before_row ->> TG_ARGV[1] IS NULL OR (TG_ARGV[0] <> '' AND before_row ->> TG_ARGV[0] IS NULL) THEN
            RAISE EXCEPTION 'historical attribution mutation identity absent';
        END IF;
        scoped_incident := CASE WHEN TG_ARGV[0] <> '' THEN (before_row ->> TG_ARGV[0])::uuid ELSE NULL END;
        DELETE FROM public.incident_bundle_imported_attributions
        WHERE (scoped_incident IS NULL OR incident_id = scoped_incident)
          AND source_table = TG_TABLE_NAME
          AND source_row_id = before_row ->> TG_ARGV[1]
          AND source_column = TG_ARGV[2];
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.incident_bundle_retire_mutated_attribution() FROM PUBLIC;

CREATE TRIGGER incident_bundle_attribution_mutation_01
AFTER UPDATE OF updated_by_user_id, incident_version, updated_at ON public.incidents
FOR EACH ROW EXECUTE FUNCTION public.incident_bundle_retire_mutated_attribution('id', 'id', 'updated_by_user_id', 'incident_version', 'updated_at');

CREATE TRIGGER incident_bundle_attribution_mutation_02
AFTER UPDATE OF updated_by_user_id, row_version, updated_at ON public.records
FOR EACH ROW EXECUTE FUNCTION public.incident_bundle_retire_mutated_attribution('incident_id', 'record_id', 'updated_by_user_id', 'row_version', 'updated_at');

CREATE TRIGGER incident_bundle_attribution_mutation_03
AFTER UPDATE OF deleted_by_user_id, deleted_at ON public.records
FOR EACH ROW EXECUTE FUNCTION public.incident_bundle_retire_mutated_attribution('incident_id', 'record_id', 'deleted_by_user_id', 'deleted_at');

CREATE TRIGGER incident_bundle_attribution_mutation_04
AFTER UPDATE OF updated_by_user_id, row_version, updated_at ON public.hosts
FOR EACH ROW EXECUTE FUNCTION public.incident_bundle_retire_mutated_attribution('incident_id', 'record_id', 'updated_by_user_id', 'row_version', 'updated_at');

CREATE TRIGGER incident_bundle_attribution_mutation_05
AFTER UPDATE OF updated_by_user_id, row_version, updated_at ON public.identities
FOR EACH ROW EXECUTE FUNCTION public.incident_bundle_retire_mutated_attribution('incident_id', 'record_id', 'updated_by_user_id', 'row_version', 'updated_at');

CREATE TRIGGER incident_bundle_attribution_mutation_06
AFTER UPDATE OF updated_by_user_id, profile_version, updated_at ON public.timeline_time_conversion_profiles
FOR EACH ROW EXECUTE FUNCTION public.incident_bundle_retire_mutated_attribution('incident_id', 'incident_id', 'updated_by_user_id', 'profile_version', 'updated_at');

CREATE TRIGGER incident_bundle_attribution_mutation_07
AFTER UPDATE OF reviewed_by_user_id, reviewed_at ON public.timeline_events
FOR EACH ROW EXECUTE FUNCTION public.incident_bundle_retire_mutated_attribution('incident_id', 'record_id', 'reviewed_by_user_id', 'reviewed_at');

CREATE TRIGGER incident_bundle_attribution_mutation_08
AFTER UPDATE OF superseded_by_user_id, superseded_at ON public.timeline_events
FOR EACH ROW EXECUTE FUNCTION public.incident_bundle_retire_mutated_attribution('incident_id', 'record_id', 'superseded_by_user_id', 'superseded_at');

-- An entity mention has a global primary key and no incident column.
CREATE TRIGGER incident_bundle_attribution_mutation_09
AFTER UPDATE OF resolved_by_user_id, resolved_at ON public.entity_mentions
FOR EACH ROW EXECUTE FUNCTION public.incident_bundle_retire_mutated_attribution('', 'entity_mention_id', 'resolved_by_user_id', 'resolved_at');

CREATE TRIGGER incident_bundle_attribution_mutation_10
AFTER UPDATE OF resolved_by_user_id, resolved_at ON public.indicator_observations
FOR EACH ROW EXECUTE FUNCTION public.incident_bundle_retire_mutated_attribution('incident_id', 'indicator_observation_id', 'resolved_by_user_id', 'resolved_at');

CREATE TRIGGER incident_bundle_attribution_mutation_11
AFTER UPDATE OF deleted_by_user_id, deleted_at ON public.indicator_observations
FOR EACH ROW EXECUTE FUNCTION public.incident_bundle_retire_mutated_attribution('incident_id', 'indicator_observation_id', 'deleted_by_user_id', 'deleted_at');

CREATE TRIGGER incident_bundle_attribution_mutation_12
AFTER UPDATE OF deleted_by_user_id, deleted_at ON public.indicator_state_intervals
FOR EACH ROW EXECUTE FUNCTION public.incident_bundle_retire_mutated_attribution('incident_id', 'indicator_state_interval_id', 'deleted_by_user_id', 'deleted_at');

CREATE TRIGGER incident_bundle_attribution_mutation_13
AFTER UPDATE OF assessor_user_id, assessed_at ON public.assessments
FOR EACH ROW EXECUTE FUNCTION public.incident_bundle_retire_mutated_attribution('incident_id', 'record_id', 'assessor_user_id', 'assessed_at');

CREATE TRIGGER incident_bundle_attribution_mutation_14
AFTER UPDATE OF deleted_by_user_id, deleted_at ON public.assessments
FOR EACH ROW EXECUTE FUNCTION public.incident_bundle_retire_mutated_attribution('incident_id', 'record_id', 'deleted_by_user_id', 'deleted_at');

CREATE TRIGGER incident_bundle_attribution_mutation_15
AFTER UPDATE OF owner_user_id, decided_at ON public.record_links
FOR EACH ROW EXECUTE FUNCTION public.incident_bundle_retire_mutated_attribution('incident_id', 'record_link_id', 'owner_user_id', 'decided_at');

CREATE TRIGGER incident_bundle_attribution_mutation_16
AFTER UPDATE OF deleted_by_user_id, deleted_at ON public.record_links
FOR EACH ROW EXECUTE FUNCTION public.incident_bundle_retire_mutated_attribution('incident_id', 'record_link_id', 'deleted_by_user_id', 'deleted_at');

CREATE TRIGGER incident_bundle_attribution_mutation_17
AFTER UPDATE OF deleted_by_user_id, deleted_at ON public.record_tags
FOR EACH ROW EXECUTE FUNCTION public.incident_bundle_retire_mutated_attribution('incident_id', 'record_tag_id', 'deleted_by_user_id', 'deleted_at');

CREATE TRIGGER incident_bundle_attribution_mutation_18
AFTER UPDATE OF owner_user_id ON public.task_requests
FOR EACH ROW EXECUTE FUNCTION public.incident_bundle_retire_mutated_attribution('incident_id', 'record_id', 'owner_user_id');

CREATE TRIGGER incident_bundle_attribution_mutation_19
AFTER UPDATE OF owner_user_id ON public.decisions
FOR EACH ROW EXECUTE FUNCTION public.incident_bundle_retire_mutated_attribution('incident_id', 'record_id', 'owner_user_id');

CREATE TRIGGER incident_bundle_attribution_mutation_20
AFTER UPDATE OF owner_user_id ON public.saved_views
FOR EACH ROW EXECUTE FUNCTION public.incident_bundle_retire_mutated_attribution('incident_id', 'saved_view_id', 'owner_user_id');

-- ==========================================================================
-- 11. Reference data
-- ==========================================================================

CREATE TABLE public.reference_pack_key_state (
    pack_key text NOT NULL,
    revision bigint DEFAULT 1 NOT NULL,
    CONSTRAINT rp_key_state_pk1 PRIMARY KEY (pack_key),
    CONSTRAINT rp_key_state_ck1 CHECK (revision > 0)
);
REVOKE ALL ON TABLE public.reference_pack_key_state FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON TABLE public.reference_pack_key_state TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_key_state TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_key_state FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_key_state TO cartulary_runtime, cartulary_recovery;

CREATE TABLE public.reference_pack_objects (
    object_id uuid NOT NULL,
    sha256 text NOT NULL,
    storage_ref text NOT NULL,
    size_bytes bigint NOT NULL,
    available boolean DEFAULT true NOT NULL,
    CONSTRAINT rp_objects_pk1 PRIMARY KEY (object_id),
    CONSTRAINT rp_objects_uq1 UNIQUE (storage_ref),
    CONSTRAINT rp_objects_ck1 CHECK (sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT rp_objects_ck2 CHECK (size_bytes >= 0)
);
REVOKE ALL ON TABLE public.reference_pack_objects FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON TABLE public.reference_pack_objects TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_objects TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_objects FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_objects TO cartulary_runtime, cartulary_recovery;
CREATE INDEX reference_pack_objects_digest_idx ON public.reference_pack_objects USING btree (sha256);

CREATE TABLE public.reference_pack_object_refs (
    owner_kind text NOT NULL,
    owner_id text NOT NULL,
    logical_path text NOT NULL,
    object_id uuid NOT NULL,
    CONSTRAINT rp_object_refs_pk1 PRIMARY KEY (owner_kind, owner_id, logical_path),
    CONSTRAINT rp_object_refs_object_id_fk FOREIGN KEY (object_id) REFERENCES public.reference_pack_objects(object_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_object_refs_ck1 CHECK (owner_kind = ANY (ARRAY['version'::text, 'envelope'::text, 'operation'::text]))
);
REVOKE ALL ON TABLE public.reference_pack_object_refs FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.reference_pack_object_refs TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_object_refs TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_object_refs FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_object_refs TO cartulary_runtime, cartulary_recovery;
CREATE INDEX reference_pack_object_refs_object_idx ON public.reference_pack_object_refs USING btree (object_id);

CREATE TABLE public.reference_pack_operations (
    operation_id uuid NOT NULL,
    job_id uuid,
    kind text NOT NULL,
    actor_kind text NOT NULL,
    actor_user_id uuid,
    admitted_at timestamp with time zone NOT NULL,
    terminal_at timestamp with time zone,
    frozen_input bytea NOT NULL,
    final_outcome bytea,
    CONSTRAINT rp_operations_pk1 PRIMARY KEY (operation_id),
    CONSTRAINT rp_operations_uq1 UNIQUE (job_id),
    CONSTRAINT rp_operations_actor_user_id_fk FOREIGN KEY (actor_user_id) REFERENCES public.users(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_operations_job_id_fk FOREIGN KEY (job_id) REFERENCES public.jobs(job_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_operations_ck2 CHECK (actor_kind = ANY (ARRAY['user'::text, 'local_operator'::text, 'system'::text, 'application_release'::text])),
    CONSTRAINT rp_operations_ck3 CHECK ((terminal_at IS NULL) = (final_outcome IS NULL)),
    CONSTRAINT rp_operations_ck4 CHECK ((actor_kind = 'user'::text) = (actor_user_id IS NOT NULL)),
    CONSTRAINT rp_portable_content_input_ck CHECK (kind <> 'portable_retention'::text OR COALESCE(((convert_from(frozen_input, 'UTF8'::name)::jsonb -> 'content_manifest'::text) ->> 'schema_id'::text) = 'reference_pack_content.v1'::text AND jsonb_typeof((convert_from(frozen_input, 'UTF8'::name)::jsonb -> 'content_manifest'::text) -> 'containers'::text) = 'array'::text AND jsonb_typeof((convert_from(frozen_input, 'UTF8'::name)::jsonb -> 'content_manifest'::text) -> 'required_members'::text) = 'array'::text, false)),
    CONSTRAINT rp_operations_ck1 CHECK (kind = ANY (ARRAY['import'::text, 'reverify'::text, 'refresh'::text, 'activate'::text, 'disable'::text, 'remove'::text, 'integrity'::text, 'reconcile'::text, 'portable_retention'::text]))
);
REVOKE ALL ON TABLE public.reference_pack_operations FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON TABLE public.reference_pack_operations TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_operations TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_operations FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_operations TO cartulary_runtime, cartulary_recovery;
CREATE INDEX rp_operations_actor_idx ON public.reference_pack_operations USING btree (actor_user_id);
-- The collection sweep reads the operations that are not terminal.
CREATE INDEX rp_operations_open_idx ON public.reference_pack_operations USING btree (operation_id) WHERE terminal_at IS NULL;

CREATE TABLE public.reference_pack_attempts (
    attempt_id uuid NOT NULL,
    operation_id uuid NOT NULL,
    started_at timestamp with time zone NOT NULL,
    completed_at timestamp with time zone,
    outcome text,
    canonical_result bytea,
    CONSTRAINT rp_attempts_pk1 PRIMARY KEY (attempt_id),
    CONSTRAINT rp_attempts_operation_id_fk FOREIGN KEY (operation_id) REFERENCES public.reference_pack_operations(operation_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_attempts_ck1 CHECK (outcome = ANY (ARRAY['succeeded'::text, 'content_rejected'::text, 'canceled'::text, 'timed_out'::text, 'stale_state'::text, 'execution_failed'::text, 'interrupted'::text])),
    CONSTRAINT rp_attempts_ck2 CHECK ((completed_at IS NULL) = (outcome IS NULL)),
    CONSTRAINT rp_attempts_ck3 CHECK ((outcome IS NULL) = (canonical_result IS NULL))
);
REVOKE ALL ON TABLE public.reference_pack_attempts FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON TABLE public.reference_pack_attempts TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_attempts TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_attempts FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_attempts TO cartulary_runtime, cartulary_recovery;
CREATE INDEX reference_pack_attempts_operation_idx ON public.reference_pack_attempts USING btree (operation_id, started_at);

CREATE TABLE public.reference_pack_attempt_members (
    attempt_id uuid NOT NULL,
    ordinal bigint NOT NULL,
    pack_key text,
    pack_version text,
    verdict text NOT NULL,
    canonical_prepared bytea,
    failure_code text,
    check_id text,
    invalidated_content boolean DEFAULT false NOT NULL,
    canonical_validation_summary bytea,
    validation_summary_id text GENERATED ALWAYS AS (
CASE
    WHEN (canonical_validation_summary IS NULL) THEN NULL::text
    ELSE ('rpvs_'::text || encode(public.digest(canonical_validation_summary, 'sha256'::text), 'hex'::text))
END) STORED,
    CONSTRAINT rp_attempt_members_pk1 PRIMARY KEY (attempt_id, ordinal),
    CONSTRAINT rp_attempt_members_attempt_id_fk FOREIGN KEY (attempt_id) REFERENCES public.reference_pack_attempts(attempt_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_attempt_members_ck1 CHECK (ordinal > 0),
    CONSTRAINT rp_attempt_members_ck2 CHECK (verdict = ANY (ARRAY['succeeded'::text, 'content_rejected'::text])),
    CONSTRAINT rp_attempt_members_ck3 CHECK ((pack_key IS NULL) = (pack_version IS NULL)),
    CONSTRAINT rp_attempt_members_ck4 CHECK ((verdict = 'succeeded'::text) = (canonical_prepared IS NOT NULL)),
    CONSTRAINT rp_attempt_members_ck5 CHECK ((verdict = 'content_rejected'::text) = (failure_code IS NOT NULL AND check_id IS NOT NULL)),
    CONSTRAINT rp_attempt_members_ck6 CHECK (verdict <> 'succeeded'::text OR pack_key IS NOT NULL),
    CONSTRAINT rp_attempt_members_invalidation_ck CHECK (NOT invalidated_content OR verdict = 'content_rejected'::text AND pack_key IS NOT NULL),
    CONSTRAINT rp_attempt_members_summary_ck CHECK ((verdict = 'content_rejected'::text) = (canonical_validation_summary IS NOT NULL) AND (canonical_validation_summary IS NULL OR octet_length(canonical_validation_summary) >= 1 AND octet_length(canonical_validation_summary) <= 16777216))
);
REVOKE ALL ON TABLE public.reference_pack_attempt_members FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE (invalidated_content) ON TABLE public.reference_pack_attempt_members TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_attempt_members TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_attempt_members FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_attempt_members TO cartulary_runtime, cartulary_recovery;
CREATE INDEX reference_pack_attempt_members_summary_idx ON public.reference_pack_attempt_members USING btree (validation_summary_id);

CREATE TABLE public.reference_pack_index_generations (
    index_id uuid NOT NULL,
    operation_id uuid NOT NULL,
    pack_key text NOT NULL,
    pack_version text NOT NULL,
    manifest_sha256 text NOT NULL,
    payload_sha256 text NOT NULL,
    complete boolean DEFAULT false NOT NULL,
    CONSTRAINT rp_index_generations_pk1 PRIMARY KEY (index_id),
    CONSTRAINT rp_index_generations_uq1 UNIQUE (index_id, pack_key, pack_version),
    CONSTRAINT rp_index_generations_operation_id_fk FOREIGN KEY (operation_id) REFERENCES public.reference_pack_operations(operation_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_index_generations_ck1 CHECK (manifest_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT rp_index_generations_ck2 CHECK (payload_sha256 ~ '^[0-9a-f]{64}$'::text)
);
REVOKE ALL ON TABLE public.reference_pack_index_generations FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.reference_pack_index_generations TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_index_generations TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_index_generations FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_index_generations TO cartulary_runtime, cartulary_recovery;
CREATE INDEX rp_index_generations_operation_idx ON public.reference_pack_index_generations USING btree (operation_id);

-- The runtime adds, reads and deletes index rows. Lookup keys leave with their
-- index row through the foreign key.
CREATE TABLE public.reference_pack_indexes (
    index_id uuid NOT NULL,
    entry_kind text NOT NULL,
    entry_id text NOT NULL,
    canonical_item bytea NOT NULL,
    CONSTRAINT rp_indexes_pk1 PRIMARY KEY (index_id, entry_kind, entry_id),
    CONSTRAINT rp_indexes_index_id_fk FOREIGN KEY (index_id) REFERENCES public.reference_pack_index_generations(index_id) ON UPDATE RESTRICT ON DELETE CASCADE,
    CONSTRAINT rp_indexes_ck1 CHECK (entry_kind = ANY (ARRAY['entry'::text, 'object'::text, 'relationship'::text])),
    CONSTRAINT rp_indexes_ck2 CHECK (octet_length(entry_id) >= 1 AND octet_length(entry_id) <= 512),
    CONSTRAINT rp_indexes_ck3 CHECK (octet_length(canonical_item) >= 1 AND octet_length(canonical_item) <= 4194303)
);
REVOKE ALL ON TABLE public.reference_pack_indexes FROM PUBLIC;
GRANT SELECT, INSERT, DELETE ON TABLE public.reference_pack_indexes TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_indexes TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_indexes FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_indexes TO cartulary_runtime, cartulary_recovery;

CREATE TABLE public.reference_pack_lookup_keys (
    index_id uuid NOT NULL,
    entry_kind text NOT NULL,
    entry_id text NOT NULL,
    lookup_kind text NOT NULL,
    lookup_value bytea NOT NULL,
    lookup_sha256 bytea GENERATED ALWAYS AS (public.digest(lookup_value, 'sha256'::text)) STORED NOT NULL,
    sort_key bytea NOT NULL,
    CONSTRAINT rp_lookup_keys_pk1 PRIMARY KEY (index_id, entry_kind, entry_id, lookup_kind, lookup_sha256),
    CONSTRAINT rp_lookup_keys_fk1 FOREIGN KEY (index_id, entry_kind, entry_id) REFERENCES public.reference_pack_indexes(index_id, entry_kind, entry_id) ON UPDATE RESTRICT ON DELETE CASCADE
);
REVOKE ALL ON TABLE public.reference_pack_lookup_keys FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reference_pack_lookup_keys TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_lookup_keys TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_lookup_keys FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_lookup_keys TO cartulary_runtime, cartulary_recovery;
CREATE INDEX reference_pack_lookup_query_idx ON public.reference_pack_lookup_keys USING btree (index_id, lookup_kind, lookup_sha256);

CREATE TABLE public.reference_pack_operation_dependency_keys (
    operation_id uuid NOT NULL,
    pack_key text NOT NULL,
    admitted_revision bigint NOT NULL,
    CONSTRAINT rp_operation_dependency_keys_pk PRIMARY KEY (operation_id, pack_key),
    CONSTRAINT rp_operation_dependency_keys_key_fk FOREIGN KEY (pack_key) REFERENCES public.reference_pack_key_state(pack_key) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_operation_dependency_keys_operation_fk FOREIGN KEY (operation_id) REFERENCES public.reference_pack_operations(operation_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_operation_dependency_keys_revision_ck CHECK (admitted_revision > 0)
);
REVOKE ALL ON TABLE public.reference_pack_operation_dependency_keys FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reference_pack_operation_dependency_keys TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_operation_dependency_keys TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_operation_dependency_keys FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_operation_dependency_keys TO cartulary_runtime, cartulary_recovery;
CREATE INDEX reference_pack_operation_dependency_keys_key_idx ON public.reference_pack_operation_dependency_keys USING btree (pack_key);

CREATE TABLE public.reference_pack_operation_keys (
    operation_id uuid NOT NULL,
    pack_key text NOT NULL,
    admitted_revision bigint NOT NULL,
    usage_revision bigint,
    CONSTRAINT rp_operation_keys_pk1 PRIMARY KEY (operation_id, pack_key),
    CONSTRAINT rp_operation_keys_operation_id_fk FOREIGN KEY (operation_id) REFERENCES public.reference_pack_operations(operation_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_operation_keys_pack_key_fk FOREIGN KEY (pack_key) REFERENCES public.reference_pack_key_state(pack_key) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_operation_keys_ck1 CHECK (admitted_revision > 0)
);
REVOKE ALL ON TABLE public.reference_pack_operation_keys FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reference_pack_operation_keys TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_operation_keys TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_operation_keys FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_operation_keys TO cartulary_runtime, cartulary_recovery;
CREATE INDEX reference_pack_operation_keys_pack_idx ON public.reference_pack_operation_keys USING btree (pack_key);

CREATE TABLE public.reference_pack_portable_catalogs (
    incident_id uuid NOT NULL,
    operation_id uuid NOT NULL,
    catalog_sha256 text NOT NULL,
    canonical_references bytea NOT NULL,
    canonical_resolution bytea NOT NULL,
    CONSTRAINT rp_portable_catalogs_pk PRIMARY KEY (incident_id),
    CONSTRAINT rp_portable_catalogs_operation_uq UNIQUE (operation_id),
    CONSTRAINT rp_portable_catalogs_incident_fk FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_portable_catalogs_operation_fk FOREIGN KEY (operation_id) REFERENCES public.reference_pack_operations(operation_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_portable_catalogs_bytes_ck CHECK (encode(public.digest(canonical_references, 'sha256'::text), 'hex'::text) = catalog_sha256),
    CONSTRAINT rp_portable_catalogs_digest_ck CHECK (catalog_sha256 ~ '^[0-9a-f]{64}$'::text)
);
REVOKE ALL ON TABLE public.reference_pack_portable_catalogs FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reference_pack_portable_catalogs TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_portable_catalogs TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_portable_catalogs FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_portable_catalogs TO cartulary_runtime, cartulary_recovery;

CREATE TABLE public.reference_pack_portable_preparations (
    operation_id uuid NOT NULL,
    canonical_references bytea NOT NULL,
    canonical_context bytea NOT NULL,
    CONSTRAINT rp_portable_preparations_pk PRIMARY KEY (operation_id),
    CONSTRAINT rp_portable_preparations_operation_fk FOREIGN KEY (operation_id) REFERENCES public.reference_pack_operations(operation_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_portable_preparations_context_ck CHECK (octet_length(canonical_context) >= 1 AND octet_length(canonical_context) <= 4096),
    CONSTRAINT rp_portable_preparations_references_ck CHECK (octet_length(canonical_references) >= 1 AND octet_length(canonical_references) <= 67108864)
);
REVOKE ALL ON TABLE public.reference_pack_portable_preparations FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reference_pack_portable_preparations TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_portable_preparations TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_portable_preparations FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_portable_preparations TO cartulary_runtime, cartulary_recovery;

CREATE TABLE public.reference_pack_registry_usage (
    pack_key text NOT NULL,
    revision bigint NOT NULL,
    CONSTRAINT rp_registry_usage_pk1 PRIMARY KEY (pack_key),
    CONSTRAINT rp_registry_usage_pack_key_fk FOREIGN KEY (pack_key) REFERENCES public.reference_pack_key_state(pack_key) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_registry_usage_ck1 CHECK (revision > 0)
);
REVOKE ALL ON TABLE public.reference_pack_registry_usage FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON TABLE public.reference_pack_registry_usage TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_registry_usage TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_registry_usage FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_registry_usage TO cartulary_runtime, cartulary_recovery;

CREATE TABLE public.reference_pack_sets (
    pack_set_id text NOT NULL,
    pack_set_sha256 text NOT NULL,
    canonical_set bytea NOT NULL,
    canonical_provenance bytea NOT NULL,
    CONSTRAINT rp_sets_pk1 PRIMARY KEY (pack_set_id),
    CONSTRAINT rp_sets_uq1 UNIQUE (pack_set_sha256),
    CONSTRAINT rp_sets_ck1 CHECK (pack_set_id ~ '^rpset_[0-9a-f]{64}$'::text),
    CONSTRAINT rp_sets_ck2 CHECK (pack_set_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT rp_sets_ck3 CHECK (pack_set_id = ('rpset_'::text || pack_set_sha256))
);
REVOKE ALL ON TABLE public.reference_pack_sets FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reference_pack_sets TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_sets TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_sets FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_sets TO cartulary_runtime, cartulary_recovery;

CREATE TABLE public.reference_pack_current_set (
    singleton boolean DEFAULT true NOT NULL,
    pack_set_id text,
    revision bigint NOT NULL,
    configuration_sha256 text NOT NULL,
    application_release_id text,
    CONSTRAINT rp_current_set_pk1 PRIMARY KEY (singleton),
    CONSTRAINT rp_current_set_pack_set_id_fk FOREIGN KEY (pack_set_id) REFERENCES public.reference_pack_sets(pack_set_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_current_set_ck1 CHECK (singleton),
    CONSTRAINT rp_current_set_ck2 CHECK (revision > 0),
    CONSTRAINT rp_current_set_ck3 CHECK (configuration_sha256 ~ '^[0-9a-f]{64}$'::text)
);
REVOKE ALL ON TABLE public.reference_pack_current_set FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON TABLE public.reference_pack_current_set TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_current_set TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_current_set FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_current_set TO cartulary_runtime, cartulary_recovery;
CREATE INDEX rp_current_set_set_idx ON public.reference_pack_current_set USING btree (pack_set_id);

CREATE TABLE public.reference_pack_pins (
    owner_kind text NOT NULL,
    owner_id text NOT NULL,
    pack_set_id text NOT NULL,
    operation_id uuid NOT NULL,
    CONSTRAINT rp_pins_pk1 PRIMARY KEY (owner_kind, owner_id, pack_set_id),
    CONSTRAINT rp_pins_pack_set_id_fk FOREIGN KEY (pack_set_id) REFERENCES public.reference_pack_sets(pack_set_id) ON UPDATE RESTRICT ON DELETE RESTRICT
);
REVOKE ALL ON TABLE public.reference_pack_pins FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reference_pack_pins TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_pins TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_pins FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_pins TO cartulary_runtime, cartulary_recovery;
CREATE INDEX reference_pack_pins_set_idx ON public.reference_pack_pins USING btree (pack_set_id);

CREATE TABLE public.reference_pack_candidates (
    pack_key text NOT NULL,
    pack_version text NOT NULL,
    distribution_kind text NOT NULL,
    health text NOT NULL,
    last_failure_code text,
    administratively_disabled boolean DEFAULT false NOT NULL,
    removed boolean DEFAULT false NOT NULL,
    missing_reason text,
    current_envelope_id text,
    current_index_id uuid,
    admitted_at timestamp with time zone NOT NULL,
    admitted_by_user_id uuid,
    fallback_from_version text,
    CONSTRAINT rp_candidates_pk1 PRIMARY KEY (pack_key, pack_version),
    CONSTRAINT rp_candidate_fallback_version_fk FOREIGN KEY (pack_key, fallback_from_version) REFERENCES public.reference_pack_candidates(pack_key, pack_version) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_candidates_admitted_by_user_id_fk FOREIGN KEY (admitted_by_user_id) REFERENCES public.users(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_candidates_index_fk FOREIGN KEY (current_index_id, pack_key, pack_version) REFERENCES public.reference_pack_index_generations(index_id, pack_key, pack_version) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_candidates_pack_key_fk FOREIGN KEY (pack_key) REFERENCES public.reference_pack_key_state(pack_key) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_candidate_fallback_kind_ck CHECK (fallback_from_version IS NULL OR distribution_kind = 'packaged_builtin'::text AND fallback_from_version <> pack_version),
    CONSTRAINT rp_candidates_ck1 CHECK (distribution_kind = ANY (ARRAY['operator_imported'::text, 'packaged_builtin'::text])),
    CONSTRAINT rp_candidates_ck2 CHECK (health = ANY (ARRAY['staged'::text, 'verified_available'::text, 'failed'::text, 'missing'::text])),
    CONSTRAINT rp_candidates_ck3 CHECK (missing_reason = ANY (ARRAY['administrative_removal'::text, 'storage_loss'::text, 'staging_loss'::text])),
    CONSTRAINT rp_candidates_ck4 CHECK ((health = 'missing'::text) = (missing_reason IS NOT NULL)),
    CONSTRAINT rp_candidates_ck5 CHECK (NOT removed OR health = 'missing'::text AND missing_reason = 'administrative_removal'::text),
    CONSTRAINT rp_candidates_ck6 CHECK (distribution_kind <> 'packaged_builtin'::text OR NOT removed AND NOT administratively_disabled)
);
REVOKE ALL ON TABLE public.reference_pack_candidates FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON TABLE public.reference_pack_candidates TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_candidates TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_candidates FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_candidates TO cartulary_runtime, cartulary_recovery;
CREATE INDEX rp_candidate_fallback_version_idx ON public.reference_pack_candidates USING btree (pack_key, fallback_from_version);
CREATE INDEX rp_candidates_actor_idx ON public.reference_pack_candidates USING btree (admitted_by_user_id);
CREATE INDEX rp_candidates_envelope_idx ON public.reference_pack_candidates USING btree (current_envelope_id, pack_key, pack_version);
CREATE INDEX rp_candidates_index_idx ON public.reference_pack_candidates USING btree (current_index_id, pack_key, pack_version);

CREATE TABLE public.reference_pack_events (
    attestation_id text NOT NULL,
    operation_id uuid NOT NULL,
    event_kind text NOT NULL,
    pack_key text NOT NULL,
    pack_version text NOT NULL,
    canonical_attestation bytea NOT NULL,
    CONSTRAINT rp_events_pk1 PRIMARY KEY (operation_id, attestation_id),
    CONSTRAINT rp_events_uq1 UNIQUE (operation_id, event_kind, pack_key, pack_version),
    CONSTRAINT rp_events_fk1 FOREIGN KEY (pack_key, pack_version) REFERENCES public.reference_pack_candidates(pack_key, pack_version) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_events_operation_id_fk FOREIGN KEY (operation_id) REFERENCES public.reference_pack_operations(operation_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_events_ck1 CHECK (attestation_id ~ '^rpa_[0-9a-f]{64}$'::text),
    CONSTRAINT rp_events_ck2 CHECK (event_kind = ANY (ARRAY['import_verification'::text, 'reverification'::text, 'refresh_verification'::text, 'activation'::text, 'rollback_activation'::text, 'safety_fallback'::text, 'profile_reconciliation'::text, 'dependency_invalidation'::text, 'disablement'::text, 'removal'::text, 'exact_reimport'::text, 'payload_invalidation'::text, 'trust_root_update'::text]))
);
REVOKE ALL ON TABLE public.reference_pack_events FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reference_pack_events TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_events TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_events FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_events TO cartulary_runtime, cartulary_recovery;
CREATE INDEX rp_events_version_idx ON public.reference_pack_events USING btree (pack_key, pack_version);

CREATE TABLE public.reference_pack_repositories (
    repository_id text NOT NULL,
    revision bigint NOT NULL,
    root_version bigint NOT NULL,
    CONSTRAINT rp_repositories_pk1 PRIMARY KEY (repository_id),
    CONSTRAINT rp_repositories_ck1 CHECK (revision > 0),
    CONSTRAINT rp_repositories_ck2 CHECK (root_version >= 1 AND root_version <= '9007199254740991'::bigint)
);
REVOKE ALL ON TABLE public.reference_pack_repositories FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON TABLE public.reference_pack_repositories TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_repositories TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_repositories FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_repositories TO cartulary_runtime, cartulary_recovery;
CREATE INDEX rp_repositories_root_idx ON public.reference_pack_repositories USING btree (repository_id, root_version);

CREATE TABLE public.reference_pack_roots (
    repository_id text NOT NULL,
    root_version bigint NOT NULL,
    canonical_bytes bytea NOT NULL,
    sha256 text NOT NULL,
    predecessor_version bigint,
    transition_evidence jsonb NOT NULL,
    CONSTRAINT rp_roots_pk1 PRIMARY KEY (repository_id, root_version),
    CONSTRAINT rp_roots_fk1 FOREIGN KEY (repository_id, predecessor_version) REFERENCES public.reference_pack_roots(repository_id, root_version) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_roots_repository_id_fk FOREIGN KEY (repository_id) REFERENCES public.reference_pack_repositories(repository_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_roots_ck1 CHECK (root_version >= 1 AND root_version <= '9007199254740991'::bigint),
    CONSTRAINT rp_roots_ck2 CHECK (octet_length(canonical_bytes) >= 1 AND octet_length(canonical_bytes) <= 2097152),
    CONSTRAINT rp_roots_ck3 CHECK (sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT rp_roots_ck4 CHECK (jsonb_typeof(transition_evidence) = 'object'::text),
    CONSTRAINT rp_roots_ck5 CHECK (predecessor_version IS NULL OR predecessor_version = (root_version - 1))
);
REVOKE ALL ON TABLE public.reference_pack_roots FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reference_pack_roots TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_roots TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_roots FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_roots TO cartulary_runtime, cartulary_recovery;
CREATE INDEX rp_roots_predecessor_idx ON public.reference_pack_roots USING btree (repository_id, predecessor_version);

CREATE TABLE public.reference_pack_operation_repositories (
    operation_id uuid NOT NULL,
    repository_id text NOT NULL,
    admitted_revision bigint NOT NULL,
    root_version bigint NOT NULL,
    CONSTRAINT rp_operation_repositories_pk1 PRIMARY KEY (operation_id, repository_id),
    CONSTRAINT rp_operation_repositories_fk1 FOREIGN KEY (repository_id, root_version) REFERENCES public.reference_pack_roots(repository_id, root_version) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_operation_repositories_operation_id_fk FOREIGN KEY (operation_id) REFERENCES public.reference_pack_operations(operation_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_operation_repositories_ck1 CHECK (admitted_revision > 0)
);
REVOKE ALL ON TABLE public.reference_pack_operation_repositories FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reference_pack_operation_repositories TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_operation_repositories TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_operation_repositories FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_operation_repositories TO cartulary_runtime, cartulary_recovery;
CREATE INDEX rp_operation_repositories_root_idx ON public.reference_pack_operation_repositories USING btree (repository_id, root_version);

CREATE TABLE public.reference_pack_versions (
    pack_key text NOT NULL,
    pack_version text NOT NULL,
    repository_id text,
    pack_release_sequence bigint NOT NULL,
    manifest_sha256 text NOT NULL,
    payload_sha256 text NOT NULL,
    manifest_bytes bytea NOT NULL,
    CONSTRAINT rp_versions_pk1 PRIMARY KEY (pack_key, pack_version),
    CONSTRAINT rp_versions_uq1 UNIQUE NULLS NOT DISTINCT (repository_id, pack_key, pack_release_sequence),
    CONSTRAINT rp_versions_uq2 UNIQUE (pack_key, pack_version, manifest_sha256, payload_sha256),
    CONSTRAINT rp_versions_fk1 FOREIGN KEY (pack_key, pack_version) REFERENCES public.reference_pack_candidates(pack_key, pack_version) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_versions_repository_id_fk FOREIGN KEY (repository_id) REFERENCES public.reference_pack_repositories(repository_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_versions_ck1 CHECK (pack_release_sequence >= 1 AND pack_release_sequence <= '9007199254740991'::bigint),
    CONSTRAINT rp_versions_ck2 CHECK (manifest_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT rp_versions_ck3 CHECK (payload_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT rp_versions_ck4 CHECK (octet_length(manifest_bytes) >= 1 AND octet_length(manifest_bytes) <= 1048576)
);
REVOKE ALL ON TABLE public.reference_pack_versions FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reference_pack_versions TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_versions TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_versions FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_versions TO cartulary_runtime, cartulary_recovery;

CREATE TABLE public.reference_pack_envelopes (
    envelope_id text NOT NULL,
    operation_id uuid NOT NULL,
    pack_key text NOT NULL,
    pack_version text NOT NULL,
    verified_at timestamp with time zone NOT NULL,
    trust_valid_until timestamp with time zone,
    container_sha256 text,
    container_ref text,
    repository_id text,
    root_version bigint,
    canonical_envelope bytea NOT NULL,
    CONSTRAINT rp_envelopes_pk1 PRIMARY KEY (envelope_id),
    CONSTRAINT rp_envelopes_uq1 UNIQUE (envelope_id, pack_key, pack_version),
    CONSTRAINT rp_envelopes_uq2 UNIQUE (operation_id, pack_key, pack_version),
    CONSTRAINT rp_envelopes_fk1 FOREIGN KEY (pack_key, pack_version) REFERENCES public.reference_pack_versions(pack_key, pack_version) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_envelopes_fk2 FOREIGN KEY (repository_id, root_version) REFERENCES public.reference_pack_roots(repository_id, root_version) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_envelopes_operation_fk FOREIGN KEY (operation_id) REFERENCES public.reference_pack_operations(operation_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_envelopes_repository_id_fk FOREIGN KEY (repository_id) REFERENCES public.reference_pack_repositories(repository_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_envelopes_ck1 CHECK (envelope_id ~ '^rpenv_[0-9a-f]{64}$'::text),
    CONSTRAINT rp_envelopes_ck2 CHECK (container_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT rp_envelopes_ck3 CHECK ((container_sha256 IS NULL) = (container_ref IS NULL)),
    CONSTRAINT rp_envelopes_ck4 CHECK ((repository_id IS NULL) = (root_version IS NULL)),
    CONSTRAINT rp_envelopes_ck5 CHECK ((repository_id IS NULL) = (trust_valid_until IS NULL)),
    CONSTRAINT rp_envelopes_ck6 CHECK (trust_valid_until IS NULL OR verified_at < trust_valid_until)
);
REVOKE ALL ON TABLE public.reference_pack_envelopes FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reference_pack_envelopes TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_envelopes TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_envelopes FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_envelopes TO cartulary_runtime, cartulary_recovery;
CREATE INDEX rp_envelopes_root_idx ON public.reference_pack_envelopes USING btree (repository_id, root_version);
CREATE INDEX rp_envelopes_version_idx ON public.reference_pack_envelopes USING btree (pack_key, pack_version);
-- The collection sweep asks for each stored object whether an envelope names it.
CREATE INDEX rp_envelopes_container_idx ON public.reference_pack_envelopes USING btree (container_ref);

CREATE TABLE public.reference_pack_metadata_versions (
    repository_id text NOT NULL,
    pack_key text NOT NULL,
    pack_version text NOT NULL,
    role text NOT NULL,
    metadata_version bigint NOT NULL,
    canonical_bytes bytea NOT NULL,
    CONSTRAINT rp_metadata_versions_pk1 PRIMARY KEY (repository_id, pack_key, pack_version, role),
    CONSTRAINT rp_metadata_versions_fk1 FOREIGN KEY (pack_key, pack_version) REFERENCES public.reference_pack_versions(pack_key, pack_version) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_metadata_versions_repository_id_fk FOREIGN KEY (repository_id) REFERENCES public.reference_pack_repositories(repository_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_metadata_versions_ck1 CHECK (role = ANY (ARRAY['timestamp'::text, 'snapshot'::text, 'targets'::text])),
    CONSTRAINT rp_metadata_versions_ck2 CHECK (metadata_version >= 1 AND metadata_version <= '9007199254740991'::bigint),
    CONSTRAINT rp_metadata_versions_ck3 CHECK (octet_length(canonical_bytes) >= 1 AND octet_length(canonical_bytes) <= 2097152)
);
REVOKE ALL ON TABLE public.reference_pack_metadata_versions FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON TABLE public.reference_pack_metadata_versions TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_metadata_versions TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_metadata_versions FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_metadata_versions TO cartulary_runtime, cartulary_recovery;
CREATE INDEX rp_metadata_versions_version_idx ON public.reference_pack_metadata_versions USING btree (pack_key, pack_version);

CREATE TABLE public.reference_pack_operation_members (
    operation_id uuid NOT NULL,
    ordinal bigint NOT NULL,
    pack_key text NOT NULL,
    pack_version text NOT NULL,
    envelope_id text,
    CONSTRAINT rp_operation_members_pk1 PRIMARY KEY (operation_id, ordinal),
    CONSTRAINT rp_operation_members_portable_binding_uq UNIQUE (operation_id, ordinal, pack_key, pack_version),
    CONSTRAINT rp_operation_members_uq1 UNIQUE (operation_id, pack_key, pack_version),
    CONSTRAINT rp_operation_members_fk1 FOREIGN KEY (pack_key, pack_version) REFERENCES public.reference_pack_candidates(pack_key, pack_version) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_operation_members_fk2 FOREIGN KEY (envelope_id, pack_key, pack_version) REFERENCES public.reference_pack_envelopes(envelope_id, pack_key, pack_version) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_operation_members_operation_id_fk FOREIGN KEY (operation_id) REFERENCES public.reference_pack_operations(operation_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_operation_members_ck1 CHECK (ordinal > 0)
);
REVOKE ALL ON TABLE public.reference_pack_operation_members FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reference_pack_operation_members TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_operation_members TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_operation_members FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_operation_members TO cartulary_runtime, cartulary_recovery;
CREATE INDEX rp_operation_members_envelope_idx ON public.reference_pack_operation_members USING btree (envelope_id, pack_key, pack_version);
CREATE INDEX rp_operation_members_version_idx ON public.reference_pack_operation_members USING btree (pack_key, pack_version);

CREATE TABLE public.reference_pack_portable_selections (
    operation_id uuid NOT NULL,
    ordinal integer NOT NULL,
    pack_key text NOT NULL,
    pack_version text NOT NULL,
    envelope_id text,
    available boolean NOT NULL,
    reason_code text,
    verification_ordinal bigint,
    input_object_id uuid,
    expected_container_sha256 text,
    expected_container_bytes bigint,
    CONSTRAINT rp_portable_selections_pk PRIMARY KEY (operation_id, ordinal),
    CONSTRAINT rp_portable_selections_verification_uq UNIQUE (operation_id, verification_ordinal),
    CONSTRAINT rp_portable_selections_version_uq UNIQUE (operation_id, pack_key, pack_version),
    CONSTRAINT rp_portable_selections_envelope_fk FOREIGN KEY (envelope_id, pack_key, pack_version) REFERENCES public.reference_pack_envelopes(envelope_id, pack_key, pack_version) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_portable_selections_member_fk FOREIGN KEY (operation_id, verification_ordinal, pack_key, pack_version) REFERENCES public.reference_pack_operation_members(operation_id, ordinal, pack_key, pack_version) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_portable_selections_object_fk FOREIGN KEY (input_object_id) REFERENCES public.reference_pack_objects(object_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_portable_selections_operation_fk FOREIGN KEY (operation_id) REFERENCES public.reference_pack_portable_preparations(operation_id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_portable_selections_availability_ck CHECK (available = (reason_code IS NULL) AND (NOT available OR envelope_id IS NOT NULL)),
    CONSTRAINT rp_portable_selections_digest_ck CHECK (expected_container_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT rp_portable_selections_input_ck CHECK (verification_ordinal IS NULL AND input_object_id IS NULL AND expected_container_sha256 IS NULL AND expected_container_bytes IS NULL OR verification_ordinal IS NOT NULL AND input_object_id IS NOT NULL AND expected_container_sha256 IS NOT NULL AND expected_container_bytes IS NOT NULL AND NOT available),
    CONSTRAINT rp_portable_selections_ordinal_ck CHECK (ordinal >= 1 AND ordinal <= 16384),
    CONSTRAINT rp_portable_selections_reason_ck CHECK (reason_code = ANY (ARRAY['not_retained'::text, 'removed'::text, 'not_usable'::text, 'content_unavailable'::text])),
    CONSTRAINT rp_portable_selections_size_ck CHECK (expected_container_bytes >= 1 AND expected_container_bytes <= '9007199254740991'::bigint)
);
REVOKE ALL ON TABLE public.reference_pack_portable_selections FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reference_pack_portable_selections TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_portable_selections TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_portable_selections FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_portable_selections TO cartulary_runtime, cartulary_recovery;
CREATE INDEX rp_portable_selections_envelope_idx ON public.reference_pack_portable_selections USING btree (envelope_id, pack_key, pack_version);
CREATE INDEX rp_portable_selections_member_idx ON public.reference_pack_portable_selections USING btree (operation_id, verification_ordinal, pack_key, pack_version);
CREATE INDEX rp_portable_selections_object_idx ON public.reference_pack_portable_selections USING btree (input_object_id);

CREATE TABLE public.reference_pack_release_bindings (
    application_release_id text NOT NULL,
    pack_key text NOT NULL,
    pack_version text NOT NULL,
    canonical_binding bytea NOT NULL,
    CONSTRAINT rp_release_bindings_pk1 PRIMARY KEY (application_release_id, pack_key),
    CONSTRAINT rp_release_bindings_fk1 FOREIGN KEY (pack_key, pack_version) REFERENCES public.reference_pack_versions(pack_key, pack_version) ON UPDATE RESTRICT ON DELETE RESTRICT
);
REVOKE ALL ON TABLE public.reference_pack_release_bindings FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reference_pack_release_bindings TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_release_bindings TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_release_bindings FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_release_bindings TO cartulary_runtime, cartulary_recovery;
CREATE INDEX rp_release_bindings_version_idx ON public.reference_pack_release_bindings USING btree (pack_key, pack_version);

CREATE TABLE public.reference_pack_set_members (
    pack_set_id text NOT NULL,
    pack_key text NOT NULL,
    pack_version text NOT NULL,
    manifest_sha256 text NOT NULL,
    payload_sha256 text NOT NULL,
    provenance_envelope_id text NOT NULL,
    CONSTRAINT rp_set_members_pk1 PRIMARY KEY (pack_set_id, pack_key),
    CONSTRAINT rp_set_members_fk1 FOREIGN KEY (pack_key, pack_version, manifest_sha256, payload_sha256) REFERENCES public.reference_pack_versions(pack_key, pack_version, manifest_sha256, payload_sha256) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_set_members_fk2 FOREIGN KEY (provenance_envelope_id, pack_key, pack_version) REFERENCES public.reference_pack_envelopes(envelope_id, pack_key, pack_version) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_set_members_pack_set_id_fk FOREIGN KEY (pack_set_id) REFERENCES public.reference_pack_sets(pack_set_id) ON UPDATE RESTRICT ON DELETE RESTRICT
);
REVOKE ALL ON TABLE public.reference_pack_set_members FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reference_pack_set_members TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_set_members TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_set_members FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_set_members TO cartulary_runtime, cartulary_recovery;
CREATE INDEX rp_set_members_envelope_idx ON public.reference_pack_set_members USING btree (provenance_envelope_id, pack_key, pack_version);
CREATE INDEX rp_set_members_version_idx ON public.reference_pack_set_members USING btree (pack_key, pack_version, manifest_sha256, payload_sha256);

CREATE TABLE public.reference_pack_version_pins (
    owner_kind text NOT NULL,
    owner_id text NOT NULL,
    pack_key text NOT NULL,
    pack_version text NOT NULL,
    envelope_id text NOT NULL,
    operation_id uuid NOT NULL,
    CONSTRAINT rp_version_pins_pk PRIMARY KEY (owner_kind, owner_id, pack_key, pack_version),
    CONSTRAINT rp_version_pins_envelope_fk FOREIGN KEY (envelope_id, pack_key, pack_version) REFERENCES public.reference_pack_envelopes(envelope_id, pack_key, pack_version) ON UPDATE RESTRICT ON DELETE RESTRICT,
    CONSTRAINT rp_version_pins_operation_fk FOREIGN KEY (operation_id) REFERENCES public.reference_pack_operations(operation_id) ON UPDATE RESTRICT ON DELETE RESTRICT
);
REVOKE ALL ON TABLE public.reference_pack_version_pins FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.reference_pack_version_pins TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reference_pack_version_pins TO cartulary_recovery;
REVOKE ALL ON TYPE public.reference_pack_version_pins FROM PUBLIC;
GRANT USAGE ON TYPE public.reference_pack_version_pins TO cartulary_runtime, cartulary_recovery;
CREATE INDEX rp_version_pins_envelope_idx ON public.reference_pack_version_pins USING btree (envelope_id, pack_key, pack_version);
CREATE INDEX rp_version_pins_operation_idx ON public.reference_pack_version_pins USING btree (operation_id);
CREATE INDEX rp_version_pins_version_idx ON public.reference_pack_version_pins USING btree (pack_key, pack_version);

-- +goose StatementBegin
CREATE FUNCTION public.reference_pack_attempt_guard()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$
BEGIN
    IF TG_OP = 'DELETE' OR OLD.completed_at IS NOT NULL THEN
        RAISE EXCEPTION 'immutable reference pack attempt' USING ERRCODE = '55000';
    END IF;
    IF ROW(NEW.attempt_id, NEW.operation_id, NEW.started_at) IS DISTINCT FROM ROW(OLD.attempt_id, OLD.operation_id, OLD.started_at) THEN
        RAISE EXCEPTION 'immutable reference pack execution identity' USING ERRCODE = '55000';
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.reference_pack_attempt_guard() FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.reference_pack_attempt_member_guard()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$
DECLARE terminal timestamptz;
BEGIN
    IF TG_OP='DELETE' THEN
        RAISE EXCEPTION 'immutable reference pack preparation' USING ERRCODE='55000';
    END IF;
    IF OLD.invalidated_content OR NOT NEW.invalidated_content
       OR (to_jsonb(NEW)-'invalidated_content'-'validation_summary_id') IS DISTINCT FROM (to_jsonb(OLD)-'invalidated_content'-'validation_summary_id') THEN
        RAISE EXCEPTION 'immutable reference pack preparation' USING ERRCODE='55000';
    END IF;
    SELECT completed_at INTO STRICT terminal FROM public.reference_pack_attempts WHERE attempt_id=OLD.attempt_id FOR UPDATE;
    IF terminal IS NOT NULL THEN
        RAISE EXCEPTION 'immutable reference pack terminal effect' USING ERRCODE='55000';
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.reference_pack_attempt_member_guard() FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.reference_pack_immutable_row()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$
BEGIN
    RAISE EXCEPTION 'immutable reference pack history' USING ERRCODE = '55000';
END $$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.reference_pack_immutable_row() FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.reference_pack_operation_guard()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$
BEGIN
    IF TG_OP = 'DELETE' OR OLD.terminal_at IS NOT NULL THEN
        RAISE EXCEPTION 'immutable reference pack operation' USING ERRCODE = '55000';
    END IF;
    IF ROW(NEW.operation_id, NEW.job_id, NEW.kind, NEW.actor_kind, NEW.actor_user_id, NEW.admitted_at, NEW.frozen_input)
       IS DISTINCT FROM ROW(OLD.operation_id, OLD.job_id, OLD.kind, OLD.actor_kind, OLD.actor_user_id, OLD.admitted_at, OLD.frozen_input) THEN
        RAISE EXCEPTION 'immutable reference pack admission' USING ERRCODE = '55000';
    END IF;
    RETURN NEW;
END $$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.reference_pack_operation_guard() FROM PUBLIC;

CREATE TRIGGER reference_pack_attempt_members_guard BEFORE DELETE OR UPDATE ON public.reference_pack_attempt_members FOR EACH ROW EXECUTE FUNCTION public.reference_pack_attempt_member_guard();

CREATE TRIGGER reference_pack_attempts_guard BEFORE DELETE OR UPDATE ON public.reference_pack_attempts FOR EACH ROW EXECUTE FUNCTION public.reference_pack_attempt_guard();

CREATE TRIGGER reference_pack_envelopes_immutable BEFORE DELETE OR UPDATE ON public.reference_pack_envelopes FOR EACH ROW EXECUTE FUNCTION public.reference_pack_immutable_row();

CREATE TRIGGER reference_pack_events_immutable BEFORE DELETE OR UPDATE ON public.reference_pack_events FOR EACH ROW EXECUTE FUNCTION public.reference_pack_immutable_row();

CREATE TRIGGER reference_pack_operation_dependency_keys_immutable BEFORE DELETE OR UPDATE ON public.reference_pack_operation_dependency_keys FOR EACH ROW EXECUTE FUNCTION public.reference_pack_immutable_row();

CREATE TRIGGER reference_pack_operation_keys_immutable BEFORE DELETE OR UPDATE ON public.reference_pack_operation_keys FOR EACH ROW EXECUTE FUNCTION public.reference_pack_immutable_row();

CREATE TRIGGER reference_pack_operation_members_immutable BEFORE DELETE OR UPDATE ON public.reference_pack_operation_members FOR EACH ROW EXECUTE FUNCTION public.reference_pack_immutable_row();

CREATE TRIGGER reference_pack_operation_repositories_immutable BEFORE DELETE OR UPDATE ON public.reference_pack_operation_repositories FOR EACH ROW EXECUTE FUNCTION public.reference_pack_immutable_row();

CREATE TRIGGER reference_pack_operations_guard BEFORE DELETE OR UPDATE ON public.reference_pack_operations FOR EACH ROW EXECUTE FUNCTION public.reference_pack_operation_guard();

CREATE TRIGGER reference_pack_portable_catalogs_immutable BEFORE DELETE OR UPDATE ON public.reference_pack_portable_catalogs FOR EACH ROW EXECUTE FUNCTION public.reference_pack_immutable_row();

CREATE TRIGGER reference_pack_portable_preparations_immutable BEFORE DELETE OR UPDATE ON public.reference_pack_portable_preparations FOR EACH ROW EXECUTE FUNCTION public.reference_pack_immutable_row();

CREATE TRIGGER reference_pack_portable_selections_immutable BEFORE DELETE OR UPDATE ON public.reference_pack_portable_selections FOR EACH ROW EXECUTE FUNCTION public.reference_pack_immutable_row();

CREATE TRIGGER reference_pack_release_bindings_immutable BEFORE DELETE OR UPDATE ON public.reference_pack_release_bindings FOR EACH ROW EXECUTE FUNCTION public.reference_pack_immutable_row();

CREATE TRIGGER reference_pack_roots_immutable BEFORE DELETE OR UPDATE ON public.reference_pack_roots FOR EACH ROW EXECUTE FUNCTION public.reference_pack_immutable_row();

CREATE TRIGGER reference_pack_set_members_immutable BEFORE DELETE OR UPDATE ON public.reference_pack_set_members FOR EACH ROW EXECUTE FUNCTION public.reference_pack_immutable_row();

CREATE TRIGGER reference_pack_sets_immutable BEFORE DELETE OR UPDATE ON public.reference_pack_sets FOR EACH ROW EXECUTE FUNCTION public.reference_pack_immutable_row();

CREATE TRIGGER reference_pack_versions_immutable BEFORE DELETE OR UPDATE ON public.reference_pack_versions FOR EACH ROW EXECUTE FUNCTION public.reference_pack_immutable_row();

-- These keys close a cycle of tables that refer to one another.
ALTER TABLE public.reference_pack_candidates ADD CONSTRAINT reference_pack_candidate_envelope_fk FOREIGN KEY (current_envelope_id, pack_key, pack_version) REFERENCES public.reference_pack_envelopes(envelope_id, pack_key, pack_version) ON UPDATE RESTRICT ON DELETE RESTRICT DEFERRABLE INITIALLY DEFERRED;
ALTER TABLE public.reference_pack_repositories ADD CONSTRAINT reference_pack_current_root_fk FOREIGN KEY (repository_id, root_version) REFERENCES public.reference_pack_roots(repository_id, root_version) ON UPDATE RESTRICT ON DELETE RESTRICT DEFERRABLE INITIALLY DEFERRED;

-- ==========================================================================
-- 12. Extensions, audit and collaboration
-- ==========================================================================

-- ---- Extensions ----

CREATE TABLE public.extension_job_cancellation_observations (
    cancellation_request_id text NOT NULL,
    job_id uuid NOT NULL,
    observed_at timestamp with time zone NOT NULL,
    observed_before_final_commit boolean NOT NULL,
    CONSTRAINT extension_job_cancellation_observations_pkey PRIMARY KEY (cancellation_request_id),
    CONSTRAINT extension_job_cancellation_observations_job_id_key UNIQUE (job_id),
    CONSTRAINT extension_job_cancellation_observations_job_id_fkey FOREIGN KEY (job_id) REFERENCES public.jobs(job_id) ON DELETE RESTRICT ON UPDATE NO ACTION,
    CONSTRAINT extension_job_cancellation_observations_id_ck CHECK (cancellation_request_id ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,159}$'::text),
    CONSTRAINT extension_job_cancellation_observations_precommit_ck CHECK (observed_before_final_commit)
);
REVOKE ALL ON TABLE public.extension_job_cancellation_observations FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.extension_job_cancellation_observations TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.extension_job_cancellation_observations TO cartulary_recovery;
REVOKE ALL ON TYPE public.extension_job_cancellation_observations FROM PUBLIC;

CREATE TABLE public.extension_job_commit_proofs (
    job_id uuid NOT NULL,
    owner_profile_id text NOT NULL,
    operation_kind text NOT NULL,
    final_commit_id text NOT NULL,
    idempotency_identity jsonb,
    normalized_request_sha256 text NOT NULL,
    terminal_result jsonb NOT NULL,
    terminal_result_sha256 text NOT NULL,
    resource_refs jsonb NOT NULL,
    audit_correlation_id text,
    committed_at timestamp with time zone NOT NULL,
    CONSTRAINT extension_job_commit_proofs_pkey PRIMARY KEY (job_id),
    CONSTRAINT extension_job_commit_proofs_final_commit_id_key UNIQUE (final_commit_id),
    CONSTRAINT extension_job_commit_proofs_job_id_fkey FOREIGN KEY (job_id) REFERENCES public.jobs(job_id) ON DELETE RESTRICT ON UPDATE NO ACTION,
    CONSTRAINT extension_job_commit_proofs_audit_ck CHECK (audit_correlation_id IS NULL OR audit_correlation_id ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,159}$'::text),
    CONSTRAINT extension_job_commit_proofs_commit_id_ck CHECK (final_commit_id ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,159}$'::text),
    CONSTRAINT extension_job_commit_proofs_operation_ck CHECK (operation_kind ~ '^[a-z][a-z0-9_.]{0,159}$'::text),
    CONSTRAINT extension_job_commit_proofs_profile_ck CHECK (owner_profile_id ~ '^[a-z][a-z0-9_]{0,127}$'::text),
    CONSTRAINT extension_job_commit_proofs_refs_ck CHECK (jsonb_typeof(resource_refs) = 'array'::text AND jsonb_array_length(resource_refs) <= 1024),
    CONSTRAINT extension_job_commit_proofs_request_digest_ck CHECK (normalized_request_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT extension_job_commit_proofs_result_ck CHECK (jsonb_typeof(terminal_result) = 'object'::text),
    CONSTRAINT extension_job_commit_proofs_result_digest_ck CHECK (terminal_result_sha256 ~ '^[0-9a-f]{64}$'::text)
);
REVOKE ALL ON TABLE public.extension_job_commit_proofs FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.extension_job_commit_proofs TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.extension_job_commit_proofs TO cartulary_recovery;
REVOKE ALL ON TYPE public.extension_job_commit_proofs FROM PUBLIC;

CREATE TABLE public.extension_staged_objects (
    staging_id text NOT NULL,
    owner_profile_id text NOT NULL,
    storage_identity text NOT NULL,
    expected_byte_size bigint,
    expected_sha256 text,
    staged_at timestamp with time zone NOT NULL,
    staging_expires_at timestamp with time zone NOT NULL,
    ready_at timestamp with time zone,
    published_at timestamp with time zone,
    abandoned_at timestamp with time zone,
    state text NOT NULL,
    delete_state text NOT NULL,
    delete_attempt_count integer NOT NULL,
    next_delete_attempt_at timestamp with time zone,
    last_delete_error_code text,
    operation_id text NOT NULL,
    reserved_resource_kind text,
    reserved_resource_id text,
    CONSTRAINT extension_staged_objects_pkey PRIMARY KEY (staging_id),
    CONSTRAINT extension_staged_objects_storage_identity_key UNIQUE (storage_identity),
    CONSTRAINT extension_staged_objects_attempt_count_ck CHECK (delete_attempt_count >= 0 AND delete_attempt_count <= 2147483647),
    CONSTRAINT extension_staged_objects_delete_state_ck CHECK (delete_state = ANY (ARRAY['not_applicable'::text, 'pending'::text, 'deleted'::text])),
    CONSTRAINT extension_staged_objects_digest_ck CHECK (expected_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT extension_staged_objects_error_code_ck CHECK (last_delete_error_code IS NULL OR last_delete_error_code ~ '^[A-Za-z][A-Za-z0-9_.:-]{0,127}$'::text),
    CONSTRAINT extension_staged_objects_expiry_ck CHECK (staging_expires_at = (staged_at + '24:00:00'::interval)),
    CONSTRAINT extension_staged_objects_id_ck CHECK (staging_id ~ '^[A-Za-z0-9][A-Za-z0-9_.:-]{0,159}$'::text),
    CONSTRAINT extension_staged_objects_operation_ck CHECK (octet_length(operation_id) BETWEEN 1 AND 512 AND operation_id !~ '[[:cntrl:]]'),
    CONSTRAINT extension_staged_objects_lifecycle_ck CHECK (state = 'allocated'::text AND ready_at IS NULL AND published_at IS NULL AND abandoned_at IS NULL AND delete_state = 'not_applicable'::text AND next_delete_attempt_at IS NULL AND last_delete_error_code IS NULL OR state = 'ready'::text AND ready_at IS NOT NULL AND published_at IS NULL AND abandoned_at IS NULL AND delete_state = 'not_applicable'::text AND next_delete_attempt_at IS NULL AND last_delete_error_code IS NULL OR state = 'published'::text AND ready_at IS NOT NULL AND published_at IS NOT NULL AND abandoned_at IS NULL AND delete_state = 'not_applicable'::text AND next_delete_attempt_at IS NULL AND last_delete_error_code IS NULL OR state = 'abandoned'::text AND ready_at IS NULL AND published_at IS NULL AND abandoned_at IS NOT NULL AND (delete_state = 'pending'::text AND next_delete_attempt_at IS NOT NULL OR delete_state = 'deleted'::text AND next_delete_attempt_at IS NULL AND last_delete_error_code IS NULL)),
    CONSTRAINT extension_staged_objects_profile_id_ck CHECK (owner_profile_id ~ '^[a-z][a-z0-9_]{0,127}$'::text),
    CONSTRAINT extension_staged_objects_resource_ck CHECK (
        (reserved_resource_kind IS NULL) = (reserved_resource_id IS NULL)
        AND (reserved_resource_kind IS NULL OR (reserved_resource_kind ~ '^[a-z][a-z0-9_]{0,127}$' AND octet_length(reserved_resource_id) BETWEEN 1 AND 512 AND reserved_resource_id !~ '[[:cntrl:]]'))
    ),
    CONSTRAINT extension_staged_objects_seal_ck CHECK (
        (expected_byte_size IS NULL) = (expected_sha256 IS NULL)
        AND (state NOT IN ('ready', 'published') OR expected_byte_size IS NOT NULL)
        AND (state <> 'allocated' OR expected_byte_size IS NULL)
    ),
    CONSTRAINT extension_staged_objects_size_ck CHECK (expected_byte_size >= 0),
    CONSTRAINT extension_staged_objects_state_ck CHECK (state = ANY (ARRAY['allocated'::text, 'ready'::text, 'published'::text, 'abandoned'::text])),
    CONSTRAINT extension_staged_objects_storage_identity_ck CHECK (octet_length(storage_identity) >= 1 AND octet_length(storage_identity) <= 512 AND storage_identity !~ '[[:cntrl:]]'::text)
);
REVOKE ALL ON TABLE public.extension_staged_objects FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.extension_staged_objects TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.extension_staged_objects TO cartulary_recovery;
REVOKE ALL ON TYPE public.extension_staged_objects FROM PUBLIC;
CREATE INDEX extension_staged_objects_cleanup_idx ON public.extension_staged_objects USING btree ((
CASE
    WHEN (state = ANY (ARRAY['allocated'::text, 'ready'::text])) THEN staging_expires_at
    WHEN ((state = 'abandoned'::text) AND (delete_state = 'pending'::text)) THEN next_delete_attempt_at
    ELSE NULL::timestamp with time zone
END), staging_id) WHERE ((state = ANY (ARRAY['allocated'::text, 'ready'::text])) OR ((state = 'abandoned'::text) AND (delete_state = 'pending'::text)));
CREATE INDEX extension_staged_objects_operation_idx ON public.extension_staged_objects USING btree (operation_id, owner_profile_id, staging_id);

CREATE TABLE public.extension_staged_object_references (
    staging_id text NOT NULL,
    owner_resource_kind text NOT NULL,
    owner_resource_id text NOT NULL,
    expected_byte_size bigint NOT NULL,
    expected_sha256 text NOT NULL,
    committed_at timestamp with time zone NOT NULL,
    CONSTRAINT extension_staged_object_references_pkey PRIMARY KEY (staging_id),
    CONSTRAINT extension_staged_object_references_staging_id_fkey FOREIGN KEY (staging_id) REFERENCES public.extension_staged_objects(staging_id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT extension_staged_object_references_digest_ck CHECK (expected_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT extension_staged_object_references_id_ck CHECK (octet_length(owner_resource_id) >= 1 AND octet_length(owner_resource_id) <= 512 AND owner_resource_id !~ '[[:cntrl:]]'::text),
    CONSTRAINT extension_staged_object_references_kind_ck CHECK (owner_resource_kind ~ '^[a-z][a-z0-9_]{0,127}$'::text),
    CONSTRAINT extension_staged_object_references_size_ck CHECK (expected_byte_size >= 0)
);
REVOKE ALL ON TABLE public.extension_staged_object_references FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.extension_staged_object_references TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.extension_staged_object_references TO cartulary_recovery;
REVOKE ALL ON TYPE public.extension_staged_object_references FROM PUBLIC;

CREATE TABLE public.extension_state_metadata (
    profile_id text NOT NULL,
    migration_lineage_id text NOT NULL,
    state_version integer NOT NULL,
    last_migration_id text,
    metadata_version integer NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    CONSTRAINT extension_state_metadata_pkey PRIMARY KEY (profile_id),
    CONSTRAINT extension_state_metadata_last_migration_ck CHECK (last_migration_id IS NULL OR last_migration_id ~ '^[a-z][a-z0-9_.]{0,159}$'::text),
    CONSTRAINT extension_state_metadata_lineage_ck CHECK (migration_lineage_id ~ '^[a-z][a-z0-9_.]{0,159}$'::text),
    CONSTRAINT extension_state_metadata_metadata_version_ck CHECK (metadata_version >= 1 AND metadata_version <= 2147483647),
    CONSTRAINT extension_state_metadata_profile_id_ck CHECK (profile_id ~ '^[a-z][a-z0-9_]{0,127}$'::text),
    CONSTRAINT extension_state_metadata_state_version_ck CHECK (state_version >= 1 AND state_version <= 2147483647),
    CONSTRAINT extension_state_metadata_time_ck CHECK (updated_at >= created_at)
);
REVOKE ALL ON TABLE public.extension_state_metadata FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.extension_state_metadata TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.extension_state_metadata TO cartulary_recovery;
REVOKE ALL ON TYPE public.extension_state_metadata FROM PUBLIC;

CREATE TABLE public.extension_migration_ledger (
    profile_id text NOT NULL,
    migration_lineage_id text NOT NULL,
    migration_id text NOT NULL,
    from_state_version integer NOT NULL,
    to_state_version integer NOT NULL,
    migration_definition_sha256 text NOT NULL,
    committed_at timestamp with time zone NOT NULL,
    resulting_state_version integer NOT NULL,
    CONSTRAINT extension_migration_ledger_pk PRIMARY KEY (profile_id, migration_lineage_id, from_state_version, to_state_version),
    CONSTRAINT extension_migration_ledger_migration_identity_uq UNIQUE (profile_id, migration_lineage_id, migration_id),
    CONSTRAINT extension_migration_ledger_metadata_fk FOREIGN KEY (profile_id) REFERENCES public.extension_state_metadata(profile_id) ON UPDATE NO ACTION ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED,
    CONSTRAINT extension_migration_ledger_digest_ck CHECK (migration_definition_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT extension_migration_ledger_lineage_ck CHECK (migration_lineage_id ~ '^[a-z][a-z0-9_.]{0,159}$'::text),
    CONSTRAINT extension_migration_ledger_migration_id_ck CHECK (migration_id ~ '^[a-z][a-z0-9_.]{0,159}$'::text),
    CONSTRAINT extension_migration_ledger_profile_id_ck CHECK (profile_id ~ '^[a-z][a-z0-9_]{0,127}$'::text),
    CONSTRAINT extension_migration_ledger_versions_ck CHECK (from_state_version >= 1 AND from_state_version <= 2147483646 AND to_state_version = (from_state_version + 1) AND resulting_state_version = to_state_version)
);
REVOKE ALL ON TABLE public.extension_migration_ledger FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.extension_migration_ledger TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.extension_migration_ledger TO cartulary_recovery;
REVOKE ALL ON TYPE public.extension_migration_ledger FROM PUBLIC;

-- ---- Administrative audit ----

CREATE TABLE public.administrative_audit_projections (
    audit_event_id uuid NOT NULL,
    scope_kind text NOT NULL,
    scope_id uuid,
    occurred_at timestamp with time zone NOT NULL,
    actor_kind text NOT NULL,
    actor_user_id uuid,
    source text NOT NULL,
    action_code text NOT NULL,
    target_kind text NOT NULL,
    target_id text,
    changes jsonb NOT NULL,
    reason_code text,
    CONSTRAINT administrative_audit_projections_pkey PRIMARY KEY (audit_event_id),
    CONSTRAINT administrative_audit_projections_raw_event_fkey FOREIGN KEY (audit_event_id) REFERENCES public.deployment_admin_audit_events(id) ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT administrative_audit_projections_action_scope_check CHECK (scope_kind = 'deployment'::text AND (action_code = ANY (ARRAY['account_preferences_updated'::text, 'auth_binding_created'::text, 'auth_binding_retired'::text, 'auth_binding_rotated'::text, 'backup_created'::text, 'bootstrap_admin_created'::text, 'deployment_admin_granted'::text, 'deployment_admin_revoked'::text, 'password_changed'::text, 'password_reset'::text, 'reference_pack_activation'::text, 'reference_pack_dependency_invalidation'::text, 'reference_pack_disablement'::text, 'reference_pack_exact_reimport'::text, 'reference_pack_import_admitted'::text, 'reference_pack_import_verification'::text, 'reference_pack_payload_invalidation'::text, 'reference_pack_profile_reconciliation'::text, 'reference_pack_refresh_admitted'::text, 'reference_pack_refresh_verification'::text, 'reference_pack_removal'::text, 'reference_pack_reverification'::text, 'reference_pack_reverify_admitted'::text, 'reference_pack_rollback_activation'::text, 'reference_pack_root_import'::text, 'reference_pack_safety_fallback'::text, 'reference_pack_sequence_rejection'::text, 'reference_pack_trust_root_rejection'::text, 'reference_pack_trust_root_update'::text, 'reference_pack_verification_completed'::text, 'restore_completed'::text, 'restore_failed'::text, 'restore_started'::text, 'restore_verification_completed'::text, 'sessions_revoked'::text, 'totp_enrollment_begun'::text, 'totp_enrollment_completed'::text, 'totp_reset'::text, 'user_created'::text, 'user_profile_updated'::text, 'user_status_changed'::text])) OR scope_kind = 'incident'::text AND (action_code = ANY (ARRAY['membership_created'::text, 'membership_deleted'::text, 'membership_role_changed'::text]))),
    CONSTRAINT administrative_audit_projections_actor_check CHECK (actor_kind = 'user'::text AND actor_user_id IS NOT NULL OR (actor_kind = ANY (ARRAY['system'::text, 'operator'::text])) AND actor_user_id IS NULL),
    CONSTRAINT administrative_audit_projections_changes_check CHECK (jsonb_typeof(changes) = 'array'::text AND jsonb_array_length(changes) > 0),
    CONSTRAINT administrative_audit_projections_scope_check CHECK (scope_kind = 'deployment'::text AND scope_id IS NULL OR scope_kind = 'incident'::text AND scope_id IS NOT NULL),
    CONSTRAINT administrative_audit_projections_source_check CHECK (source = ANY (ARRAY['ui'::text, 'api'::text, 'startup'::text, 'operator'::text, 'system'::text])),
    CONSTRAINT administrative_audit_projections_target_check CHECK (target_kind = 'account_preferences'::text AND target_id IS NOT NULL AND action_code = 'account_preferences_updated'::text OR target_kind = 'auth_binding'::text AND target_id IS NOT NULL AND (action_code = ANY (ARRAY['auth_binding_created'::text, 'auth_binding_retired'::text, 'auth_binding_rotated'::text])) OR target_kind = 'backup_set'::text AND target_id IS NOT NULL AND action_code = 'backup_created'::text OR target_kind = 'user'::text AND target_id IS NOT NULL AND (action_code = ANY (ARRAY['bootstrap_admin_created'::text, 'deployment_admin_granted'::text, 'deployment_admin_revoked'::text, 'password_changed'::text, 'password_reset'::text, 'sessions_revoked'::text, 'totp_enrollment_begun'::text, 'totp_enrollment_completed'::text, 'totp_reset'::text, 'user_created'::text, 'user_profile_updated'::text, 'user_status_changed'::text])) OR target_kind = 'incident_membership'::text AND target_id IS NOT NULL AND (action_code = ANY (ARRAY['membership_created'::text, 'membership_deleted'::text, 'membership_role_changed'::text])) OR target_kind = 'reference_pack_operation'::text AND target_id IS NOT NULL AND (action_code = ANY (ARRAY['reference_pack_activation'::text, 'reference_pack_dependency_invalidation'::text, 'reference_pack_disablement'::text, 'reference_pack_exact_reimport'::text, 'reference_pack_import_admitted'::text, 'reference_pack_import_verification'::text, 'reference_pack_payload_invalidation'::text, 'reference_pack_profile_reconciliation'::text, 'reference_pack_refresh_admitted'::text, 'reference_pack_refresh_verification'::text, 'reference_pack_removal'::text, 'reference_pack_reverification'::text, 'reference_pack_reverify_admitted'::text, 'reference_pack_rollback_activation'::text, 'reference_pack_root_import'::text, 'reference_pack_safety_fallback'::text, 'reference_pack_sequence_rejection'::text, 'reference_pack_trust_root_rejection'::text, 'reference_pack_trust_root_update'::text, 'reference_pack_verification_completed'::text])) OR target_kind = 'restore_operation'::text AND target_id IS NOT NULL AND (action_code = ANY (ARRAY['restore_completed'::text, 'restore_failed'::text, 'restore_started'::text, 'restore_verification_completed'::text])))
);
REVOKE ALL ON TABLE public.administrative_audit_projections FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.administrative_audit_projections TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.administrative_audit_projections TO cartulary_recovery;
REVOKE ALL ON TYPE public.administrative_audit_projections FROM PUBLIC;
CREATE INDEX administrative_audit_projections_deployment_page_idx ON public.administrative_audit_projections USING btree (occurred_at DESC, audit_event_id DESC) WHERE (scope_kind = 'deployment'::text);
CREATE INDEX administrative_audit_projections_filter_idx ON public.administrative_audit_projections USING btree (scope_kind, scope_id, actor_user_id, action_code, target_kind, target_id, occurred_at DESC, audit_event_id DESC);
CREATE INDEX administrative_audit_projections_incident_page_idx ON public.administrative_audit_projections USING btree (scope_id, occurred_at DESC, audit_event_id DESC) WHERE (scope_kind = 'incident'::text);

-- +goose StatementBegin
CREATE FUNCTION public.reject_administrative_audit_mutation()
 RETURNS trigger
 LANGUAGE plpgsql
 SET search_path = pg_catalog, public
AS $$
BEGIN
    RAISE EXCEPTION 'administrative audit rows are immutable' USING ERRCODE = '55000';
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.reject_administrative_audit_mutation() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.reject_administrative_audit_mutation() TO cartulary_runtime, cartulary_recovery;

CREATE TRIGGER administrative_audit_projections_immutable BEFORE DELETE OR UPDATE ON public.administrative_audit_projections FOR EACH ROW EXECUTE FUNCTION public.reject_administrative_audit_mutation();

CREATE TRIGGER deployment_admin_audit_events_immutable BEFORE DELETE OR UPDATE ON public.deployment_admin_audit_events FOR EACH ROW EXECUTE FUNCTION public.reject_administrative_audit_mutation();

-- ---- Collaboration ----

CREATE TABLE public.collaboration_event_intents (
    intent_id uuid DEFAULT gen_random_uuid() NOT NULL,
    intent_key text NOT NULL,
    incident_id uuid NOT NULL,
    event_family text NOT NULL,
    canonical_payload jsonb NOT NULL,
    source_change_set_id uuid,
    source_record_id uuid,
    source_row_version bigint,
    source_identity text NOT NULL,
    mutation_ordinal integer NOT NULL,
    dispatch_state text DEFAULT 'pending'::text NOT NULL,
    sequenced_event_id uuid,
    attempt_count integer DEFAULT 0 NOT NULL,
    next_attempt_at timestamp with time zone NOT NULL,
    sequenced_at timestamp with time zone,
    last_error_code text,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    CONSTRAINT collaboration_event_intents_pkey PRIMARY KEY (intent_id),
    CONSTRAINT collaboration_event_intents_intent_key_key UNIQUE (intent_key),
    CONSTRAINT collaboration_event_intents_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT collaboration_event_intents_attempt_ck CHECK (attempt_count >= 0 AND attempt_count <= 2147483647),
    CONSTRAINT collaboration_event_intents_dispatch_state_ck CHECK (dispatch_state = ANY (ARRAY['pending'::text, 'sequenced'::text])),
    CONSTRAINT collaboration_event_intents_error_ck CHECK (last_error_code IS NULL OR last_error_code ~ '^[a-z][a-z0-9_.-]{0,127}$'::text),
    CONSTRAINT collaboration_event_intents_family_ck CHECK (event_family = ANY (ARRAY['record_changed'::text, 'job_progress'::text, 'extension_resource_changed'::text])),
    CONSTRAINT collaboration_event_intents_key_ck CHECK (octet_length(intent_key) >= 1 AND octet_length(intent_key) <= 512 AND intent_key !~ '[[:cntrl:]]'::text),
    CONSTRAINT collaboration_event_intents_ordinal_ck CHECK (mutation_ordinal >= 0),
    CONSTRAINT collaboration_event_intents_payload_ck CHECK (jsonb_typeof(canonical_payload) = 'object'::text),
    CONSTRAINT collaboration_event_intents_payload_size_ck CHECK (octet_length(canonical_payload::text) <= 262144),
    CONSTRAINT collaboration_event_intents_row_version_ck CHECK (source_row_version IS NULL OR source_row_version >= 1),
    CONSTRAINT collaboration_event_intents_sequence_ck CHECK (dispatch_state = 'pending'::text AND sequenced_event_id IS NULL AND sequenced_at IS NULL OR dispatch_state = 'sequenced'::text AND sequenced_event_id IS NOT NULL AND sequenced_at IS NOT NULL),
    CONSTRAINT collaboration_event_intents_source_identity_ck CHECK (octet_length(source_identity) >= 1 AND octet_length(source_identity) <= 512 AND source_identity !~ '[[:cntrl:]]'::text),
    CONSTRAINT collaboration_event_intents_time_ck CHECK (updated_at >= created_at AND next_attempt_at >= created_at)
);
REVOKE ALL ON TABLE public.collaboration_event_intents FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.collaboration_event_intents TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.collaboration_event_intents TO cartulary_recovery;
REVOKE ALL ON TYPE public.collaboration_event_intents FROM PUBLIC;
CREATE INDEX collaboration_event_intents_incident_id_fk_idx ON public.collaboration_event_intents USING btree (incident_id);
CREATE INDEX idx_collaboration_event_intents_dispatch ON public.collaboration_event_intents USING btree (dispatch_state, next_attempt_at, created_at, intent_id) WHERE (dispatch_state = 'pending'::text);

CREATE TABLE public.collaboration_incident_stream_cursors (
    incident_id uuid NOT NULL,
    high_water_stream_seq bigint NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    failure_count integer DEFAULT 0 NOT NULL,
    quarantined_at timestamp with time zone,
    quarantine_reason text,
    CONSTRAINT collaboration_incident_stream_cursors_pkey PRIMARY KEY (incident_id),
    CONSTRAINT collaboration_incident_stream_cursors_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT collaboration_incident_stream_cursors_failure_count_ck CHECK (failure_count >= 0 AND failure_count <= 12),
    CONSTRAINT collaboration_incident_stream_cursors_high_water_ck CHECK (high_water_stream_seq >= 0),
    CONSTRAINT collaboration_incident_stream_cursors_quarantine_ck CHECK (quarantined_at IS NULL AND quarantine_reason IS NULL OR quarantined_at IS NOT NULL AND quarantine_reason ~ '^[a-z][a-z0-9_.-]{0,127}$'::text)
);
REVOKE ALL ON TABLE public.collaboration_incident_stream_cursors FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.collaboration_incident_stream_cursors TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.collaboration_incident_stream_cursors TO cartulary_recovery;
REVOKE ALL ON TYPE public.collaboration_incident_stream_cursors FROM PUBLIC;
CREATE INDEX idx_collaboration_incident_stream_quarantine ON public.collaboration_incident_stream_cursors USING btree (quarantined_at, incident_id) WHERE (quarantined_at IS NOT NULL);

CREATE TABLE public.collaboration_replay_events (
    event_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    stream_seq bigint NOT NULL,
    intent_key text NOT NULL,
    event_family text NOT NULL,
    canonical_payload jsonb NOT NULL,
    emitted_at timestamp with time zone NOT NULL,
    CONSTRAINT collaboration_replay_events_pkey PRIMARY KEY (event_id),
    CONSTRAINT collaboration_replay_events_incident_sequence_uq UNIQUE (incident_id, stream_seq),
    CONSTRAINT collaboration_replay_events_intent_key_key UNIQUE (intent_key),
    CONSTRAINT collaboration_replay_events_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT collaboration_replay_events_family_ck CHECK (event_family = ANY (ARRAY['record_changed'::text, 'job_progress'::text, 'extension_resource_changed'::text])),
    CONSTRAINT collaboration_replay_events_payload_ck CHECK (jsonb_typeof(canonical_payload) = 'object'::text),
    CONSTRAINT collaboration_replay_events_payload_size_ck CHECK (octet_length(canonical_payload::text) <= 262144),
    CONSTRAINT collaboration_replay_events_sequence_ck CHECK (stream_seq >= 1)
);
REVOKE ALL ON TABLE public.collaboration_replay_events FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.collaboration_replay_events TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.collaboration_replay_events TO cartulary_recovery;
REVOKE ALL ON TYPE public.collaboration_replay_events FROM PUBLIC;
CREATE INDEX idx_collaboration_replay_events_retention ON public.collaboration_replay_events USING btree (incident_id, emitted_at, stream_seq);

CREATE TABLE public.collaboration_resume_tokens (
    token_hash bytea NOT NULL,
    session_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    client_instance_id text NOT NULL,
    issued_at timestamp with time zone NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    CONSTRAINT collaboration_resume_tokens_pkey PRIMARY KEY (token_hash),
    CONSTRAINT collaboration_resume_tokens_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT collaboration_resume_tokens_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.user_sessions(id) ON DELETE CASCADE ON UPDATE NO ACTION,
    CONSTRAINT collaboration_resume_tokens_client_ck CHECK (octet_length(client_instance_id) >= 1 AND octet_length(client_instance_id) <= 256 AND client_instance_id !~ '[[:cntrl:]]'::text),
    CONSTRAINT collaboration_resume_tokens_expiry_ck CHECK (expires_at > issued_at),
    CONSTRAINT collaboration_resume_tokens_hash_ck CHECK (octet_length(token_hash) = 32)
);
REVOKE ALL ON TABLE public.collaboration_resume_tokens FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.collaboration_resume_tokens TO cartulary_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.collaboration_resume_tokens TO cartulary_recovery;
REVOKE ALL ON TYPE public.collaboration_resume_tokens FROM PUBLIC;
CREATE INDEX collaboration_resume_tokens_incident_id_fk_idx ON public.collaboration_resume_tokens USING btree (incident_id);
CREATE INDEX collaboration_resume_tokens_session_id_fk_idx ON public.collaboration_resume_tokens USING btree (session_id);
CREATE INDEX idx_collaboration_resume_tokens_expiry ON public.collaboration_resume_tokens USING btree (expires_at);

-- +goose Down
-- The first migration has no way back. Discard the database and create a new one.
-- +goose StatementBegin
DO $$
BEGIN
    RAISE EXCEPTION USING
        ERRCODE = '0A000',
        MESSAGE = 'schema_baseline_down_refused';
END;
$$;
-- +goose StatementEnd
