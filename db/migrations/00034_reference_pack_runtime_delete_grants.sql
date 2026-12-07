-- +goose Up
-- The serving role inserts, reads and updates these tables and deletes from
-- none of them. An attempt, the condition of a version, the current set, the
-- revision of a key, trust metadata, a stored object, an operation, the usage
-- revision of a key and a repository are changed in place and kept. The role
-- gives up DELETE on each table, so the database refuses a delete that no
-- statement of the owner issues. Recovery keeps its full authority.
REVOKE DELETE ON TABLE public.reference_pack_attempts FROM cartulary_runtime;
REVOKE DELETE ON TABLE public.reference_pack_candidates FROM cartulary_runtime;
REVOKE DELETE ON TABLE public.reference_pack_current_set FROM cartulary_runtime;
REVOKE DELETE ON TABLE public.reference_pack_key_state FROM cartulary_runtime;
REVOKE DELETE ON TABLE public.reference_pack_metadata_versions FROM cartulary_runtime;
REVOKE DELETE ON TABLE public.reference_pack_objects FROM cartulary_runtime;
REVOKE DELETE ON TABLE public.reference_pack_operations FROM cartulary_runtime;
REVOKE DELETE ON TABLE public.reference_pack_registry_usage FROM cartulary_runtime;
REVOKE DELETE ON TABLE public.reference_pack_repositories FROM cartulary_runtime;

-- +goose Down
GRANT DELETE ON TABLE public.reference_pack_repositories TO cartulary_runtime;
GRANT DELETE ON TABLE public.reference_pack_registry_usage TO cartulary_runtime;
GRANT DELETE ON TABLE public.reference_pack_operations TO cartulary_runtime;
GRANT DELETE ON TABLE public.reference_pack_objects TO cartulary_runtime;
GRANT DELETE ON TABLE public.reference_pack_metadata_versions TO cartulary_runtime;
GRANT DELETE ON TABLE public.reference_pack_key_state TO cartulary_runtime;
GRANT DELETE ON TABLE public.reference_pack_current_set TO cartulary_runtime;
GRANT DELETE ON TABLE public.reference_pack_candidates TO cartulary_runtime;
GRANT DELETE ON TABLE public.reference_pack_attempts TO cartulary_runtime;
