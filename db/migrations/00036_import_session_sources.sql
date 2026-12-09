-- +goose Up
-- An import session's source was copied into every import unit's stream row,
-- so a workbook with many units stored its bytes once per unit. The bytes now
-- live once per session. A unit's stream row stays as the capability that
-- binds its opaque reference to the session and the unit, and readers take
-- the digest and size from the session source and the media type from the
-- session.
CREATE TABLE public.import_session_sources (
    import_session_id uuid NOT NULL,
    source_content_sha256 text NOT NULL,
    source_byte_size bigint NOT NULL,
    source_bytes bytea NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT import_session_sources_pkey PRIMARY KEY (import_session_id),
    CONSTRAINT import_session_sources_sha_ck CHECK (source_content_sha256 ~ '^[0-9a-f]{64}$'::text),
    CONSTRAINT import_session_sources_source_byte_size_ck CHECK (source_byte_size >= 0 AND octet_length(source_bytes) = source_byte_size)
);

REVOKE ALL ON TABLE public.import_session_sources FROM PUBLIC;

REVOKE ALL ON TYPE public.import_session_sources FROM PUBLIC;

-- The runtime writes a session source once and never rewrites or deletes it;
-- the source leaves only with its session.
GRANT INSERT, SELECT ON TABLE public.import_session_sources TO cartulary_runtime;

GRANT INSERT, SELECT, UPDATE, DELETE, TRUNCATE ON TABLE public.import_session_sources TO cartulary_recovery;

ALTER TABLE public.import_session_sources ALTER COLUMN source_bytes SET STORAGE EXTERNAL;

ALTER TABLE public.import_session_sources ADD CONSTRAINT import_session_sources_import_session_id_fkey FOREIGN KEY (import_session_id) REFERENCES public.import_sessions(import_session_id) ON DELETE CASCADE ON UPDATE NO ACTION;

-- Every stream of a session holds the same bytes: an operator region copied
-- the stream of its base unit. The earliest stream supplies the session
-- source. A session without units has no stream and keeps no source.
INSERT INTO public.import_session_sources (import_session_id, source_content_sha256, source_byte_size, source_bytes, created_at)
SELECT DISTINCT ON (import_session_id)
       import_session_id, source_content_sha256, source_byte_size, source_bytes, created_at
  FROM public.import_source_streams
 ORDER BY import_session_id, created_at, source_stream_ref;

-- A stream now requires its session source, and deleting the source removes
-- the streams. The existing session index leads with the key's column.
ALTER TABLE public.import_source_streams DROP CONSTRAINT import_source_streams_import_session_id_fkey;
ALTER TABLE public.import_source_streams ADD CONSTRAINT import_source_streams_import_session_id_fkey FOREIGN KEY (import_session_id) REFERENCES public.import_session_sources(import_session_id) ON DELETE CASCADE ON UPDATE NO ACTION;
ALTER TABLE public.import_source_streams DROP CONSTRAINT import_source_streams_sha_ck;
ALTER TABLE public.import_source_streams DROP CONSTRAINT import_source_streams_source_byte_size_ck;
ALTER TABLE public.import_source_streams DROP COLUMN source_content_sha256;
ALTER TABLE public.import_source_streams DROP COLUMN source_media_type;
ALTER TABLE public.import_source_streams DROP COLUMN source_byte_size;
ALTER TABLE public.import_source_streams DROP COLUMN source_bytes;

-- +goose Down
-- Each stream takes back a copy of its session source and the media type of
-- its session. A session whose discovery had not finished has a source and
-- no stream, so its source is lost; its discovery job then finds no units.
ALTER TABLE public.import_source_streams ADD COLUMN source_content_sha256 text;
ALTER TABLE public.import_source_streams ADD COLUMN source_media_type text;
ALTER TABLE public.import_source_streams ADD COLUMN source_byte_size bigint;
ALTER TABLE public.import_source_streams ADD COLUMN source_bytes bytea;
ALTER TABLE public.import_source_streams ALTER COLUMN source_bytes SET STORAGE EXTERNAL;
UPDATE public.import_source_streams AS stream
   SET source_content_sha256 = source.source_content_sha256,
       source_media_type = session.source_media_type,
       source_byte_size = source.source_byte_size,
       source_bytes = source.source_bytes
  FROM public.import_session_sources AS source
  JOIN public.import_sessions AS session
    ON session.import_session_id = source.import_session_id
 WHERE source.import_session_id = stream.import_session_id;
ALTER TABLE public.import_source_streams ALTER COLUMN source_content_sha256 SET NOT NULL;
ALTER TABLE public.import_source_streams ALTER COLUMN source_media_type SET NOT NULL;
ALTER TABLE public.import_source_streams ALTER COLUMN source_byte_size SET NOT NULL;
ALTER TABLE public.import_source_streams ALTER COLUMN source_bytes SET NOT NULL;
ALTER TABLE public.import_source_streams ADD CONSTRAINT import_source_streams_sha_ck CHECK (source_content_sha256 ~ '^[0-9a-f]{64}$'::text);
ALTER TABLE public.import_source_streams ADD CONSTRAINT import_source_streams_source_byte_size_ck CHECK (source_byte_size >= 0 AND octet_length(source_bytes) = source_byte_size);
ALTER TABLE public.import_source_streams DROP CONSTRAINT import_source_streams_import_session_id_fkey;
ALTER TABLE public.import_source_streams ADD CONSTRAINT import_source_streams_import_session_id_fkey FOREIGN KEY (import_session_id) REFERENCES public.import_sessions(import_session_id) ON DELETE CASCADE ON UPDATE NO ACTION;
DROP TABLE public.import_session_sources;
