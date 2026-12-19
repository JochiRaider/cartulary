-- +goose Up
-- A release file is stored as 64 KiB chunks, the form imported report
-- artifacts and import sources already use, so a download reads one chunk at a
-- time and no statement holds a whole file. Every release file was written
-- inline; nothing wrote the object-storage branch, which is dropped. A bundle
-- manifest still records each file as database_inline, which stays true.
CREATE TABLE public.reporting_render_bundle_file_chunks (
    release_id uuid NOT NULL,
    bundle_path text NOT NULL,
    chunk_ordinal bigint NOT NULL,
    content bytea NOT NULL,
    CONSTRAINT reporting_render_bundle_file_chunks_pkey PRIMARY KEY (release_id, bundle_path, chunk_ordinal),
    CONSTRAINT reporting_render_bundle_file_chunks_ordinal_ck CHECK (chunk_ordinal >= 0),
    CONSTRAINT reporting_render_bundle_file_chunks_bytes_ck CHECK (octet_length(content) BETWEEN 1 AND 65536)
);

ALTER TABLE public.reporting_render_bundle_file_chunks ALTER COLUMN content SET STORAGE EXTERNAL;

REVOKE ALL ON TABLE public.reporting_render_bundle_file_chunks FROM PUBLIC;

REVOKE ALL ON TYPE public.reporting_render_bundle_file_chunks FROM PUBLIC;

GRANT SELECT, INSERT ON TABLE public.reporting_render_bundle_file_chunks TO cartulary_runtime;

GRANT SELECT, INSERT, UPDATE, DELETE, TRUNCATE ON TABLE public.reporting_render_bundle_file_chunks TO cartulary_recovery;

ALTER TABLE public.reporting_render_bundle_file_chunks ADD CONSTRAINT reporting_render_bundle_file_chunks_file_fk FOREIGN KEY (release_id, bundle_path) REFERENCES public.reporting_render_bundle_files(release_id, bundle_path) ON DELETE CASCADE ON UPDATE NO ACTION;

-- The move fails, and nothing changes, if a stored file's length differs from
-- its recorded size. A file held in object storage has no inline bytes, so a
-- nonempty one fails the chunks' NOT NULL instead of being lost. Chunk ordinal
-- n holds bytes [65536*n, 65536*(n+1)); an empty file has no chunk.
ALTER TABLE public.reporting_render_bundle_files ADD CONSTRAINT reporting_render_bundle_files_inline_size_ck CHECK (octet_length(inline_bytes) = size_bytes);
INSERT INTO public.reporting_render_bundle_file_chunks (release_id, bundle_path, chunk_ordinal, content)
SELECT files.release_id, files.bundle_path, part.byte_offset / 65536,
       substring(files.inline_bytes FROM (part.byte_offset + 1)::integer FOR 65536)
  FROM public.reporting_render_bundle_files AS files
 CROSS JOIN LATERAL generate_series(0::bigint, files.size_bytes - 1, 65536::bigint) AS part(byte_offset);

ALTER TABLE public.reporting_render_bundle_files DROP CONSTRAINT reporting_render_bundle_files_inline_size_ck, DROP CONSTRAINT reporting_render_bundle_files_check, DROP CONSTRAINT reporting_render_bundle_files_storage_kind_check;
ALTER TABLE public.reporting_render_bundle_files DROP COLUMN storage_kind, DROP COLUMN object_ref, DROP COLUMN inline_bytes;

-- +goose Down
-- Each release file takes back its bytes in one value. A file larger than a
-- PostgreSQL bytea value (1 GiB) cannot be restored this way, and the rollback
-- fails instead of truncating it.
ALTER TABLE public.reporting_render_bundle_files ADD COLUMN storage_kind text, ADD COLUMN object_ref text, ADD COLUMN inline_bytes bytea;
UPDATE public.reporting_render_bundle_files AS files
   SET storage_kind = 'database_inline',
       inline_bytes = COALESCE((
           SELECT string_agg(chunks.content, ''::bytea ORDER BY chunks.chunk_ordinal)
             FROM public.reporting_render_bundle_file_chunks AS chunks
            WHERE chunks.release_id = files.release_id
              AND chunks.bundle_path = files.bundle_path
       ), ''::bytea);
ALTER TABLE public.reporting_render_bundle_files ALTER COLUMN storage_kind SET NOT NULL;
ALTER TABLE public.reporting_render_bundle_files ADD CONSTRAINT reporting_render_bundle_files_check CHECK (storage_kind = 'database_inline'::text AND inline_bytes IS NOT NULL AND object_ref IS NULL OR storage_kind = 'object_store'::text AND inline_bytes IS NULL AND object_ref IS NOT NULL AND object_ref <> ''::text);
ALTER TABLE public.reporting_render_bundle_files ADD CONSTRAINT reporting_render_bundle_files_storage_kind_check CHECK (storage_kind = ANY (ARRAY['database_inline'::text, 'object_store'::text]));
DROP TABLE public.reporting_render_bundle_file_chunks;
