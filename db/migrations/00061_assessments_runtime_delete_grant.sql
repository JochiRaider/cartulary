-- +goose Up
-- The serving role inserts, reads and updates assessments and deletes none. A
-- removed assessment is tombstoned and kept, so its history entry can restore
-- it. The role gives up DELETE on the table, so the database refuses a delete
-- that no statement of the owner issues. A record or incident delete still
-- removes its rows through ON DELETE CASCADE, which runs with the table
-- owner's privileges. Recovery keeps its full authority.
REVOKE DELETE ON TABLE public.assessments FROM cartulary_runtime;

-- +goose Down
GRANT DELETE ON TABLE public.assessments TO cartulary_runtime;
