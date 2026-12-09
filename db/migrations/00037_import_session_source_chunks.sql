-- +goose Up
-- An upload is staged in private scratch space on temporary_work and copied
-- into its session source in 64 KiB chunks, so neither the upload request nor
-- one database value holds a whole source. The session source keeps the digest
-- and size; the bytes live in chunks shaped like the committed source chunks.
-- The runtime only writes and reads chunks. They leave with their session
-- source, so a reader that holds the source row holds its bytes too.
CREATE TABLE public.import_session_source_chunks (
    import_session_id uuid NOT NULL,
    chunk_ordinal bigint NOT NULL,
    source_bytes bytea NOT NULL,
    CONSTRAINT import_session_source_chunks_pkey PRIMARY KEY (import_session_id, chunk_ordinal),
    CONSTRAINT import_session_source_chunks_ordinal_ck CHECK (chunk_ordinal >= 0),
    CONSTRAINT import_session_source_chunks_size_ck CHECK (octet_length(source_bytes) BETWEEN 1 AND 65536)
);

ALTER TABLE public.import_session_source_chunks ALTER COLUMN source_bytes SET STORAGE EXTERNAL;

REVOKE ALL ON TABLE public.import_session_source_chunks FROM PUBLIC;

REVOKE ALL ON TYPE public.import_session_source_chunks FROM PUBLIC;

GRANT INSERT, SELECT ON TABLE public.import_session_source_chunks TO cartulary_runtime;

GRANT INSERT, SELECT, UPDATE, DELETE, TRUNCATE ON TABLE public.import_session_source_chunks TO cartulary_recovery;

ALTER TABLE public.import_session_source_chunks ADD CONSTRAINT import_session_source_chunks_import_session_id_fkey FOREIGN KEY (import_session_id) REFERENCES public.import_session_sources(import_session_id) ON DELETE CASCADE ON UPDATE NO ACTION;

-- Chunk ordinal n holds bytes [65536*n, 65536*(n+1)); an empty source has no
-- chunk.
INSERT INTO public.import_session_source_chunks (import_session_id, chunk_ordinal, source_bytes)
SELECT sources.import_session_id, part.byte_offset / 65536,
       substring(sources.source_bytes FROM (part.byte_offset + 1)::integer FOR 65536)
  FROM public.import_session_sources AS sources
 CROSS JOIN LATERAL generate_series(0::bigint, sources.source_byte_size - 1, 65536::bigint) AS part(byte_offset);

ALTER TABLE public.import_session_sources DROP CONSTRAINT import_session_sources_source_byte_size_ck;
ALTER TABLE public.import_session_sources DROP COLUMN source_bytes;
ALTER TABLE public.import_session_sources ADD CONSTRAINT import_session_sources_source_byte_size_ck CHECK (source_byte_size >= 0);

-- +goose Down
-- Each session source takes back its bytes in one value. A source larger than
-- a PostgreSQL bytea value (1 GiB) cannot be restored this way, and the
-- rollback fails instead of truncating it.
ALTER TABLE public.import_session_sources ADD COLUMN source_bytes bytea;
ALTER TABLE public.import_session_sources ALTER COLUMN source_bytes SET STORAGE EXTERNAL;
UPDATE public.import_session_sources AS sources
   SET source_bytes = COALESCE((
           SELECT string_agg(chunks.source_bytes, ''::bytea ORDER BY chunks.chunk_ordinal)
             FROM public.import_session_source_chunks AS chunks
            WHERE chunks.import_session_id = sources.import_session_id
       ), ''::bytea);
ALTER TABLE public.import_session_sources ALTER COLUMN source_bytes SET NOT NULL;
ALTER TABLE public.import_session_sources DROP CONSTRAINT import_session_sources_source_byte_size_ck;
ALTER TABLE public.import_session_sources ADD CONSTRAINT import_session_sources_source_byte_size_ck CHECK (source_byte_size >= 0 AND octet_length(source_bytes) = source_byte_size);
DROP TABLE public.import_session_source_chunks;
