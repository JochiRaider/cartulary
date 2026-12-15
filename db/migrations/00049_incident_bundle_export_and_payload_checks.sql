-- +goose Up
-- Incident Bundles constraints that state what the code already writes.
--
-- An export descriptor's bundle_id is always the one export recorded as its
-- intent, so the column keeps no default. A published archive is never empty,
-- no capability is admitted while Core 01 REQ-01-485 admits none, the only
-- optional sections are the two Core 01 names, and each descriptor names its
-- own archive.
ALTER TABLE public.incident_bundle_exports ALTER COLUMN bundle_id DROP DEFAULT;
ALTER TABLE public.incident_bundle_exports DROP CONSTRAINT incident_bundle_exports_bundle_byte_size_check;
ALTER TABLE public.incident_bundle_exports ADD CONSTRAINT incident_bundle_exports_bundle_byte_size_check CHECK (bundle_byte_size > 0);
ALTER TABLE public.incident_bundle_exports ADD CONSTRAINT incident_bundle_exports_required_capabilities_check CHECK (required_capabilities = '{}'::text[]);
ALTER TABLE public.incident_bundle_exports ADD CONSTRAINT incident_bundle_exports_optional_sections_check CHECK (optional_sections <@ ARRAY['reference_packs'::text, 'snapshots'::text]);
ALTER TABLE public.incident_bundle_exports ADD CONSTRAINT incident_bundle_exports_bundle_storage_ref_key UNIQUE (bundle_storage_ref);

-- Each payload kind has its own columns. An export never holds a staged
-- upload, which only import reclaims, and an import never names a bundle,
-- which only export retention removes. An import's request copy repeated its
-- upload digest and nothing read it; its admission keeps the request.
ALTER TABLE public.incident_bundle_job_payloads ALTER COLUMN request_json DROP NOT NULL;
UPDATE public.incident_bundle_job_payloads SET request_json = NULL WHERE job_kind = 'import';
ALTER TABLE public.incident_bundle_job_payloads DROP CONSTRAINT incident_bundle_payload_kind_ck;
ALTER TABLE public.incident_bundle_job_payloads ADD CONSTRAINT incident_bundle_payload_kind_ck CHECK (
    job_kind = 'export'::text AND incident_id IS NOT NULL AND uploaded_sha256 IS NULL
        AND bundle_staging_ref IS NULL AND request_json IS NOT NULL
    OR job_kind = 'import'::text AND incident_id IS NULL AND uploaded_sha256 IS NOT NULL
        AND bundle_id IS NULL AND request_json IS NULL
);

-- +goose Down
-- Every object returns as it was declared. An import's request copy returns
-- from its upload digest, the only member it ever held.
ALTER TABLE public.incident_bundle_job_payloads DROP CONSTRAINT incident_bundle_payload_kind_ck;
UPDATE public.incident_bundle_job_payloads
   SET request_json = jsonb_build_object('file_sha256', uploaded_sha256)
 WHERE job_kind = 'import';
ALTER TABLE public.incident_bundle_job_payloads ALTER COLUMN request_json SET NOT NULL;
ALTER TABLE public.incident_bundle_job_payloads ADD CONSTRAINT incident_bundle_payload_kind_ck CHECK (job_kind = 'export'::text AND incident_id IS NOT NULL AND uploaded_sha256 IS NULL OR job_kind = 'import'::text AND incident_id IS NULL AND uploaded_sha256 IS NOT NULL);

ALTER TABLE public.incident_bundle_exports DROP CONSTRAINT incident_bundle_exports_bundle_storage_ref_key;
ALTER TABLE public.incident_bundle_exports DROP CONSTRAINT incident_bundle_exports_optional_sections_check;
ALTER TABLE public.incident_bundle_exports DROP CONSTRAINT incident_bundle_exports_required_capabilities_check;
ALTER TABLE public.incident_bundle_exports DROP CONSTRAINT incident_bundle_exports_bundle_byte_size_check;
ALTER TABLE public.incident_bundle_exports ADD CONSTRAINT incident_bundle_exports_bundle_byte_size_check CHECK (bundle_byte_size >= 0);
ALTER TABLE public.incident_bundle_exports ALTER COLUMN bundle_id SET DEFAULT gen_random_uuid();
