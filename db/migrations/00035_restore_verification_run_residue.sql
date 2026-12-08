-- +goose Up
-- A restore verification run repeated the PostgreSQL artifact digest of its
-- backup set twice and counted five Revisions tables that Recovery named in
-- raw SQL. The backup set keeps the digest and the verification basis binds
-- it. The authoritative row count already covers every table that the frozen
-- recovery-state catalog requires, so the run keeps that count and the blob
-- digest and count.
ALTER TABLE public.restore_verification_runs DROP COLUMN authoritative_rows_sha256;
ALTER TABLE public.restore_verification_runs DROP COLUMN change_sets_sha256;
ALTER TABLE public.restore_verification_runs DROP COLUMN change_set_row_count;

-- +goose Down
-- The columns return as they were declared, nullable. A verified run takes the
-- artifact digest of its backup set for both digests, as the writer recorded
-- them. The Revisions count is recorded nowhere else, so it returns empty.
ALTER TABLE public.restore_verification_runs ADD COLUMN authoritative_rows_sha256 text;
ALTER TABLE public.restore_verification_runs ADD COLUMN change_sets_sha256 text;
ALTER TABLE public.restore_verification_runs ADD COLUMN change_set_row_count integer;
UPDATE public.restore_verification_runs AS run
SET authoritative_rows_sha256 = backup.postgres_artifact_sha256,
    change_sets_sha256 = backup.postgres_artifact_sha256
FROM public.backup_sets AS backup
WHERE backup.backup_set_id = run.backup_set_id
  AND run.verification_state = 'verified';
