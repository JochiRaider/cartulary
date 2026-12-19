-- +goose Up
-- A deck export is one PDF of a deck, kept with the exact document it was made
-- from (Report Composition REQ-RC-135 and REQ-RC-136). Starting an export
-- freezes the deck's document beside its Job (REQ-RC-130); the row leaves when
-- the Job ends. The PDF is stored as 64 KiB chunks, as release files are, so a
-- download reads one chunk at a time. Chunk ordinal n holds bytes
-- [65536*n, 65536*(n+1)).
CREATE TABLE public.report_composition_export_jobs (
    job_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    composition_id uuid NOT NULL,
    export_id uuid NOT NULL,
    draft_version bigint NOT NULL,
    pages text NOT NULL,
    document_bytes bytea NOT NULL,
    document_sha256 text NOT NULL,
    CONSTRAINT report_composition_export_jobs_pkey PRIMARY KEY (job_id),
    CONSTRAINT report_composition_export_jobs_export_id_key UNIQUE (export_id),
    CONSTRAINT report_composition_export_jobs_draft_version_ck CHECK (draft_version > 0),
    CONSTRAINT report_composition_export_jobs_pages_ck CHECK (pages = ANY (ARRAY['slides'::text, 'steps'::text])),
    CONSTRAINT report_composition_export_jobs_document_bytes_ck CHECK (octet_length(document_bytes) > 0 AND octet_length(document_bytes) <= 4194304),
    CONSTRAINT report_composition_export_jobs_document_sha256_ck CHECK (document_sha256 ~ '^[a-f0-9]{64}$'::text)
);

CREATE TABLE public.report_composition_exports (
    export_id uuid NOT NULL,
    incident_id uuid NOT NULL,
    composition_id uuid NOT NULL,
    draft_version bigint NOT NULL,
    pages text NOT NULL,
    document_bytes bytea NOT NULL,
    document_sha256 text NOT NULL,
    page_count integer NOT NULL,
    byte_size bigint NOT NULL,
    pdf_sha256 text NOT NULL,
    created_at timestamp with time zone NOT NULL,
    created_by_user_id uuid NOT NULL,
    CONSTRAINT report_composition_exports_pkey PRIMARY KEY (export_id),
    CONSTRAINT report_composition_exports_draft_version_ck CHECK (draft_version > 0),
    CONSTRAINT report_composition_exports_pages_ck CHECK (pages = ANY (ARRAY['slides'::text, 'steps'::text])),
    CONSTRAINT report_composition_exports_document_bytes_ck CHECK (octet_length(document_bytes) > 0 AND octet_length(document_bytes) <= 4194304),
    CONSTRAINT report_composition_exports_document_sha256_ck CHECK (document_sha256 ~ '^[a-f0-9]{64}$'::text),
    CONSTRAINT report_composition_exports_page_count_ck CHECK (page_count > 0),
    CONSTRAINT report_composition_exports_byte_size_ck CHECK (byte_size > 0 AND byte_size <= 262144000),
    CONSTRAINT report_composition_exports_pdf_sha256_ck CHECK (pdf_sha256 ~ '^[a-f0-9]{64}$'::text)
);

CREATE TABLE public.report_composition_export_chunks (
    export_id uuid NOT NULL,
    chunk_ordinal bigint NOT NULL,
    content bytea NOT NULL,
    CONSTRAINT report_composition_export_chunks_pkey PRIMARY KEY (export_id, chunk_ordinal),
    CONSTRAINT report_composition_export_chunks_ordinal_ck CHECK (chunk_ordinal >= 0),
    CONSTRAINT report_composition_export_chunks_bytes_ck CHECK (octet_length(content) BETWEEN 1 AND 65536)
);

ALTER TABLE public.report_composition_export_jobs ALTER COLUMN document_bytes SET STORAGE EXTERNAL;
ALTER TABLE public.report_composition_exports ALTER COLUMN document_bytes SET STORAGE EXTERNAL;
ALTER TABLE public.report_composition_export_chunks ALTER COLUMN content SET STORAGE EXTERNAL;

REVOKE ALL ON TABLE public.report_composition_export_jobs FROM PUBLIC;
REVOKE ALL ON TYPE public.report_composition_export_jobs FROM PUBLIC;
REVOKE ALL ON TABLE public.report_composition_exports FROM PUBLIC;
REVOKE ALL ON TYPE public.report_composition_exports FROM PUBLIC;
REVOKE ALL ON TABLE public.report_composition_export_chunks FROM PUBLIC;
REVOKE ALL ON TYPE public.report_composition_export_chunks FROM PUBLIC;

-- Inputs and exports are written once and deleted whole; chunks are only
-- appended, and leave with their export.
GRANT SELECT, INSERT, DELETE ON TABLE public.report_composition_export_jobs TO cartulary_runtime;
GRANT SELECT, INSERT, DELETE ON TABLE public.report_composition_exports TO cartulary_runtime;
GRANT SELECT, INSERT ON TABLE public.report_composition_export_chunks TO cartulary_runtime;

GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.report_composition_export_jobs TO cartulary_recovery;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.report_composition_exports TO cartulary_recovery;
GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.report_composition_export_chunks TO cartulary_recovery;

CREATE INDEX report_composition_export_jobs_job_scope_idx ON public.report_composition_export_jobs USING btree (incident_id, job_id);
CREATE INDEX report_composition_export_jobs_composition_fk_idx ON public.report_composition_export_jobs USING btree (incident_id, composition_id);
CREATE INDEX report_composition_exports_list_order_idx ON public.report_composition_exports USING btree (incident_id, composition_id, created_at DESC, export_id);
CREATE INDEX report_composition_exports_created_by_user_id_fk_idx ON public.report_composition_exports USING btree (created_by_user_id);

ALTER TABLE public.report_composition_export_jobs ADD CONSTRAINT report_composition_export_jobs_job_fk FOREIGN KEY (incident_id, job_id) REFERENCES public.jobs(incident_id, job_id) ON DELETE CASCADE ON UPDATE NO ACTION;
ALTER TABLE public.report_composition_export_jobs ADD CONSTRAINT report_composition_export_jobs_composition_fk FOREIGN KEY (incident_id, composition_id) REFERENCES public.report_compositions(incident_id, composition_id) ON DELETE CASCADE ON UPDATE NO ACTION;
ALTER TABLE public.report_composition_exports ADD CONSTRAINT report_composition_exports_composition_fk FOREIGN KEY (incident_id, composition_id) REFERENCES public.report_compositions(incident_id, composition_id) ON DELETE CASCADE ON UPDATE NO ACTION;
ALTER TABLE public.report_composition_exports ADD CONSTRAINT report_composition_exports_created_by_user_id_fkey FOREIGN KEY (created_by_user_id) REFERENCES public.users(id) ON UPDATE NO ACTION ON DELETE NO ACTION;
ALTER TABLE public.report_composition_export_chunks ADD CONSTRAINT report_composition_export_chunks_export_fk FOREIGN KEY (export_id) REFERENCES public.report_composition_exports(export_id) ON DELETE CASCADE ON UPDATE NO ACTION;

-- +goose Down
-- Exports and their PDFs leave with the tables. The rollback is refused, and
-- nothing changes, while an export Job is unfinished: its frozen input would
-- be lost.
-- +goose StatementBegin
DO $guard$
BEGIN
    IF EXISTS (
        SELECT 1
          FROM public.jobs
         WHERE job_kind = 'snapshot_reporting.composition_export_v1'
           AND status = ANY (ARRAY['queued'::text, 'running'::text, 'cancel_requested'::text])
    ) THEN
        RAISE EXCEPTION USING
            ERRCODE = '55000',
            MESSAGE = 'report_composition_export_job_unfinished';
    END IF;
END;
$guard$;
-- +goose StatementEnd
DROP TABLE public.report_composition_export_chunks;
DROP TABLE public.report_composition_exports;
DROP TABLE public.report_composition_export_jobs;
