-- +goose Up
-- Report compositions and composition previews leave generated reports in one
-- versioned step (Reporting REQ-RPT-039b). Release Job v5 replaces release Job
-- v4, and a release no longer names a composition. A release recorded before
-- the step keeps every row it recorded; the storage rules accept its recorded
-- identifiers beside the current ones. Composition previews are retired with
-- everything they retained. A deck is its title and its draft: its template
-- binding, retained versions and release bindings are gone.

-- A release v4 Job is never translated, admitted again or run. The step is
-- refused, and nothing changes, while one is queued, running or
-- cancel-requested.
-- +goose StatementBegin
DO $guard$
BEGIN
    IF EXISTS (
        SELECT 1
          FROM public.jobs
         WHERE job_kind = 'snapshot_reporting.release_create_v4'
           AND status = ANY (ARRAY['queued'::text, 'running'::text, 'cancel_requested'::text])
    ) THEN
        RAISE EXCEPTION USING
            ERRCODE = '55000',
            MESSAGE = 'reporting_release_create_v4_job_unfinished';
    END IF;
END;
$guard$;
-- +goose StatementEnd

-- Every composition preview Job goes, with its admission receipt, its
-- cancellation and commit evidence, its private input, its failure record,
-- and the preview attempts, outputs, files and reveal maps it produced.
DELETE FROM public.route_idempotency WHERE route_key = 'report_compositions.preview';
DELETE FROM public.extension_job_cancellation_observations
 WHERE job_id IN (SELECT job_id FROM public.jobs WHERE job_kind = 'snapshot_reporting.composition_preview_v4');
DELETE FROM public.extension_job_commit_proofs
 WHERE job_id IN (SELECT job_id FROM public.jobs WHERE job_kind = 'snapshot_reporting.composition_preview_v4');
DELETE FROM public.reporting_render_failure_records
 WHERE job_id IN (SELECT job_id FROM public.jobs WHERE job_kind = 'snapshot_reporting.composition_preview_v4');
DROP TABLE public.reporting_preview_reveal_maps;
DROP TABLE public.reporting_composition_preview_output_files;
DROP TABLE public.reporting_composition_preview_outputs;
DROP TABLE public.report_composition_preview_attempts;
-- A Job's private input follows the Job.
DELETE FROM public.jobs WHERE job_kind = 'snapshot_reporting.composition_preview_v4';

-- A release names no composition, and a deck keeps no retained version.
DROP TABLE public.report_composition_release_bindings;
DROP TABLE public.report_composition_versions;
ALTER TABLE public.reporting_releases DROP CONSTRAINT reporting_releases_composition_tuple_ck;
ALTER TABLE public.reporting_releases DROP COLUMN composition_id, DROP COLUMN composition_version, DROP COLUMN composition_sha256;

-- Every stored composition was authored against a template the deck model
-- does not keep, so none carries over. Neither does a receipt of a route that
-- created, updated, froze or retired one: it would replay a response the deck
-- routes no longer give. A deck is its title and its document, stored as
-- canonical bytes beside their digest, and names the user of its last change.
-- The list index follows the column drops, which the migration key checker
-- refuses while an expression index is on the table. It orders active decks
-- first, then by updated_at descending, then by composition_id; uuid order is
-- the code point order of its canonical text.
DELETE FROM public.route_idempotency
 WHERE route_key = ANY (ARRAY['report_compositions.create'::text, 'report_compositions.update'::text, 'report_compositions.retire'::text, 'report_compositions.freeze'::text]);
DELETE FROM public.report_compositions;
DROP INDEX public.report_compositions_list_order_idx;
ALTER TABLE public.report_compositions DROP CONSTRAINT report_compositions_latest_composition_version_check, DROP CONSTRAINT report_compositions_canonical_draft_bytes_ck;
ALTER TABLE public.report_compositions DROP COLUMN template_id, DROP COLUMN template_version, DROP COLUMN authored_against_snapshot_id, DROP COLUMN latest_composition_version, DROP COLUMN canonical_draft_bytes;
ALTER TABLE public.report_compositions ADD COLUMN title text NOT NULL, ADD COLUMN document_bytes bytea NOT NULL, ADD COLUMN document_sha256 text NOT NULL, ADD COLUMN updated_by_user_id uuid NOT NULL;
ALTER TABLE public.report_compositions ADD CONSTRAINT report_compositions_title_ck CHECK (char_length(title) <= 200);
ALTER TABLE public.report_compositions ADD CONSTRAINT report_compositions_document_bytes_ck CHECK (octet_length(document_bytes) > 0 AND octet_length(document_bytes) <= 4194304);
ALTER TABLE public.report_compositions ADD CONSTRAINT report_compositions_document_sha256_ck CHECK (document_sha256 ~ '^[a-f0-9]{64}$'::text);
ALTER TABLE public.report_compositions ADD CONSTRAINT report_compositions_updated_by_user_id_fkey FOREIGN KEY (updated_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION;
CREATE INDEX report_compositions_updated_by_user_id_fk_idx ON public.report_compositions USING btree (updated_by_user_id);
CREATE INDEX report_compositions_list_order_idx ON public.report_compositions USING btree (incident_id, (retired_at IS NOT NULL), updated_at DESC, composition_id);

-- Reporting retains snapshot and release Job inputs only. A release v5 Job
-- retains a v2 recipe: built-in profile version 6 under profile schema v4,
-- the release identity only, and no composition bytes, composition tuple or
-- expected materialized profile digest. A recipe retained by a release v4 Job
-- keeps its v1 form.
ALTER TABLE public.reporting_job_payloads DROP CONSTRAINT reporting_job_payloads_job_kind_check, DROP CONSTRAINT reporting_render_recipe_v1_ck;
ALTER TABLE public.reporting_job_payloads ADD CONSTRAINT reporting_job_payloads_job_kind_check CHECK (job_kind = ANY (ARRAY['snapshot_create'::text, 'release_create'::text]));
ALTER TABLE public.reporting_job_payloads ADD CONSTRAINT reporting_render_recipe_v2_ck CHECK (job_kind = 'snapshot_create'::text AND admitted_profile_sha256 IS NULL AND render_admission_sha256 IS NULL AND render_preparation_json IS NULL AND render_preparation_sha256 IS NULL OR job_kind = 'release_create'::text AND ((request_json ->> 'preparation_algorithm'::text) = 'materialize_retained_reporting_render_v1'::text AND render_admission_sha256 ~ '^[a-f0-9]{64}$'::text AND (request_json ->> 'source_capture_sha256'::text) ~ '^[a-f0-9]{64}$'::text AND (request_json ->> 'authored_redaction_profile_sha256'::text) = admitted_profile_sha256 AND admitted_profile_sha256 ~ '^[a-f0-9]{64}$'::text AND ((request_json -> 'authored_redaction_profile'::text) -> 'allowed_release_scopes'::text) ? (request_json ->> 'release_scope'::text) AND ((request_json ->> 'release_scope'::text) <> 'external_release'::text OR ((request_json -> 'authored_redaction_profile'::text) ->> 'profile_status'::text) = 'adopted_current'::text) AND ((request_json -> 'template_contract'::text) ->> 'schema_id'::text) = 'cartulary.reporting_template_pack_manifest.v3'::text AND (request_json ->> 'template_sha256'::text) = admitted_template_manifest_sha256 AND (request_json ->> 'graph_sources_sha256'::text) = admitted_graph_sources_sha256 AND NOT request_json ?| ARRAY['export_model'::text, 'redaction_profile'::text, 'source_facts'::text] AND jsonb_typeof((request_json -> 'identity'::text) -> 'release_id'::text) = 'string'::text AND ((request_json ->> 'schema_id'::text) = 'cartulary.reporting_render_admission.v2'::text AND ((request_json -> 'authored_redaction_profile'::text) ->> 'schema_id'::text) = 'cartulary.redaction_profile.v4'::text AND ((request_json -> 'authored_redaction_profile'::text) ->> 'version'::text) = '6'::text AND NOT (request_json -> 'identity'::text) ? 'preview_attempt_id'::text AND NOT request_json ?| ARRAY['composition_json'::text, 'composition_id'::text, 'composition_version'::text, 'composition_sha256'::text, 'expected_materialized_profile_sha256'::text] OR (request_json ->> 'schema_id'::text) = 'cartulary.reporting_render_admission.v1'::text AND ((request_json -> 'authored_redaction_profile'::text) ->> 'schema_id'::text) = 'cartulary.redaction_profile.v3'::text AND ((request_json -> 'authored_redaction_profile'::text) ->> 'version'::text) = '5'::text AND ((request_json -> 'identity'::text) -> 'preview_attempt_id'::text) = 'null'::jsonb) AND (render_preparation_json IS NULL AND render_preparation_sha256 IS NULL OR (render_preparation_sha256 ~ '^[a-f0-9]{64}$'::text AND (render_preparation_json ->> 'schema_id'::text) = 'cartulary.reporting_render_preparation.v1'::text AND (render_preparation_json ->> 'admission_sha256'::text) = render_admission_sha256 AND (render_preparation_json ->> 'source_capture_sha256'::text) = (request_json ->> 'source_capture_sha256'::text) AND (render_preparation_json ->> 'export_model_sha256'::text) ~ '^[a-f0-9]{64}$'::text AND (render_preparation_json ->> 'source_facts_sha256'::text) ~ '^[a-f0-9]{64}$'::text AND (render_preparation_json ->> 'redaction_profile_sha256'::text) ~ '^[a-f0-9]{64}$'::text) IS TRUE)) IS TRUE);

-- A release writes redaction manifest v6 and bundle manifest v4, which names
-- its release. A release recorded before the step keeps redaction manifest v5
-- and bundle manifest v3.
ALTER TABLE public.reporting_releases DROP CONSTRAINT reporting_redaction_manifest_v5_ck;
ALTER TABLE public.reporting_releases ADD CONSTRAINT reporting_redaction_manifest_v6_ck CHECK (redaction_manifest_json IS NULL OR ((redaction_manifest_json ->> 'schema_id'::text) = ANY (ARRAY['cartulary.redaction_manifest.v6'::text, 'cartulary.redaction_manifest.v5'::text]) AND jsonb_typeof(redaction_manifest_json -> 'container_decisions'::text) = 'array'::text) IS TRUE);
ALTER TABLE public.reporting_render_bundles DROP CONSTRAINT reporting_bundle_model_identity_v3_ck;
ALTER TABLE public.reporting_render_bundles ADD CONSTRAINT reporting_bundle_model_identity_v4_ck CHECK ((jsonb_typeof(bundle_manifest_json) = 'object'::text AND ((bundle_manifest_json ->> 'schema_id'::text) = 'cartulary.render_bundle_manifest.v4'::text AND (bundle_manifest_json ->> 'manifest_version'::text) = '4'::text AND jsonb_typeof(bundle_manifest_json -> 'release_id'::text) = 'string'::text AND NOT bundle_manifest_json ? 'preview_attempt_id'::text OR (bundle_manifest_json ->> 'schema_id'::text) = 'cartulary.render_bundle_manifest.v3'::text AND (bundle_manifest_json ->> 'manifest_version'::text) = '3'::text) AND (bundle_manifest_json ->> 'admitted_export_model_sha256'::text) ~ '^[0-9a-f]{64}$'::text AND (bundle_manifest_json ->> 'export_model_sha256'::text) ~ '^[0-9a-f]{64}$'::text AND jsonb_typeof(bundle_manifest_json -> 'reference_packs'::text) = 'object'::text AND ((bundle_manifest_json -> 'reference_packs'::text) ->> 'pack_set_id'::text) ~ '^rpset_[0-9a-f]{64}$'::text AND ((bundle_manifest_json -> 'reference_packs'::text) ->> 'pack_set_sha256'::text) ~ '^[0-9a-f]{64}$'::text AND jsonb_typeof((bundle_manifest_json -> 'reference_packs'::text) -> 'provenance'::text) = 'array'::text AND ((bundle_manifest_json -> 'reference_packs'::text) ->> 'pack_set_id'::text) = ('rpset_'::text || ((bundle_manifest_json -> 'reference_packs'::text) ->> 'pack_set_sha256'::text)) AND (bundle_manifest_json -> 'reference_packs'::text) ?& ARRAY['pack_set_id'::text, 'pack_set_sha256'::text, 'provenance'::text]) IS TRUE);

-- +goose Down
-- The previous schema shape returns; deleted Jobs, previews, versions,
-- release bindings and compositions do not. The rollback fails, and changes
-- nothing, if a row cannot satisfy a restored rule: a release v5 recipe, a
-- redaction manifest v6 or a bundle manifest v4 under the restored identity
-- rules, or a deck stored after the step, which has no template.
ALTER TABLE public.reporting_render_bundles DROP CONSTRAINT reporting_bundle_model_identity_v4_ck;
ALTER TABLE public.reporting_render_bundles ADD CONSTRAINT reporting_bundle_model_identity_v3_ck CHECK ((jsonb_typeof(bundle_manifest_json) = 'object'::text AND (bundle_manifest_json ->> 'schema_id'::text) = 'cartulary.render_bundle_manifest.v3'::text AND (bundle_manifest_json ->> 'manifest_version'::text) = '3'::text AND (bundle_manifest_json ->> 'admitted_export_model_sha256'::text) ~ '^[0-9a-f]{64}$'::text AND (bundle_manifest_json ->> 'export_model_sha256'::text) ~ '^[0-9a-f]{64}$'::text AND jsonb_typeof(bundle_manifest_json -> 'reference_packs'::text) = 'object'::text AND ((bundle_manifest_json -> 'reference_packs'::text) ->> 'pack_set_id'::text) ~ '^rpset_[0-9a-f]{64}$'::text AND ((bundle_manifest_json -> 'reference_packs'::text) ->> 'pack_set_sha256'::text) ~ '^[0-9a-f]{64}$'::text AND jsonb_typeof((bundle_manifest_json -> 'reference_packs'::text) -> 'provenance'::text) = 'array'::text AND ((bundle_manifest_json -> 'reference_packs'::text) ->> 'pack_set_id'::text) = ('rpset_'::text || ((bundle_manifest_json -> 'reference_packs'::text) ->> 'pack_set_sha256'::text)) AND (bundle_manifest_json -> 'reference_packs'::text) ?& ARRAY['pack_set_id'::text, 'pack_set_sha256'::text, 'provenance'::text]) IS TRUE);
ALTER TABLE public.reporting_releases DROP CONSTRAINT reporting_redaction_manifest_v6_ck;
ALTER TABLE public.reporting_releases ADD CONSTRAINT reporting_redaction_manifest_v5_ck CHECK (redaction_manifest_json IS NULL OR ((redaction_manifest_json ->> 'schema_id'::text) = 'cartulary.redaction_manifest.v5'::text AND jsonb_typeof(redaction_manifest_json -> 'container_decisions'::text) = 'array'::text) IS TRUE);
ALTER TABLE public.reporting_job_payloads DROP CONSTRAINT reporting_render_recipe_v2_ck, DROP CONSTRAINT reporting_job_payloads_job_kind_check;
ALTER TABLE public.reporting_job_payloads ADD CONSTRAINT reporting_job_payloads_job_kind_check CHECK (job_kind = ANY (ARRAY['snapshot_create'::text, 'release_create'::text, 'composition_preview'::text]));
ALTER TABLE public.reporting_job_payloads ADD CONSTRAINT reporting_render_recipe_v1_ck CHECK (job_kind = 'snapshot_create'::text AND admitted_profile_sha256 IS NULL AND render_admission_sha256 IS NULL AND render_preparation_json IS NULL AND render_preparation_sha256 IS NULL OR (job_kind = ANY (ARRAY['release_create'::text, 'composition_preview'::text])) AND ((request_json ->> 'schema_id'::text) = 'cartulary.reporting_render_admission.v1'::text AND (request_json ->> 'preparation_algorithm'::text) = 'materialize_retained_reporting_render_v1'::text AND render_admission_sha256 ~ '^[a-f0-9]{64}$'::text AND (request_json ->> 'source_capture_sha256'::text) ~ '^[a-f0-9]{64}$'::text AND (request_json ->> 'authored_redaction_profile_sha256'::text) = admitted_profile_sha256 AND admitted_profile_sha256 ~ '^[a-f0-9]{64}$'::text AND ((request_json -> 'authored_redaction_profile'::text) ->> 'schema_id'::text) = 'cartulary.redaction_profile.v3'::text AND ((request_json -> 'authored_redaction_profile'::text) ->> 'version'::text) = '5'::text AND ((request_json -> 'authored_redaction_profile'::text) -> 'allowed_release_scopes'::text) ? (request_json ->> 'release_scope'::text) AND ((request_json ->> 'release_scope'::text) <> 'external_release'::text OR ((request_json -> 'authored_redaction_profile'::text) ->> 'profile_status'::text) = 'adopted_current'::text) AND ((request_json -> 'template_contract'::text) ->> 'schema_id'::text) = 'cartulary.reporting_template_pack_manifest.v3'::text AND (request_json ->> 'template_sha256'::text) = admitted_template_manifest_sha256 AND (request_json ->> 'graph_sources_sha256'::text) = admitted_graph_sources_sha256 AND NOT request_json ?| ARRAY['export_model'::text, 'redaction_profile'::text, 'source_facts'::text] AND (job_kind = 'release_create'::text AND jsonb_typeof((request_json -> 'identity'::text) -> 'release_id'::text) = 'string'::text AND ((request_json -> 'identity'::text) -> 'preview_attempt_id'::text) = 'null'::jsonb OR job_kind = 'composition_preview'::text AND jsonb_typeof((request_json -> 'identity'::text) -> 'preview_attempt_id'::text) = 'string'::text AND ((request_json -> 'identity'::text) -> 'release_id'::text) = 'null'::jsonb) AND (render_preparation_json IS NULL AND render_preparation_sha256 IS NULL OR (render_preparation_sha256 ~ '^[a-f0-9]{64}$'::text AND (render_preparation_json ->> 'schema_id'::text) = 'cartulary.reporting_render_preparation.v1'::text AND (render_preparation_json ->> 'admission_sha256'::text) = render_admission_sha256 AND (render_preparation_json ->> 'source_capture_sha256'::text) = (request_json ->> 'source_capture_sha256'::text) AND (render_preparation_json ->> 'export_model_sha256'::text) ~ '^[a-f0-9]{64}$'::text AND (render_preparation_json ->> 'source_facts_sha256'::text) ~ '^[a-f0-9]{64}$'::text AND (render_preparation_json ->> 'redaction_profile_sha256'::text) ~ '^[a-f0-9]{64}$'::text) IS TRUE)) IS TRUE);

-- A deck stored after the step has no template, and the restored
-- template_id refuses its row. Deleted route receipts do not return.
DROP INDEX public.report_compositions_list_order_idx;
DROP INDEX public.report_compositions_updated_by_user_id_fk_idx;
ALTER TABLE public.report_compositions DROP CONSTRAINT report_compositions_updated_by_user_id_fkey, DROP CONSTRAINT report_compositions_document_sha256_ck, DROP CONSTRAINT report_compositions_document_bytes_ck, DROP CONSTRAINT report_compositions_title_ck;
ALTER TABLE public.report_compositions DROP COLUMN title, DROP COLUMN document_bytes, DROP COLUMN document_sha256, DROP COLUMN updated_by_user_id;
ALTER TABLE public.report_compositions ADD COLUMN template_id text NOT NULL, ADD COLUMN template_version text NOT NULL, ADD COLUMN authored_against_snapshot_id text, ADD COLUMN latest_composition_version bigint, ADD COLUMN canonical_draft_bytes bytea NOT NULL;
ALTER TABLE public.report_compositions ADD CONSTRAINT report_compositions_latest_composition_version_check CHECK (latest_composition_version IS NULL OR latest_composition_version > 0);
ALTER TABLE public.report_compositions ADD CONSTRAINT report_compositions_canonical_draft_bytes_ck CHECK (octet_length(canonical_draft_bytes) > 0);
CREATE INDEX report_compositions_list_order_idx ON public.report_compositions USING btree (incident_id, (retired_at IS NOT NULL), template_id COLLATE "C", template_version COLLATE "C", composition_id);

ALTER TABLE public.reporting_releases ADD COLUMN composition_id uuid, ADD COLUMN composition_version text, ADD COLUMN composition_sha256 text;
ALTER TABLE public.reporting_releases ADD CONSTRAINT reporting_releases_composition_tuple_ck CHECK ((composition_id IS NULL AND composition_version IS NULL AND composition_sha256 IS NULL) OR (composition_id IS NOT NULL AND composition_version IS NOT NULL AND composition_sha256 IS NOT NULL AND composition_version ~ '^v[1-9][0-9]*$' AND composition_sha256 ~ '^[a-f0-9]{64}$'));

CREATE TABLE public.report_composition_versions (
    composition_id uuid NOT NULL,
    composition_version bigint NOT NULL,
    composition_sha256 text NOT NULL,
    created_by_user_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    canonical_composition_bytes bytea NOT NULL,
    CONSTRAINT report_composition_versions_canonical_bytes_ck CHECK (octet_length(canonical_composition_bytes) > 0),
    CONSTRAINT report_composition_versions_composition_sha256_check CHECK (composition_sha256 ~ '^[a-f0-9]{64}$'::text),
    CONSTRAINT report_composition_versions_composition_version_check CHECK (composition_version > 0),
    CONSTRAINT report_composition_versions_pkey PRIMARY KEY (composition_id, composition_version)
);

REVOKE ALL ON TABLE public.report_composition_versions FROM PUBLIC;

REVOKE ALL ON TYPE public.report_composition_versions FROM PUBLIC;

GRANT INSERT, SELECT ON TABLE public.report_composition_versions TO cartulary_runtime;

GRANT INSERT, SELECT, UPDATE, DELETE, TRUNCATE ON TABLE public.report_composition_versions TO cartulary_recovery;

CREATE INDEX report_composition_versions_created_by_user_id_fk_idx ON public.report_composition_versions USING btree (created_by_user_id);

CREATE UNIQUE INDEX report_composition_versions_digest_idx ON public.report_composition_versions USING btree (composition_id, composition_version, composition_sha256);

ALTER TABLE public.report_composition_versions ADD CONSTRAINT report_composition_versions_composition_id_fkey FOREIGN KEY (composition_id) REFERENCES public.report_compositions(composition_id) ON DELETE CASCADE ON UPDATE NO ACTION;

ALTER TABLE public.report_composition_versions ADD CONSTRAINT report_composition_versions_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION;

CREATE TABLE public.report_composition_release_bindings (
    composition_id uuid NOT NULL,
    composition_version bigint NOT NULL,
    composition_sha256 text NOT NULL,
    release_id uuid NOT NULL,
    release_scope text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT report_composition_release_bindings_composition_sha256_check CHECK (composition_sha256 ~ '^[a-f0-9]{64}$'::text),
    CONSTRAINT report_composition_release_bindings_pkey PRIMARY KEY (release_id),
    CONSTRAINT report_composition_release_bindings_release_scope_check CHECK (release_scope = ANY (ARRAY['internal_draft'::text, 'internal_review'::text, 'external_release'::text]))
);

REVOKE ALL ON TABLE public.report_composition_release_bindings FROM PUBLIC;

REVOKE ALL ON TYPE public.report_composition_release_bindings FROM PUBLIC;

GRANT INSERT, SELECT ON TABLE public.report_composition_release_bindings TO cartulary_runtime;

GRANT INSERT, SELECT, UPDATE, DELETE, TRUNCATE ON TABLE public.report_composition_release_bindings TO cartulary_recovery;

CREATE INDEX report_composition_release_bindings_version_digest_fk_idx ON public.report_composition_release_bindings USING btree (composition_id, composition_version, composition_sha256);

ALTER TABLE public.report_composition_release_bindings ADD CONSTRAINT report_composition_release_bindings_version_digest_fkey FOREIGN KEY (composition_id, composition_version, composition_sha256) REFERENCES public.report_composition_versions(composition_id, composition_version, composition_sha256) ON DELETE RESTRICT ON UPDATE NO ACTION;

ALTER TABLE public.report_composition_release_bindings ADD CONSTRAINT report_composition_release_bindings_release_fk FOREIGN KEY (release_id) REFERENCES public.reporting_releases(release_id) ON DELETE RESTRICT ON UPDATE NO ACTION;

CREATE TABLE public.report_composition_preview_attempts (
    preview_attempt_id uuid DEFAULT gen_random_uuid() NOT NULL,
    incident_id uuid NOT NULL,
    composition_id uuid NOT NULL,
    source_kind text NOT NULL,
    draft_version bigint,
    composition_version bigint,
    preview_source_sha256 text NOT NULL,
    composition_sha256 text,
    snapshot_id text NOT NULL,
    derivation_version text NOT NULL,
    template_id text NOT NULL,
    template_version text NOT NULL,
    redaction_profile_id text NOT NULL,
    redaction_profile_version text NOT NULL,
    redaction_profile_sha256 text NOT NULL,
    render_environment_profile_id text NOT NULL,
    output_kind text NOT NULL,
    output_options jsonb DEFAULT '{}'::jsonb NOT NULL,
    recipient_partition_refs jsonb DEFAULT '[]'::jsonb NOT NULL,
    graph_projection_refs jsonb DEFAULT '[]'::jsonb NOT NULL,
    render_attempt_id uuid NOT NULL,
    created_by_user_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    preview_source_bytes bytea NOT NULL,
    CONSTRAINT report_composition_preview_attem_recipient_partition_refs_check CHECK (jsonb_typeof(recipient_partition_refs) = 'array'::text),
    CONSTRAINT report_composition_preview_attem_redaction_profile_sha256_check CHECK (redaction_profile_sha256 ~ '^[a-f0-9]{64}$'::text),
    CONSTRAINT report_composition_preview_attempts_composition_sha256_check CHECK (composition_sha256 IS NULL OR composition_sha256 ~ '^[a-f0-9]{64}$'::text),
    CONSTRAINT report_composition_preview_attempts_composition_version_check CHECK (composition_version IS NULL OR composition_version > 0),
    CONSTRAINT report_composition_preview_attempts_draft_version_check CHECK (draft_version IS NULL OR draft_version > 0),
    CONSTRAINT report_composition_preview_attempts_graph_projection_refs_check CHECK (jsonb_typeof(graph_projection_refs) = 'array'::text),
    CONSTRAINT report_composition_preview_attempts_output_kind_check CHECK (output_kind = ANY (ARRAY['slidev'::text, 'mermaid'::text])),
    CONSTRAINT report_composition_preview_attempts_output_options_check CHECK (jsonb_typeof(output_options) = 'object'::text),
    CONSTRAINT report_composition_preview_attempts_pkey PRIMARY KEY (preview_attempt_id),
    CONSTRAINT report_composition_preview_attempts_preview_source_sha256_check CHECK (preview_source_sha256 ~ '^[a-f0-9]{64}$'::text),
    CONSTRAINT report_composition_preview_attempts_source_kind_check CHECK (source_kind = ANY (ARRAY['draft'::text, 'version'::text])),
    CONSTRAINT report_composition_preview_source_shape_ck CHECK (source_kind = 'draft'::text AND draft_version IS NOT NULL AND composition_version IS NULL AND composition_sha256 IS NULL OR source_kind = 'version'::text AND draft_version IS NULL AND composition_version IS NOT NULL AND composition_sha256 IS NOT NULL)
);

REVOKE ALL ON TABLE public.report_composition_preview_attempts FROM PUBLIC;

REVOKE ALL ON TYPE public.report_composition_preview_attempts FROM PUBLIC;

GRANT INSERT, SELECT ON TABLE public.report_composition_preview_attempts TO cartulary_runtime;

GRANT INSERT, SELECT, UPDATE, DELETE, TRUNCATE ON TABLE public.report_composition_preview_attempts TO cartulary_recovery;

CREATE INDEX report_composition_preview_attempts_composition_id_scope_idx ON public.report_composition_preview_attempts (incident_id, composition_id);

CREATE INDEX report_composition_preview_attempts_created_by_user_id_fk_idx ON public.report_composition_preview_attempts USING btree (created_by_user_id);

CREATE INDEX report_composition_preview_attempts_render_attempt_id_scope_idx ON public.report_composition_preview_attempts (incident_id, render_attempt_id);

CREATE UNIQUE INDEX report_composition_preview_attempts_render_attempt_uidx ON public.report_composition_preview_attempts USING btree (render_attempt_id);

ALTER TABLE public.report_composition_preview_attempts ADD CONSTRAINT report_composition_preview_attempts_composition_id_fkey FOREIGN KEY (incident_id, composition_id) REFERENCES public.report_compositions(incident_id, composition_id) ON DELETE CASCADE ON UPDATE NO ACTION;

ALTER TABLE public.report_composition_preview_attempts ADD CONSTRAINT report_composition_preview_attempts_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION;

ALTER TABLE public.report_composition_preview_attempts ADD CONSTRAINT report_composition_preview_attempts_render_attempt_fk FOREIGN KEY (incident_id, render_attempt_id) REFERENCES public.jobs(incident_id, job_id) ON DELETE RESTRICT ON UPDATE NO ACTION;

CREATE TABLE public.reporting_composition_preview_output_files (
    preview_attempt_id uuid NOT NULL,
    bundle_path text NOT NULL,
    role text NOT NULL,
    media_type text NOT NULL,
    file_sha256 text NOT NULL,
    size_bytes bigint NOT NULL,
    storage_kind text NOT NULL,
    object_ref text,
    inline_bytes bytea,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT reporting_composition_preview_output_files_path_ck CHECK (bundle_path <> ''::text AND bundle_path !~ '(^/|(^|/)\.\.?(/|$))'::text),
    CONSTRAINT reporting_composition_preview_output_files_pkey PRIMARY KEY (preview_attempt_id, bundle_path),
    CONSTRAINT reporting_composition_preview_output_files_sha_ck CHECK (file_sha256 ~ '^[a-f0-9]{64}$'::text),
    CONSTRAINT reporting_composition_preview_output_files_size_ck CHECK (size_bytes >= 0),
    CONSTRAINT reporting_composition_preview_output_files_storage_ck CHECK (storage_kind = 'database_inline'::text AND inline_bytes IS NOT NULL AND object_ref IS NULL OR storage_kind = 'object_store'::text AND inline_bytes IS NULL AND object_ref IS NOT NULL AND object_ref <> ''::text),
    CONSTRAINT reporting_preview_public_members_ck CHECK (role <> 'sensitive_reveal_map'::text AND bundle_path !~~ 'internal/%'::text AND media_type <> 'application/vnd.cartulary.reporting-reveal-map+json'::text)
);

REVOKE ALL ON TABLE public.reporting_composition_preview_output_files FROM PUBLIC;

REVOKE ALL ON TYPE public.reporting_composition_preview_output_files FROM PUBLIC;

GRANT INSERT, SELECT, UPDATE, DELETE ON TABLE public.reporting_composition_preview_output_files TO cartulary_runtime;

GRANT INSERT, SELECT, UPDATE, DELETE, TRUNCATE ON TABLE public.reporting_composition_preview_output_files TO cartulary_recovery;

CREATE TABLE public.reporting_composition_preview_outputs (
    preview_attempt_id uuid NOT NULL,
    render_attempt_id uuid NOT NULL,
    release_scope text DEFAULT 'internal_draft'::text NOT NULL,
    output_kind text NOT NULL,
    output_media_type text NOT NULL,
    output_sha256 text NOT NULL,
    redaction_profile_id text NOT NULL,
    redaction_profile_version text NOT NULL,
    redaction_profile_sha256 text NOT NULL,
    redaction_manifest_sha256 text NOT NULL,
    redaction_manifest_json jsonb NOT NULL,
    bundle_manifest_sha256 text NOT NULL,
    bundle_manifest_json jsonb NOT NULL,
    primary_bundle_path text NOT NULL,
    primary_media_type text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT reporting_composition_preview_outputs_kind_ck CHECK (output_kind = ANY (ARRAY['slidev'::text, 'mermaid'::text])),
    CONSTRAINT reporting_composition_preview_outputs_manifest_ck CHECK (jsonb_typeof(redaction_manifest_json) = 'object'::text AND jsonb_typeof(bundle_manifest_json) = 'object'::text),
    CONSTRAINT reporting_composition_preview_outputs_pkey PRIMARY KEY (preview_attempt_id),
    CONSTRAINT reporting_composition_preview_outputs_render_attempt_key UNIQUE (render_attempt_id),
    CONSTRAINT reporting_composition_preview_outputs_scope_ck CHECK (release_scope = 'internal_draft'::text),
    CONSTRAINT reporting_composition_preview_outputs_sha_ck CHECK (output_sha256 ~ '^[a-f0-9]{64}$'::text AND redaction_profile_sha256 ~ '^[a-f0-9]{64}$'::text AND redaction_manifest_sha256 ~ '^[a-f0-9]{64}$'::text AND bundle_manifest_sha256 ~ '^[a-f0-9]{64}$'::text),
    CONSTRAINT reporting_preview_redaction_manifest_v5_ck CHECK (((redaction_manifest_json ->> 'schema_id'::text) = 'cartulary.redaction_manifest.v5'::text AND jsonb_typeof(redaction_manifest_json -> 'container_decisions'::text) = 'array'::text) IS TRUE)
);

REVOKE ALL ON TABLE public.reporting_composition_preview_outputs FROM PUBLIC;

REVOKE ALL ON TYPE public.reporting_composition_preview_outputs FROM PUBLIC;

GRANT INSERT, SELECT, UPDATE, DELETE ON TABLE public.reporting_composition_preview_outputs TO cartulary_runtime;

GRANT INSERT, SELECT, UPDATE, DELETE, TRUNCATE ON TABLE public.reporting_composition_preview_outputs TO cartulary_recovery;

ALTER TABLE public.reporting_composition_preview_outputs ADD CONSTRAINT reporting_composition_preview_outputs_job_fk FOREIGN KEY (render_attempt_id) REFERENCES public.jobs(job_id) ON DELETE RESTRICT ON UPDATE NO ACTION;

ALTER TABLE public.reporting_composition_preview_outputs ADD CONSTRAINT reporting_composition_preview_outputs_attempt_fk FOREIGN KEY (preview_attempt_id) REFERENCES public.report_composition_preview_attempts(preview_attempt_id) ON DELETE CASCADE ON UPDATE NO ACTION;

ALTER TABLE public.reporting_composition_preview_output_files ADD CONSTRAINT reporting_composition_preview_output_files_attempt_fk FOREIGN KEY (preview_attempt_id) REFERENCES public.reporting_composition_preview_outputs(preview_attempt_id) ON DELETE CASCADE ON UPDATE NO ACTION;

CREATE TABLE public.reporting_preview_reveal_maps (
    preview_attempt_id uuid NOT NULL,
    reveal_map_sha256 text NOT NULL,
    canonical_bytes bytea NOT NULL,
    created_at timestamp with time zone NOT NULL,
    CONSTRAINT reporting_preview_reveal_maps_bytes_ck CHECK (octet_length(canonical_bytes) > 0),
    CONSTRAINT reporting_preview_reveal_maps_digest_ck CHECK (reveal_map_sha256 ~ '^[a-f0-9]{64}$'::text),
    CONSTRAINT reporting_preview_reveal_maps_pk PRIMARY KEY (preview_attempt_id)
);

REVOKE ALL ON TABLE public.reporting_preview_reveal_maps FROM PUBLIC;

REVOKE ALL ON TYPE public.reporting_preview_reveal_maps FROM PUBLIC;

GRANT INSERT, SELECT ON TABLE public.reporting_preview_reveal_maps TO cartulary_runtime;

GRANT INSERT, SELECT, UPDATE, DELETE, TRUNCATE ON TABLE public.reporting_preview_reveal_maps TO cartulary_recovery;

GRANT USAGE ON TYPE public.reporting_preview_reveal_maps TO cartulary_runtime;

GRANT USAGE ON TYPE public.reporting_preview_reveal_maps TO cartulary_recovery;

ALTER TABLE public.reporting_preview_reveal_maps ADD CONSTRAINT reporting_preview_reveal_maps_parent_fk FOREIGN KEY (preview_attempt_id) REFERENCES public.reporting_composition_preview_outputs(preview_attempt_id) ON UPDATE RESTRICT ON DELETE CASCADE;
