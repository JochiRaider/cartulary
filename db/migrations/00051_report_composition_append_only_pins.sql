-- +goose Up
-- The database refuses what Report Composition never does: rewrite a
-- retained version, attach two previews to one render Job, or pin a digest
-- the version does not have.
--
-- A resource's client_txn_id was written at creation and read by nothing;
-- the create receipt in route_idempotency is the replay authority.
ALTER TABLE public.report_compositions DROP COLUMN client_txn_id;

-- No statement reads preview attempts by composition and creation time, and
-- the incident foreign key is covered by the (incident_id, composition_id)
-- index.
DROP INDEX public.report_composition_preview_attempts_composition_lookup_idx;
DROP INDEX public.report_composition_preview_attempts_incident_id_fk_idx;

-- A render Job renders one preview attempt. The creation fails, and nothing
-- changes, if two attempts already share one.
DROP INDEX public.report_composition_preview_attempts_render_attempt_id_fk_idx;
CREATE UNIQUE INDEX report_composition_preview_attempts_render_attempt_uidx ON public.report_composition_preview_attempts USING btree (render_attempt_id);

-- A release binding pins a version and the digest that version has. The
-- constraint fails, and nothing changes, if a binding names another digest.
ALTER TABLE public.report_composition_release_bindings DROP CONSTRAINT report_composition_release_bi_composition_id_composition_v_fkey;
CREATE INDEX report_composition_release_bindings_version_digest_fk_idx ON public.report_composition_release_bindings USING btree (composition_id, composition_version, composition_sha256);
ALTER TABLE public.report_composition_release_bindings ADD CONSTRAINT report_composition_release_bindings_version_digest_fkey FOREIGN KEY (composition_id, composition_version, composition_sha256) REFERENCES public.report_composition_versions(composition_id, composition_version, composition_sha256) ON DELETE RESTRICT ON UPDATE NO ACTION;

-- The runtime appends versions, preview attempts and release bindings and
-- never changes or removes one. Recovery keeps its authority.
REVOKE UPDATE, DELETE ON TABLE public.report_composition_versions FROM cartulary_runtime;
REVOKE UPDATE, DELETE ON TABLE public.report_composition_preview_attempts FROM cartulary_runtime;
REVOKE UPDATE, DELETE ON TABLE public.report_composition_release_bindings FROM cartulary_runtime;

-- +goose Down
-- Every object returns as it was declared. client_txn_id returns at the end
-- of the table, empty, because its values are gone.
GRANT UPDATE, DELETE ON TABLE public.report_composition_release_bindings TO cartulary_runtime;
GRANT UPDATE, DELETE ON TABLE public.report_composition_preview_attempts TO cartulary_runtime;
GRANT UPDATE, DELETE ON TABLE public.report_composition_versions TO cartulary_runtime;

ALTER TABLE public.report_composition_release_bindings DROP CONSTRAINT report_composition_release_bindings_version_digest_fkey;
DROP INDEX public.report_composition_release_bindings_version_digest_fk_idx;
ALTER TABLE public.report_composition_release_bindings ADD CONSTRAINT report_composition_release_bi_composition_id_composition_v_fkey FOREIGN KEY (composition_id, composition_version) REFERENCES public.report_composition_versions(composition_id, composition_version) ON DELETE RESTRICT ON UPDATE NO ACTION;

DROP INDEX public.report_composition_preview_attempts_render_attempt_uidx;
CREATE INDEX report_composition_preview_attempts_render_attempt_id_fk_idx ON public.report_composition_preview_attempts USING btree (render_attempt_id);

CREATE INDEX report_composition_preview_attempts_incident_id_fk_idx ON public.report_composition_preview_attempts USING btree (incident_id);
CREATE INDEX report_composition_preview_attempts_composition_lookup_idx ON public.report_composition_preview_attempts USING btree (composition_id, created_at DESC, preview_attempt_id);

ALTER TABLE public.report_compositions ADD COLUMN client_txn_id text;
UPDATE public.report_compositions SET client_txn_id = '';
ALTER TABLE public.report_compositions ALTER COLUMN client_txn_id SET NOT NULL;
