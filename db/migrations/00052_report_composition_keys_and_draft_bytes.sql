-- +goose Up
-- The database refuses what Report Composition never does, keeps no index or
-- foreign key that no query or rule needs, and stores a draft as the module
-- encodes it.

-- A release binds at most one composition version, so the release is the
-- key. The key fails, and nothing changes, if a release has two bindings. The
-- release lookup index is the key's prefix.
DROP INDEX public.report_composition_release_bindings_release_lookup_idx;
ALTER TABLE public.report_composition_release_bindings DROP CONSTRAINT report_composition_release_bindings_pkey;
ALTER TABLE public.report_composition_release_bindings ADD CONSTRAINT report_composition_release_bindings_pkey PRIMARY KEY (release_id);

-- The runtime retires a composition and never deletes one. A delete would
-- cascade to its versions and preview attempts.
REVOKE DELETE ON TABLE public.report_compositions FROM cartulary_runtime;

-- A preview attempt's composition foreign key already ties it to the
-- composition's incident.
ALTER TABLE public.report_composition_preview_attempts DROP CONSTRAINT report_composition_preview_attempts_incident_id_fkey;

-- A draft is one document of its three arrays, stored as bytes as versions
-- and preview sources are. jsonb reorders members and cannot hold U+0000.
-- Existing drafts keep their content in jsonb's text form, which the module
-- reads; their next update stores the canonical form.
ALTER TABLE public.report_compositions ADD COLUMN canonical_draft_bytes bytea;
UPDATE public.report_compositions
   SET canonical_draft_bytes = convert_to(jsonb_build_object('authored_texts', authored_texts, 'deck_ops', deck_ops, 'diagram_decls', diagram_decls)::text, 'UTF8');
ALTER TABLE public.report_compositions ALTER COLUMN canonical_draft_bytes SET NOT NULL;
ALTER TABLE public.report_compositions ADD CONSTRAINT report_compositions_canonical_draft_bytes_ck CHECK (octet_length(canonical_draft_bytes) > 0);
ALTER TABLE public.report_compositions DROP CONSTRAINT report_compositions_authored_texts_array_ck, DROP CONSTRAINT report_compositions_deck_ops_array_ck, DROP CONSTRAINT report_compositions_diagram_decls_array_ck;
ALTER TABLE public.report_compositions DROP COLUMN deck_ops, DROP COLUMN diagram_decls, DROP COLUMN authored_texts;

-- The list orders by retirement, then template identity in code point order,
-- then composition id. An index orders a query only when its expressions and
-- collations match the query's. It follows the column drops, which the
-- migration key checker refuses while an expression index is on the table.
DROP INDEX public.report_compositions_incident_lookup_idx;
CREATE INDEX report_compositions_list_order_idx ON public.report_compositions USING btree (incident_id, (retired_at IS NOT NULL), template_id COLLATE "C", template_version COLLATE "C", composition_id);

-- +goose Down
-- Every object returns as it was declared; the three draft columns return at
-- the end of the table. The Down fails, and changes nothing, if a draft holds
-- a character jsonb cannot store.
ALTER TABLE public.report_compositions
    ADD COLUMN deck_ops jsonb DEFAULT '[]'::jsonb NOT NULL,
    ADD COLUMN diagram_decls jsonb DEFAULT '[]'::jsonb NOT NULL,
    ADD COLUMN authored_texts jsonb DEFAULT '[]'::jsonb NOT NULL;
UPDATE public.report_compositions
   SET deck_ops = convert_from(canonical_draft_bytes, 'UTF8')::jsonb -> 'deck_ops',
       diagram_decls = convert_from(canonical_draft_bytes, 'UTF8')::jsonb -> 'diagram_decls',
       authored_texts = convert_from(canonical_draft_bytes, 'UTF8')::jsonb -> 'authored_texts';
ALTER TABLE public.report_compositions ADD CONSTRAINT report_compositions_authored_texts_array_ck CHECK (jsonb_typeof(authored_texts) = 'array'::text);
ALTER TABLE public.report_compositions ADD CONSTRAINT report_compositions_deck_ops_array_ck CHECK (jsonb_typeof(deck_ops) = 'array'::text);
ALTER TABLE public.report_compositions ADD CONSTRAINT report_compositions_diagram_decls_array_ck CHECK (jsonb_typeof(diagram_decls) = 'array'::text);
ALTER TABLE public.report_compositions DROP COLUMN canonical_draft_bytes;

DROP INDEX public.report_compositions_list_order_idx;
CREATE INDEX report_compositions_incident_lookup_idx ON public.report_compositions USING btree (incident_id, retired_at NULLS FIRST, template_id, template_version, composition_id);

ALTER TABLE public.report_composition_preview_attempts ADD CONSTRAINT report_composition_preview_attempts_incident_id_fkey FOREIGN KEY (incident_id) REFERENCES public.incidents(id) ON DELETE CASCADE ON UPDATE NO ACTION;

GRANT DELETE ON TABLE public.report_compositions TO cartulary_runtime;

ALTER TABLE public.report_composition_release_bindings DROP CONSTRAINT report_composition_release_bindings_pkey;
ALTER TABLE public.report_composition_release_bindings ADD CONSTRAINT report_composition_release_bindings_pkey PRIMARY KEY (composition_id, composition_version, release_id);
CREATE INDEX report_composition_release_bindings_release_lookup_idx ON public.report_composition_release_bindings USING btree (release_id, composition_id, composition_version);
