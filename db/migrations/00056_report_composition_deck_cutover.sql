-- +goose Up
-- Report Composition 2.3.0 adds required members to the deck document
-- `cartulary.report_composition.v2`: `dimmed` on a block, `dimmed_boxes` on a
-- diagram and `file_sha256` on an image block. The v2 document had not been
-- released, so the members join it under a pre-release cutover: a deck stored
-- before this step is not a supported input, and no reader for it is kept.
-- Every deck goes, with its exports and their PDFs, and so does every receipt
-- of a deck route, which would replay a response about a deck that is gone.

-- An export Job's frozen input holds a document of the old shape, which the
-- Job could not render. The step is refused, and nothing changes, while one
-- is queued, running or cancel-requested.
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

DELETE FROM public.route_idempotency
 WHERE route_key = ANY (ARRAY['report_compositions.create'::text, 'report_compositions.update'::text, 'report_compositions.retire'::text, 'report_compositions.exports.start'::text, 'report_compositions.exports.delete'::text]);
-- Exports, their PDF chunks and any frozen export input follow their deck.
DELETE FROM public.report_compositions;

-- +goose Down
-- The cutover removes data and changes no schema. Deleted decks, exports and
-- receipts do not return, so the rollback changes nothing.
SELECT 1;
