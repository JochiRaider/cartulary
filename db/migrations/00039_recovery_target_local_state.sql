-- +goose Up
-- Recovery keeps its target-local state in the target database, beside the
-- target state singleton, instead of in the backup root. Restore, verification
-- reset and backup capture never read or write these tables.
--
-- The marker singleton holds the current restore target marker document and
-- its target generation. The migration seeds it unissued, so Recovery only
-- reads and updates it, as it does the target state singleton.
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
REVOKE ALL ON TYPE public.recovery_target_marker FROM PUBLIC;
GRANT SELECT, UPDATE ON TABLE public.recovery_target_marker TO cartulary_recovery;

INSERT INTO public.recovery_target_marker (singleton) VALUES (true);

-- The portable restore journal holds each portable restore's sealed intent and
-- terminal record, once each. Recovery only reads and appends.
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
REVOKE ALL ON TYPE public.recovery_portable_journal FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.recovery_portable_journal TO cartulary_recovery;

-- The journal admits the backup disposal operation.
ALTER TABLE public.operator_recovery_journal DROP CONSTRAINT operator_recovery_journal_operation_check;
ALTER TABLE public.operator_recovery_journal ADD CONSTRAINT operator_recovery_journal_operation_check CHECK (operation = ANY (ARRAY['backup_create'::text, 'backup_prune'::text, 'backup_export_latest'::text, 'restore_latest'::text, 'restore_bundle'::text, 'restore_verify_latest'::text, 'restore_verify_due'::text]));

-- +goose Down
-- A journal that already holds a backup_prune record cannot take back the
-- earlier operation list, and the rollback fails instead of deleting evidence.
ALTER TABLE public.operator_recovery_journal DROP CONSTRAINT operator_recovery_journal_operation_check;
ALTER TABLE public.operator_recovery_journal ADD CONSTRAINT operator_recovery_journal_operation_check CHECK (operation = ANY (ARRAY['backup_create'::text, 'backup_export_latest'::text, 'restore_latest'::text, 'restore_bundle'::text, 'restore_verify_latest'::text, 'restore_verify_due'::text]));
DROP TABLE public.recovery_portable_journal;
DROP TABLE public.recovery_target_marker;
