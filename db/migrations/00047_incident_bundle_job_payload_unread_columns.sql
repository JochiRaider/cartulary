-- +goose Up
-- An Incident Bundles job payload kept five values that nothing reads: the
-- failure reason, the imported incident, the manifest digest and two
-- timestamps. The Job owns each one: its terminal error, its result summary,
-- the bundle descriptor and the Job's submitted and updated times. The actor
-- index led with the dropped creation time and was the only index covering the
-- actor foreign key, so a plain actor index replaces it.
DROP INDEX public.incident_bundle_job_payloads_actor_idx;

ALTER TABLE public.incident_bundle_job_payloads DROP CONSTRAINT incident_bundle_job_payloads_manifest_sha256_check;

ALTER TABLE public.incident_bundle_job_payloads DROP COLUMN failure_reason;
ALTER TABLE public.incident_bundle_job_payloads DROP COLUMN imported_incident_id;
ALTER TABLE public.incident_bundle_job_payloads DROP COLUMN manifest_sha256;
ALTER TABLE public.incident_bundle_job_payloads DROP COLUMN updated_at;
ALTER TABLE public.incident_bundle_job_payloads DROP COLUMN created_at;

CREATE INDEX incident_bundle_job_payloads_actor_user_id_fk_idx ON public.incident_bundle_job_payloads USING btree (actor_user_id);

-- +goose Down
-- The columns return as they were declared. Their values were recorded
-- nowhere else, so the three nullable ones return empty and both timestamps
-- take the owning Job's submission time, which the payload row shared when it
-- was written.
DROP INDEX public.incident_bundle_job_payloads_actor_user_id_fk_idx;

ALTER TABLE public.incident_bundle_job_payloads ADD COLUMN imported_incident_id uuid;
ALTER TABLE public.incident_bundle_job_payloads ADD COLUMN manifest_sha256 text;
ALTER TABLE public.incident_bundle_job_payloads ADD COLUMN failure_reason text;
ALTER TABLE public.incident_bundle_job_payloads ADD COLUMN created_at timestamp with time zone;
ALTER TABLE public.incident_bundle_job_payloads ADD COLUMN updated_at timestamp with time zone DEFAULT now();

UPDATE public.incident_bundle_job_payloads AS payload
   SET created_at = job.submitted_at,
       updated_at = job.submitted_at
  FROM public.jobs AS job
 WHERE job.job_id = payload.job_id;

ALTER TABLE public.incident_bundle_job_payloads ALTER COLUMN created_at SET NOT NULL;
ALTER TABLE public.incident_bundle_job_payloads ALTER COLUMN updated_at SET NOT NULL;

ALTER TABLE public.incident_bundle_job_payloads ADD CONSTRAINT incident_bundle_job_payloads_manifest_sha256_check CHECK (manifest_sha256 IS NULL OR manifest_sha256 ~ '^[0-9a-f]{64}$'::text);

CREATE INDEX incident_bundle_job_payloads_actor_idx ON public.incident_bundle_job_payloads USING btree (actor_user_id, created_at DESC);
