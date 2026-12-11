-- +goose Up
-- The operator recovery journal is deployment-local recovery metadata: backup
-- capture excludes it, and restore and restore-verification reset never read
-- or write it, so its rows are only appended. The Recovery role keeps SELECT
-- and INSERT.
REVOKE UPDATE, DELETE, TRUNCATE ON TABLE public.operator_recovery_journal FROM cartulary_recovery;

-- Every published backup set gets a candidate-register row, the ownership
-- proof that prune's sweep relies on. A set published before the register
-- existed has none, so it gets one here: its own backup_set_id stands in for
-- the operation ID, which nothing reads, and its created_at for the
-- allocation time.
INSERT INTO public.recovery_backup_candidates (backup_set_id, operation_id, allocated_at)
SELECT published.backup_set_id, published.backup_set_id, published.created_at
FROM public.backup_sets AS published
WHERE NOT EXISTS (
    SELECT 1
    FROM public.recovery_backup_candidates AS candidate
    WHERE candidate.backup_set_id = published.backup_set_id
);

-- +goose Down
-- The grant returns as it was. The register rows inserted above stay: each
-- names a published set, which every register row for a published set does,
-- and the register is append-only for the Recovery role.
GRANT UPDATE, DELETE, TRUNCATE ON TABLE public.operator_recovery_journal TO cartulary_recovery;
