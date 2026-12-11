-- +goose Up
-- A published backup set must name a backup_set_id that this database's
-- candidate register holds, so the register proves ownership of every
-- published set's artifacts. Register rows are never deleted, and the
-- primary key of backup_sets covers this key.
ALTER TABLE public.backup_sets
    ADD CONSTRAINT backup_sets_backup_set_id_candidate_fkey
    FOREIGN KEY (backup_set_id) REFERENCES public.recovery_backup_candidates (backup_set_id)
    ON UPDATE RESTRICT ON DELETE RESTRICT;

-- +goose Down
ALTER TABLE public.backup_sets DROP CONSTRAINT backup_sets_backup_set_id_candidate_fkey;
