-- +goose Up
-- Keep both the audit and repair stable through validation of the constraint.
LOCK TABLE public.record_tags, public.change_set_mutations, public.timeline_grid_projection
    IN SHARE ROW EXCLUSIVE MODE;

-- Tag labels arrive in NFC. Also normalize historical decomposed spellings.
-- The two alphabets bridge PostgreSQL 18's Unicode 16 fold to Unicode 17.
-- +goose StatementBegin
CREATE FUNCTION public.links_tag_label_key_v1(label text) RETURNS text
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
    SET search_path = pg_catalog, public
AS $key$
    SELECT casefold(translate(normalize(label, NFC),
        U&'\A7CE\A7D2\A7D4\+016EA0\+016EA1\+016EA2\+016EA3\+016EA4\+016EA5\+016EA6\+016EA7\+016EA8\+016EA9\+016EAA\+016EAB\+016EAC\+016EAD\+016EAE\+016EAF\+016EB0\+016EB1\+016EB2\+016EB3\+016EB4\+016EB5\+016EB6\+016EB7\+016EB8',
        U&'\A7CF\A7D3\A7D5\+016EBB\+016EBC\+016EBD\+016EBE\+016EBF\+016EC0\+016EC1\+016EC2\+016EC3\+016EC4\+016EC5\+016EC6\+016EC7\+016EC8\+016EC9\+016ECA\+016ECB\+016ECC\+016ECD\+016ECE\+016ECF\+016ED0\+016ED1\+016ED2\+016ED3')
        COLLATE pg_catalog.pg_unicode_fast) COLLATE "C"
$key$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.links_tag_label_key_v1(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.links_tag_label_key_v1(text) TO cartulary_runtime;
GRANT EXECUTE ON FUNCTION public.links_tag_label_key_v1(text) TO cartulary_recovery;

-- +goose StatementBegin
DO $repair$
DECLARE
    collisions bigint;
    history_drift bigint;
BEGIN
    SELECT count(*) INTO collisions FROM (
        SELECT incident_id, record_id, public.links_tag_label_key_v1(tag_name) COLLATE "C"
        FROM public.record_tags WHERE deleted_at IS NULL
        GROUP BY 1, 2, 3 HAVING count(*) > 1
    ) duplicates;

    SELECT count(*) INTO history_drift
    FROM public.change_set_mutations m
    CROSS JOIN LATERAL (VALUES (m.before_value), (m.after_value)) AS history(item)
    WHERE m.target_kind = 'record_tag' AND item IS NOT NULL AND item <> 'null'::jsonb
      AND (item->>'tag_name' IS NULL OR
           (item->>'normalized_tag_name') COLLATE "C" IS DISTINCT FROM
           public.links_tag_label_key_v1(item->>'tag_name') COLLATE "C");

    IF collisions <> 0 OR history_drift <> 0 THEN
        RAISE EXCEPTION 'Links tag key audit: % active collisions, % immutable history mismatches', collisions, history_drift;
    END IF;

    IF EXISTS (SELECT FROM public.record_tags
               WHERE normalized_tag_name COLLATE "C" <> public.links_tag_label_key_v1(tag_name)) THEN
        -- Even a collision-free final set can swap two old keys. Rebuild
        -- the partial unique index under the lock in this transaction.
        DROP INDEX public.record_tags_active_unique_idx;
        WITH repaired AS (
            UPDATE public.record_tags
               SET normalized_tag_name = public.links_tag_label_key_v1(tag_name)
             WHERE normalized_tag_name COLLATE "C" <> public.links_tag_label_key_v1(tag_name)
            RETURNING incident_id, record_id
        )
        UPDATE public.timeline_grid_projection p
        SET tags = (
            SELECT coalesce(jsonb_agg(jsonb_build_object(
                'item_ref', 'record_tag:' || t.record_id::text || ':' || t.record_tag_id::text,
                'item_kind', 'tag', 'tag_id', t.record_tag_id,
                'display_text', t.tag_name
            ) ORDER BY public.links_tag_label_key_v1(t.tag_name) COLLATE "C", t.record_tag_id), '[]'::jsonb)
            FROM public.active_record_tags_v1 t
            WHERE (t.incident_id, t.record_id) = (p.incident_id, p.record_id)
        )
        WHERE (p.incident_id, p.record_id) IN (SELECT incident_id, record_id FROM repaired);
        CREATE UNIQUE INDEX record_tags_active_unique_idx ON public.record_tags
            (incident_id, record_id, normalized_tag_name) WHERE deleted_at IS NULL;
    END IF;
END
$repair$;
-- +goose StatementEnd

ALTER TABLE public.record_tags ADD CONSTRAINT record_tags_label_key_v1_ck
    CHECK (normalized_tag_name COLLATE "C" = public.links_tag_label_key_v1(tag_name));

-- +goose Down
-- Repaired keys stay canonical when rolling back the enforcement machinery.
ALTER TABLE public.record_tags DROP CONSTRAINT record_tags_label_key_v1_ck;
DROP FUNCTION public.links_tag_label_key_v1(text);
