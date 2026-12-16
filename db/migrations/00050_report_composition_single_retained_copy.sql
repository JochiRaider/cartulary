-- +goose Up
-- Each retained composition document is stored once, as the canonical bytes
-- its digest covers. The jsonb copies beside the version and preview-source
-- bytes were written with every row and read by nothing. jsonb reorders
-- members and drops duplicates, so neither copy was the canonical document,
-- and a reader that hashed one would compute a different digest.
ALTER TABLE public.report_composition_versions DROP CONSTRAINT report_composition_versions_canonical_composition_check;
ALTER TABLE public.report_composition_versions DROP COLUMN canonical_composition;

ALTER TABLE public.report_composition_preview_attempts DROP CONSTRAINT report_composition_preview_attempts_preview_source_json_check;
ALTER TABLE public.report_composition_preview_attempts DROP COLUMN preview_source_json;

-- +goose Down
-- Both copies return from the bytes they duplicated, with their declared
-- checks. They return at the end of each table.
ALTER TABLE public.report_composition_preview_attempts ADD COLUMN preview_source_json jsonb;
UPDATE public.report_composition_preview_attempts
   SET preview_source_json = convert_from(preview_source_bytes, 'UTF8')::jsonb;
ALTER TABLE public.report_composition_preview_attempts ALTER COLUMN preview_source_json SET NOT NULL;
ALTER TABLE public.report_composition_preview_attempts ADD CONSTRAINT report_composition_preview_attempts_preview_source_json_check CHECK (jsonb_typeof(preview_source_json) = 'object'::text);

ALTER TABLE public.report_composition_versions ADD COLUMN canonical_composition jsonb;
UPDATE public.report_composition_versions
   SET canonical_composition = convert_from(canonical_composition_bytes, 'UTF8')::jsonb;
ALTER TABLE public.report_composition_versions ALTER COLUMN canonical_composition SET NOT NULL;
ALTER TABLE public.report_composition_versions ADD CONSTRAINT report_composition_versions_canonical_composition_check CHECK (jsonb_typeof(canonical_composition) = 'object'::text);
