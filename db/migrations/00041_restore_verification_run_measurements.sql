-- +goose Up
-- A restore verification run recorded three measurements of the restored
-- target that nothing reads: the summed row count of the required tables, and
-- the count and digest of the restored Evidence blobs. The two counts were
-- integer columns, so a restore beyond that range could not record its run.
-- The backup's integrity manifest binds each unit's row count and each object
-- hash, and restore checks both, so the run keeps its state, its verification
-- basis and its failure details.
ALTER TABLE public.restore_verification_runs DROP COLUMN authoritative_row_count;
ALTER TABLE public.restore_verification_runs DROP COLUMN blob_hashes_sha256;
ALTER TABLE public.restore_verification_runs DROP COLUMN blob_count;

-- +goose Down
-- The columns return as they were declared, nullable. Their values were
-- recorded nowhere else, so they return empty.
ALTER TABLE public.restore_verification_runs ADD COLUMN authoritative_row_count integer;
ALTER TABLE public.restore_verification_runs ADD COLUMN blob_hashes_sha256 text;
ALTER TABLE public.restore_verification_runs ADD COLUMN blob_count integer;
