-- +goose Up
-- Columns that the owner wrote and nothing read. Each index row repeated its
-- lookup keys, which every reader takes from reference_pack_lookup_keys. The
-- current set stored whether the profile was claimed, a set stored its first
-- operation, and a generation stored three row counts that are checked
-- against the manifest before the generation is marked complete. An object's
-- generation was 1 until the object became unavailable, so it repeated the
-- available flag.
ALTER TABLE public.reference_pack_indexes DROP COLUMN lookup_keys;
ALTER TABLE public.reference_pack_current_set DROP COLUMN profile_claimed;
ALTER TABLE public.reference_pack_sets DROP CONSTRAINT rp_sets_first_operation_id_fk;
DROP INDEX public.rp_sets_operation_idx;
ALTER TABLE public.reference_pack_sets DROP COLUMN first_operation_id;
ALTER TABLE public.reference_pack_index_generations DROP CONSTRAINT rp_index_generations_ck3;
ALTER TABLE public.reference_pack_index_generations DROP CONSTRAINT rp_index_generations_ck4;
ALTER TABLE public.reference_pack_index_generations DROP CONSTRAINT rp_index_generations_ck5;
ALTER TABLE public.reference_pack_index_generations DROP COLUMN entry_count;
ALTER TABLE public.reference_pack_index_generations DROP COLUMN object_count;
ALTER TABLE public.reference_pack_index_generations DROP COLUMN relationship_count;
ALTER TABLE public.reference_pack_objects DROP CONSTRAINT rp_objects_ck3;
ALTER TABLE public.reference_pack_objects DROP COLUMN generation;

-- An object reference is owned by a version, an envelope or an operation. The
-- earlier constraint also admitted 'backup' and 'release', which no writer
-- stores. Adding the narrower constraint validates every stored row.
ALTER TABLE public.reference_pack_object_refs DROP CONSTRAINT rp_object_refs_ck1;
ALTER TABLE public.reference_pack_object_refs ADD CONSTRAINT rp_object_refs_ck1 CHECK (owner_kind = ANY (ARRAY['version'::text, 'envelope'::text, 'operation'::text]));

-- The serving role inserts and reads lookup keys and pins and never changes
-- one, so those tables become append-only for it. Lookup keys leave with
-- their index row through the foreign key, which needs no grant. The role
-- inserts, reads and deletes index rows and never updates one.
REVOKE UPDATE ON TABLE public.reference_pack_indexes FROM cartulary_runtime;
REVOKE UPDATE, DELETE ON TABLE public.reference_pack_lookup_keys FROM cartulary_runtime;
REVOKE UPDATE, DELETE ON TABLE public.reference_pack_pins FROM cartulary_runtime;
REVOKE UPDATE, DELETE ON TABLE public.reference_pack_version_pins FROM cartulary_runtime;

-- The collection sweep asks, for each stored object, whether an envelope names
-- it as its container, and it reads the operations that are not terminal. Both
-- now follow an index, so the sweep's cost follows live state and not history.
CREATE INDEX rp_envelopes_container_idx ON public.reference_pack_envelopes USING btree (container_ref);
CREATE INDEX rp_operations_open_idx ON public.reference_pack_operations USING btree (operation_id) WHERE terminal_at IS NULL;

-- +goose Down
DROP INDEX public.rp_operations_open_idx;
DROP INDEX public.rp_envelopes_container_idx;

GRANT UPDATE, DELETE ON TABLE public.reference_pack_version_pins TO cartulary_runtime;
GRANT UPDATE, DELETE ON TABLE public.reference_pack_pins TO cartulary_runtime;
GRANT UPDATE, DELETE ON TABLE public.reference_pack_lookup_keys TO cartulary_runtime;
GRANT UPDATE ON TABLE public.reference_pack_indexes TO cartulary_runtime;

ALTER TABLE public.reference_pack_object_refs DROP CONSTRAINT rp_object_refs_ck1;
ALTER TABLE public.reference_pack_object_refs ADD CONSTRAINT rp_object_refs_ck1 CHECK (owner_kind = ANY (ARRAY['version'::text, 'envelope'::text, 'operation'::text, 'backup'::text, 'release'::text]));

-- The columns return as they were declared. A generation follows from the
-- available flag, the counts and the claimed flag take their old defaults, and
-- an index row takes an empty key list, because nothing read the stored one.
-- The first operation of a set is recorded nowhere else, so that column
-- returns only while the table holds no set.
ALTER TABLE public.reference_pack_objects ADD COLUMN generation bigint;
UPDATE public.reference_pack_objects SET generation = CASE WHEN available THEN 1 ELSE 2 END;
ALTER TABLE public.reference_pack_objects ALTER COLUMN generation SET NOT NULL;
ALTER TABLE public.reference_pack_objects ADD CONSTRAINT rp_objects_ck3 CHECK (generation > 0);
ALTER TABLE public.reference_pack_index_generations ADD COLUMN entry_count bigint DEFAULT 0 NOT NULL;
ALTER TABLE public.reference_pack_index_generations ADD COLUMN object_count bigint DEFAULT 0 NOT NULL;
ALTER TABLE public.reference_pack_index_generations ADD COLUMN relationship_count bigint DEFAULT 0 NOT NULL;
ALTER TABLE public.reference_pack_index_generations ADD CONSTRAINT rp_index_generations_ck3 CHECK (entry_count >= 0 AND entry_count <= 2000000);
ALTER TABLE public.reference_pack_index_generations ADD CONSTRAINT rp_index_generations_ck4 CHECK (object_count >= 0 AND object_count <= 2000000);
ALTER TABLE public.reference_pack_index_generations ADD CONSTRAINT rp_index_generations_ck5 CHECK (relationship_count >= 0 AND relationship_count <= 5000000);
ALTER TABLE public.reference_pack_sets ADD COLUMN first_operation_id uuid NOT NULL;
ALTER TABLE public.reference_pack_sets ADD CONSTRAINT rp_sets_first_operation_id_fk FOREIGN KEY (first_operation_id) REFERENCES public.reference_pack_operations(operation_id) ON UPDATE RESTRICT ON DELETE RESTRICT;
CREATE INDEX rp_sets_operation_idx ON public.reference_pack_sets USING btree (first_operation_id);
ALTER TABLE public.reference_pack_current_set ADD COLUMN profile_claimed boolean DEFAULT false NOT NULL;
ALTER TABLE public.reference_pack_indexes ADD COLUMN lookup_keys bytea DEFAULT '\x5b5d'::bytea NOT NULL;
ALTER TABLE public.reference_pack_indexes ALTER COLUMN lookup_keys DROP DEFAULT;
