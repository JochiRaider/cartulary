-- +goose Up
-- The serving role inserts, reads and updates links and tags and deletes from
-- neither table. A removed link or tag is tombstoned and kept, so its history
-- entry can restore it. The role gives up DELETE on both tables, so the
-- database refuses a delete that no statement of the owner issues. A record or
-- incident delete still removes its rows through ON DELETE CASCADE, which runs
-- with the table owner's privileges. Recovery keeps its full authority.
REVOKE DELETE ON TABLE public.record_links FROM cartulary_runtime;
REVOKE DELETE ON TABLE public.record_tags FROM cartulary_runtime;

-- +goose Down
GRANT DELETE ON TABLE public.record_tags TO cartulary_runtime;
GRANT DELETE ON TABLE public.record_links TO cartulary_runtime;
