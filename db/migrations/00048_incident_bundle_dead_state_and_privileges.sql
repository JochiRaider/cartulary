-- +goose Up
-- Incident Bundles stored state that nothing reads, and runtime privileges
-- that no statement uses.
--
-- incident_bundle_manifest_files repeated each export's member list, which the
-- archive's manifest.json already holds; nothing read it. An export descriptor
-- kept its actor, which the owning Job and its payload row already name, and a
-- creation time equal to exported_at. An imported actor kept a local user that
-- was always null: storage for an actor-mapping alternative that nothing
-- implements. Three indexes served no statement, and each foreign key they
-- covered keeps a composite index that leads with incident_id.
DROP TABLE public.incident_bundle_manifest_files;

DROP INDEX public.incident_bundle_exports_exported_by_user_id_fk_idx;
ALTER TABLE public.incident_bundle_exports DROP CONSTRAINT incident_bundle_exports_exported_by_user_id_fkey;
ALTER TABLE public.incident_bundle_exports DROP COLUMN exported_by_user_id;
ALTER TABLE public.incident_bundle_exports DROP COLUMN created_at;

DROP INDEX public.incident_bundle_imported_actors_local_user_id_fk_idx;
ALTER TABLE public.incident_bundle_imported_actors DROP CONSTRAINT incident_bundle_imported_actors_local_user_id_fkey;
ALTER TABLE public.incident_bundle_imported_actors DROP COLUMN local_user_id;

DROP INDEX public.incident_bundle_exports_incident_lookup_idx;
DROP INDEX public.incident_bundle_job_payloads_incident_id_fk_idx;
DROP INDEX public.incident_bundle_imported_attributions_actor_idx;

-- Reconciliation reads the payload rows that still name a staged upload every
-- minute. Only in-flight imports hold one, so the index stays small.
CREATE INDEX incident_bundle_job_payloads_staging_ref_idx ON public.incident_bundle_job_payloads USING btree (bundle_staging_ref) WHERE bundle_staging_ref IS NOT NULL;

-- The runtime appends imported actors and never changes them. It appends
-- imported attributions, and the mutation trigger removes a retired one. It
-- appends export descriptors, and retention removes an expired one.
REVOKE UPDATE, DELETE ON TABLE public.incident_bundle_imported_actors FROM cartulary_runtime;
REVOKE UPDATE ON TABLE public.incident_bundle_imported_attributions FROM cartulary_runtime;
REVOKE UPDATE ON TABLE public.incident_bundle_exports FROM cartulary_runtime;

-- +goose Down
-- Every object returns as it was declared. The manifest table returns empty:
-- each archive's manifest.json still lists its members. A descriptor's actor
-- returns from its export Job's payload row, and its creation time from
-- exported_at, which it always equalled. Imported actors' local users return
-- null, as they always were.
GRANT UPDATE ON TABLE public.incident_bundle_exports TO cartulary_runtime;
GRANT UPDATE ON TABLE public.incident_bundle_imported_attributions TO cartulary_runtime;
GRANT UPDATE, DELETE ON TABLE public.incident_bundle_imported_actors TO cartulary_runtime;

DROP INDEX public.incident_bundle_job_payloads_staging_ref_idx;

CREATE INDEX incident_bundle_imported_attributions_actor_idx ON public.incident_bundle_imported_attributions USING btree (incident_id, source_actor_id);
CREATE INDEX incident_bundle_job_payloads_incident_id_fk_idx ON public.incident_bundle_job_payloads USING btree (incident_id);
CREATE INDEX incident_bundle_exports_incident_lookup_idx ON public.incident_bundle_exports USING btree (incident_id, exported_at DESC, bundle_id);

ALTER TABLE public.incident_bundle_imported_actors ADD COLUMN local_user_id uuid;
ALTER TABLE public.incident_bundle_imported_actors ADD CONSTRAINT incident_bundle_imported_actors_local_user_id_fkey FOREIGN KEY (local_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION;
CREATE INDEX incident_bundle_imported_actors_local_user_id_fk_idx ON public.incident_bundle_imported_actors USING btree (local_user_id);

ALTER TABLE public.incident_bundle_exports ADD COLUMN exported_by_user_id uuid;
ALTER TABLE public.incident_bundle_exports ADD COLUMN created_at timestamp with time zone DEFAULT now();

UPDATE public.incident_bundle_exports AS export
   SET exported_by_user_id = payload.actor_user_id,
       created_at = export.exported_at
  FROM public.incident_bundle_job_payloads AS payload
 WHERE payload.job_id = export.export_job_id;

ALTER TABLE public.incident_bundle_exports ALTER COLUMN exported_by_user_id SET NOT NULL;
ALTER TABLE public.incident_bundle_exports ALTER COLUMN created_at SET NOT NULL;
ALTER TABLE public.incident_bundle_exports ADD CONSTRAINT incident_bundle_exports_exported_by_user_id_fkey FOREIGN KEY (exported_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION;
CREATE INDEX incident_bundle_exports_exported_by_user_id_fk_idx ON public.incident_bundle_exports USING btree (exported_by_user_id);

CREATE TABLE public.incident_bundle_manifest_files (
    bundle_id uuid NOT NULL,
    path text NOT NULL,
    sha256 text NOT NULL,
    size_bytes bigint NOT NULL,
    required boolean DEFAULT true NOT NULL,
    CONSTRAINT incident_bundle_manifest_files_pkey PRIMARY KEY (bundle_id, path),
    CONSTRAINT incident_bundle_manifest_files_sha256_check CHECK (sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT incident_bundle_manifest_files_size_bytes_check CHECK (size_bytes >= 0)
);

REVOKE ALL ON TABLE public.incident_bundle_manifest_files FROM PUBLIC;

REVOKE ALL ON TYPE public.incident_bundle_manifest_files FROM PUBLIC;

GRANT INSERT, SELECT, UPDATE, DELETE ON TABLE public.incident_bundle_manifest_files TO cartulary_runtime;

GRANT INSERT, SELECT, UPDATE, DELETE, TRUNCATE ON TABLE public.incident_bundle_manifest_files TO cartulary_recovery;

ALTER TABLE public.incident_bundle_manifest_files ADD CONSTRAINT incident_bundle_manifest_files_bundle_id_fkey FOREIGN KEY (bundle_id) REFERENCES public.incident_bundle_exports(bundle_id) ON DELETE CASCADE ON UPDATE NO ACTION;
