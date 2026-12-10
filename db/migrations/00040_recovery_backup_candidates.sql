-- +goose Up
-- The candidate register records each backup_set_id that backup_create
-- allocates in this database, in the transaction that records the
-- operation's admission. Prune removes unpublished backup artifacts only under
-- an ID this register holds. Like the target-local control tables, backup
-- capture, restore and verification reset never read or write it, so a
-- restored database never inherits another database's candidates. Recovery
-- only reads and appends; rows are never updated or deleted.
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
REVOKE ALL ON TYPE public.recovery_backup_candidates FROM PUBLIC;
GRANT SELECT, INSERT ON TABLE public.recovery_backup_candidates TO cartulary_recovery;

-- +goose Down
DROP TABLE public.recovery_backup_candidates;
