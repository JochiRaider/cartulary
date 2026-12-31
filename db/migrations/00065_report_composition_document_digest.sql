-- +goose Up
-- A deck's digest is the SHA-256 of its stored document. The server checks the
-- pair when it writes a deck. This check holds every other writer to it, so no
-- read meets a document beside the digest of another. A table that already
-- holds such a pair ends the migration.
ALTER TABLE public.report_compositions ADD CONSTRAINT report_compositions_document_digest_ck CHECK (document_sha256 = encode(sha256(document_bytes), 'hex'::text));

-- +goose Down
ALTER TABLE public.report_compositions DROP CONSTRAINT report_compositions_document_digest_ck;
