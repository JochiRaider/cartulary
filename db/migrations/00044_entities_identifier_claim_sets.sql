-- +goose Up
-- Active identifier claims are kept for a set of records with one statement:
-- the expected claims, refresh and release take a record array and match it
-- with = ANY, so no plan of theirs reads records outside the set. The
-- single-record refresh the row triggers call passes a one-record set, and
-- the rebuild and validity check pass every host and identity record.
DROP FUNCTION public.entities_active_identifier_claims_are_valid_v1();
DROP FUNCTION public.entities_rebuild_active_identifier_claims_v1();
DROP FUNCTION public.entities_refresh_active_identifier_claims_v1(target_record_id uuid);
DROP FUNCTION public.entities_release_active_identifier_claims_v1(target_record_id uuid);
DROP FUNCTION public.entities_expected_active_identifier_claims_v1(target_record_id uuid);

-- +goose StatementBegin
CREATE FUNCTION public.entities_expected_active_identifier_claims_v2(target_record_ids uuid[])
 RETURNS TABLE(incident_id uuid, entity_type text, identifier_type text, normalized_value text, record_id uuid)
 LANGUAGE sql
 STABLE
 SET search_path = pg_catalog, public
AS $$
    SELECT DISTINCT expected.incident_id, expected.entity_type,
           expected.identifier_type, expected.normalized_value,
           expected.record_id
      FROM (
        SELECT h.incident_id, 'host'::text AS entity_type,
               candidate.identifier_type,
               public.entities_normalize_identifier_v1(
                   candidate.identifier_type,
                   candidate.raw_value
               ) AS normalized_value,
               h.record_id
          FROM public.hosts h
          JOIN public.records r
            ON r.record_id = h.record_id
           AND r.incident_id = h.incident_id
           AND r.record_type = 'host'
          CROSS JOIN LATERAL (VALUES
              ('aad_device_id'::text, h.aad_device_id),
              ('fqdn'::text, h.fqdn),
              ('hostname'::text, h.hostname)
          ) AS candidate(identifier_type, raw_value)
         WHERE r.deleted_at IS NULL
           AND h.host_state IN ('stub', 'canonical')
           AND candidate.raw_value IS NOT NULL
           AND h.record_id = ANY(target_record_ids)
        UNION ALL
        SELECT i.incident_id, 'identity'::text,
               candidate.identifier_type,
               public.entities_normalize_identifier_v1(
                   candidate.identifier_type,
                   candidate.raw_value
               ),
               i.record_id
          FROM public.identities i
          JOIN public.records r
            ON r.record_id = i.record_id
           AND r.incident_id = i.incident_id
           AND r.record_type = 'identity'
          CROSS JOIN LATERAL (VALUES
              ('aad_object_id'::text, i.aad_object_id),
              ('sid'::text, i.sid),
              ('upn'::text, i.upn),
              ('email'::text, i.email::text),
              ('sam_account_name'::text, i.sam_account_name)
          ) AS candidate(identifier_type, raw_value)
         WHERE r.deleted_at IS NULL
           AND i.identity_state IN ('stub', 'canonical')
           AND candidate.raw_value IS NOT NULL
           AND i.record_id = ANY(target_record_ids)
        UNION ALL
        SELECT p.incident_id, p.entity_type, p.identifier_type,
               p.normalized_value, p.record_id
          FROM public.entity_preserved_identifiers p
          JOIN public.records r
            ON r.record_id = p.record_id
           AND r.incident_id = p.incident_id
           AND r.record_type = p.entity_type
          LEFT JOIN public.hosts h
            ON p.entity_type = 'host'
           AND h.record_id = p.record_id
          LEFT JOIN public.identities i
            ON p.entity_type = 'identity'
           AND i.record_id = p.record_id
         WHERE r.deleted_at IS NULL
           AND p.deleted_at IS NULL
           AND p.classification = 'exact_match_reuse'
           AND p.record_id = ANY(target_record_ids)
           AND (
               (p.entity_type = 'host'
                   AND h.host_state IN ('stub', 'canonical'))
               OR (p.entity_type = 'identity'
                   AND i.identity_state IN ('stub', 'canonical'))
           )
      ) AS expected
     WHERE expected.normalized_value IS NOT NULL
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.entities_expected_active_identifier_claims_v2(target_record_ids uuid[]) FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.entities_release_active_identifier_claims_v2(target_record_ids uuid[])
 RETURNS bigint
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
DECLARE
    released_count bigint;
BEGIN
    DELETE FROM public.entity_active_identifier_claims
     WHERE record_id = ANY(target_record_ids);
    GET DIAGNOSTICS released_count = ROW_COUNT;
    RETURN released_count;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.entities_release_active_identifier_claims_v2(target_record_ids uuid[]) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.entities_release_active_identifier_claims_v2(target_record_ids uuid[]) TO cartulary_runtime;

-- +goose StatementBegin
CREATE FUNCTION public.entities_refresh_active_identifier_claims_v2(target_record_ids uuid[])
 RETURNS bigint
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
DECLARE
    refreshed_count bigint;
BEGIN
    DELETE FROM public.entity_active_identifier_claims
     WHERE record_id = ANY(target_record_ids);
    INSERT INTO public.entity_active_identifier_claims (
        incident_id,
        entity_type,
        identifier_type,
        normalized_value,
        record_id
    )
    SELECT expected.incident_id, expected.entity_type,
           expected.identifier_type, expected.normalized_value,
           expected.record_id
      FROM public.entities_expected_active_identifier_claims_v2(
          target_record_ids
      ) expected
     ORDER BY expected.incident_id, expected.entity_type,
              expected.identifier_type, expected.normalized_value;
    GET DIAGNOSTICS refreshed_count = ROW_COUNT;
    RETURN refreshed_count;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.entities_refresh_active_identifier_claims_v2(target_record_ids uuid[]) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.entities_refresh_active_identifier_claims_v2(target_record_ids uuid[]) TO cartulary_runtime;

-- +goose StatementBegin
CREATE FUNCTION public.entities_refresh_active_identifier_claims_v1(target_record_id uuid)
 RETURNS bigint
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
    SELECT public.entities_refresh_active_identifier_claims_v2(ARRAY[target_record_id])
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.entities_refresh_active_identifier_claims_v1(target_record_id uuid) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.entities_refresh_active_identifier_claims_v1(target_record_id uuid) TO cartulary_runtime;

-- +goose StatementBegin
CREATE FUNCTION public.entities_rebuild_active_identifier_claims_v1()
 RETURNS bigint
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
DECLARE
    rebuilt_count bigint;
BEGIN
    LOCK TABLE public.records IN SHARE MODE;
    LOCK TABLE public.hosts IN SHARE MODE;
    LOCK TABLE public.identities IN SHARE MODE;
    LOCK TABLE public.entity_preserved_identifiers IN SHARE MODE;
    LOCK TABLE public.entity_active_identifier_claims IN EXCLUSIVE MODE;
    DELETE FROM public.entity_active_identifier_claims;
    INSERT INTO public.entity_active_identifier_claims (
        incident_id,
        entity_type,
        identifier_type,
        normalized_value,
        record_id
    )
    SELECT incident_id, entity_type, identifier_type,
           normalized_value, record_id
      FROM public.entities_expected_active_identifier_claims_v2(ARRAY(
          SELECT record_id FROM public.hosts
          UNION ALL
          SELECT record_id FROM public.identities
      ))
     ORDER BY incident_id, entity_type, identifier_type, normalized_value;
    GET DIAGNOSTICS rebuilt_count = ROW_COUNT;
    RETURN rebuilt_count;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.entities_rebuild_active_identifier_claims_v1() FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.entities_rebuild_active_identifier_claims_v1() TO cartulary_recovery;

-- +goose StatementBegin
CREATE FUNCTION public.entities_active_identifier_claims_are_valid_v1()
 RETURNS boolean
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
    WITH expected AS (
        SELECT *
          FROM public.entities_expected_active_identifier_claims_v2(ARRAY(
              SELECT record_id FROM public.hosts
              UNION ALL
              SELECT record_id FROM public.identities
          ))
    ), difference AS (
        (SELECT * FROM expected
         EXCEPT
         SELECT incident_id, entity_type, identifier_type,
                normalized_value, record_id
           FROM public.entity_active_identifier_claims)
        UNION ALL
        (SELECT incident_id, entity_type, identifier_type,
                normalized_value, record_id
           FROM public.entity_active_identifier_claims
         EXCEPT
         SELECT * FROM expected)
    )
    SELECT NOT EXISTS (SELECT 1 FROM difference)
    AND NOT EXISTS (
        SELECT 1 FROM public.hosts h FULL JOIN public.records r
          ON r.record_id=h.record_id AND r.record_type='host'
        LEFT JOIN public.hosts target ON target.record_id=h.merged_into_record_id
        WHERE (h.record_id IS NOT NULL OR r.record_type='host') AND (
          h.record_id IS NULL OR r.record_id IS NULL
          OR (h.incident_id,h.row_version,h.created_at,h.updated_at,h.created_by_user_id,h.updated_by_user_id)
             IS DISTINCT FROM (r.incident_id,r.row_version,r.created_at,r.updated_at,r.created_by_user_id,r.updated_by_user_id)
          OR (h.host_state='merged' AND (target.record_id IS NULL OR target.record_id=h.record_id
             OR target.incident_id IS DISTINCT FROM h.incident_id OR target.host_state='merged')))
    )
    AND NOT EXISTS (
        SELECT 1 FROM public.identities i FULL JOIN public.records r
          ON r.record_id=i.record_id AND r.record_type='identity'
        LEFT JOIN public.identities target ON target.record_id=i.merged_into_record_id
        WHERE (i.record_id IS NOT NULL OR r.record_type='identity') AND (
          i.record_id IS NULL OR r.record_id IS NULL
          OR (i.incident_id,i.row_version,i.created_at,i.updated_at,i.created_by_user_id,i.updated_by_user_id)
             IS DISTINCT FROM (r.incident_id,r.row_version,r.created_at,r.updated_at,r.created_by_user_id,r.updated_by_user_id)
          OR (i.identity_state='merged' AND (target.record_id IS NULL OR target.record_id=i.record_id
             OR target.incident_id IS DISTINCT FROM i.incident_id OR target.identity_state='merged')))
    )
    AND NOT EXISTS (
        SELECT 1 FROM public.entity_aliases a
        WHERE a.raw_text IS DISTINCT FROM normalize(public.entities_trim_unicode_space_v1(a.raw_text), NFC)
           OR a.normalized_text::text IS DISTINCT FROM a.raw_text
           OR (a.entity_type='host' AND NOT EXISTS (SELECT 1 FROM public.hosts h WHERE h.record_id=a.record_id AND h.incident_id=a.incident_id))
           OR (a.entity_type='identity' AND NOT EXISTS (SELECT 1 FROM public.identities i WHERE i.record_id=a.record_id AND i.incident_id=a.incident_id))
    )
    AND NOT EXISTS (
        SELECT 1 FROM public.entity_preserved_identifiers p
        WHERE public.entities_normalize_identifier_v1(p.identifier_type,p.raw_value) IS NULL
           OR p.normalized_value IS DISTINCT FROM public.entities_normalize_identifier_v1(p.identifier_type,p.raw_value)
           OR NOT ((p.entity_type='host' AND p.identifier_type IN ('aad_device_id','fqdn','hostname'))
              OR (p.entity_type='identity' AND p.identifier_type IN ('aad_object_id','sid','upn','email','sam_account_name')))
           OR (p.entity_type='host' AND NOT EXISTS (SELECT 1 FROM public.hosts h WHERE h.record_id=p.record_id AND h.incident_id=p.incident_id))
           OR (p.entity_type='identity' AND NOT EXISTS (SELECT 1 FROM public.identities i WHERE i.record_id=p.record_id AND i.incident_id=p.incident_id))
    )
    AND NOT EXISTS (
        SELECT 1 FROM public.entity_mentions m
        JOIN public.records source ON source.record_id=m.source_record_id
        LEFT JOIN public.records target ON target.record_id=m.resolved_record_id
        WHERE m.resolution_status='resolved' AND (target.record_id IS NULL
          OR target.incident_id IS DISTINCT FROM source.incident_id
          OR target.record_type IS DISTINCT FROM m.entity_type)
    )
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.entities_active_identifier_claims_are_valid_v1() FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.entities_active_identifier_claims_are_valid_v1() TO cartulary_recovery;

-- +goose Down
DROP FUNCTION public.entities_active_identifier_claims_are_valid_v1();
DROP FUNCTION public.entities_rebuild_active_identifier_claims_v1();
DROP FUNCTION public.entities_refresh_active_identifier_claims_v1(target_record_id uuid);
DROP FUNCTION public.entities_refresh_active_identifier_claims_v2(target_record_ids uuid[]);
DROP FUNCTION public.entities_release_active_identifier_claims_v2(target_record_ids uuid[]);
DROP FUNCTION public.entities_expected_active_identifier_claims_v2(target_record_ids uuid[]);

-- +goose StatementBegin
CREATE FUNCTION public.entities_expected_active_identifier_claims_v1(target_record_id uuid)
 RETURNS TABLE(incident_id uuid, entity_type text, identifier_type text, normalized_value text, record_id uuid)
 LANGUAGE sql
 STABLE
 SET search_path = pg_catalog, public
AS $$
    SELECT DISTINCT expected.incident_id, expected.entity_type,
           expected.identifier_type, expected.normalized_value,
           expected.record_id
      FROM (
        SELECT h.incident_id, 'host'::text AS entity_type,
               candidate.identifier_type,
               public.entities_normalize_identifier_v1(
                   candidate.identifier_type,
                   candidate.raw_value
               ) AS normalized_value,
               h.record_id
          FROM public.hosts h
          JOIN public.records r
            ON r.record_id = h.record_id
           AND r.incident_id = h.incident_id
           AND r.record_type = 'host'
          CROSS JOIN LATERAL (VALUES
              ('aad_device_id'::text, h.aad_device_id),
              ('fqdn'::text, h.fqdn),
              ('hostname'::text, h.hostname)
          ) AS candidate(identifier_type, raw_value)
         WHERE r.deleted_at IS NULL
           AND h.host_state IN ('stub', 'canonical')
           AND candidate.raw_value IS NOT NULL
           AND (target_record_id IS NULL OR h.record_id = target_record_id)
        UNION ALL
        SELECT i.incident_id, 'identity'::text,
               candidate.identifier_type,
               public.entities_normalize_identifier_v1(
                   candidate.identifier_type,
                   candidate.raw_value
               ),
               i.record_id
          FROM public.identities i
          JOIN public.records r
            ON r.record_id = i.record_id
           AND r.incident_id = i.incident_id
           AND r.record_type = 'identity'
          CROSS JOIN LATERAL (VALUES
              ('aad_object_id'::text, i.aad_object_id),
              ('sid'::text, i.sid),
              ('upn'::text, i.upn),
              ('email'::text, i.email::text),
              ('sam_account_name'::text, i.sam_account_name)
          ) AS candidate(identifier_type, raw_value)
         WHERE r.deleted_at IS NULL
           AND i.identity_state IN ('stub', 'canonical')
           AND candidate.raw_value IS NOT NULL
           AND (target_record_id IS NULL OR i.record_id = target_record_id)
        UNION ALL
        SELECT p.incident_id, p.entity_type, p.identifier_type,
               p.normalized_value, p.record_id
          FROM public.entity_preserved_identifiers p
          JOIN public.records r
            ON r.record_id = p.record_id
           AND r.incident_id = p.incident_id
           AND r.record_type = p.entity_type
          LEFT JOIN public.hosts h
            ON p.entity_type = 'host'
           AND h.record_id = p.record_id
          LEFT JOIN public.identities i
            ON p.entity_type = 'identity'
           AND i.record_id = p.record_id
         WHERE r.deleted_at IS NULL
           AND p.deleted_at IS NULL
           AND p.classification = 'exact_match_reuse'
           AND (target_record_id IS NULL OR p.record_id = target_record_id)
           AND (
               (p.entity_type = 'host'
                   AND h.host_state IN ('stub', 'canonical'))
               OR (p.entity_type = 'identity'
                   AND i.identity_state IN ('stub', 'canonical'))
           )
      ) AS expected
     WHERE expected.normalized_value IS NOT NULL
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.entities_expected_active_identifier_claims_v1(target_record_id uuid) FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.entities_release_active_identifier_claims_v1(target_record_id uuid)
 RETURNS bigint
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
DECLARE
    released_count bigint;
BEGIN
    DELETE FROM public.entity_active_identifier_claims
     WHERE record_id = target_record_id;
    GET DIAGNOSTICS released_count = ROW_COUNT;
    RETURN released_count;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.entities_release_active_identifier_claims_v1(target_record_id uuid) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.entities_release_active_identifier_claims_v1(target_record_id uuid) TO cartulary_runtime;

-- +goose StatementBegin
CREATE FUNCTION public.entities_active_identifier_claims_are_valid_v1()
 RETURNS boolean
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
    WITH expected AS (
        SELECT *
          FROM public.entities_expected_active_identifier_claims_v1(NULL::uuid)
    ), difference AS (
        (SELECT * FROM expected
         EXCEPT
         SELECT incident_id, entity_type, identifier_type,
                normalized_value, record_id
           FROM public.entity_active_identifier_claims)
        UNION ALL
        (SELECT incident_id, entity_type, identifier_type,
                normalized_value, record_id
           FROM public.entity_active_identifier_claims
         EXCEPT
         SELECT * FROM expected)
    )
    SELECT NOT EXISTS (SELECT 1 FROM difference)
    AND NOT EXISTS (
        SELECT 1 FROM public.hosts h FULL JOIN public.records r
          ON r.record_id=h.record_id AND r.record_type='host'
        LEFT JOIN public.hosts target ON target.record_id=h.merged_into_record_id
        WHERE (h.record_id IS NOT NULL OR r.record_type='host') AND (
          h.record_id IS NULL OR r.record_id IS NULL
          OR (h.incident_id,h.row_version,h.created_at,h.updated_at,h.created_by_user_id,h.updated_by_user_id)
             IS DISTINCT FROM (r.incident_id,r.row_version,r.created_at,r.updated_at,r.created_by_user_id,r.updated_by_user_id)
          OR (h.host_state='merged' AND (target.record_id IS NULL OR target.record_id=h.record_id
             OR target.incident_id IS DISTINCT FROM h.incident_id OR target.host_state='merged')))
    )
    AND NOT EXISTS (
        SELECT 1 FROM public.identities i FULL JOIN public.records r
          ON r.record_id=i.record_id AND r.record_type='identity'
        LEFT JOIN public.identities target ON target.record_id=i.merged_into_record_id
        WHERE (i.record_id IS NOT NULL OR r.record_type='identity') AND (
          i.record_id IS NULL OR r.record_id IS NULL
          OR (i.incident_id,i.row_version,i.created_at,i.updated_at,i.created_by_user_id,i.updated_by_user_id)
             IS DISTINCT FROM (r.incident_id,r.row_version,r.created_at,r.updated_at,r.created_by_user_id,r.updated_by_user_id)
          OR (i.identity_state='merged' AND (target.record_id IS NULL OR target.record_id=i.record_id
             OR target.incident_id IS DISTINCT FROM i.incident_id OR target.identity_state='merged')))
    )
    AND NOT EXISTS (
        SELECT 1 FROM public.entity_aliases a
        WHERE a.raw_text IS DISTINCT FROM normalize(public.entities_trim_unicode_space_v1(a.raw_text), NFC)
           OR a.normalized_text::text IS DISTINCT FROM a.raw_text
           OR (a.entity_type='host' AND NOT EXISTS (SELECT 1 FROM public.hosts h WHERE h.record_id=a.record_id AND h.incident_id=a.incident_id))
           OR (a.entity_type='identity' AND NOT EXISTS (SELECT 1 FROM public.identities i WHERE i.record_id=a.record_id AND i.incident_id=a.incident_id))
    )
    AND NOT EXISTS (
        SELECT 1 FROM public.entity_preserved_identifiers p
        WHERE public.entities_normalize_identifier_v1(p.identifier_type,p.raw_value) IS NULL
           OR p.normalized_value IS DISTINCT FROM public.entities_normalize_identifier_v1(p.identifier_type,p.raw_value)
           OR NOT ((p.entity_type='host' AND p.identifier_type IN ('aad_device_id','fqdn','hostname'))
              OR (p.entity_type='identity' AND p.identifier_type IN ('aad_object_id','sid','upn','email','sam_account_name')))
           OR (p.entity_type='host' AND NOT EXISTS (SELECT 1 FROM public.hosts h WHERE h.record_id=p.record_id AND h.incident_id=p.incident_id))
           OR (p.entity_type='identity' AND NOT EXISTS (SELECT 1 FROM public.identities i WHERE i.record_id=p.record_id AND i.incident_id=p.incident_id))
    )
    AND NOT EXISTS (
        SELECT 1 FROM public.entity_mentions m
        JOIN public.records source ON source.record_id=m.source_record_id
        LEFT JOIN public.records target ON target.record_id=m.resolved_record_id
        WHERE m.resolution_status='resolved' AND (target.record_id IS NULL
          OR target.incident_id IS DISTINCT FROM source.incident_id
          OR target.record_type IS DISTINCT FROM m.entity_type)
    )
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.entities_active_identifier_claims_are_valid_v1() FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.entities_active_identifier_claims_are_valid_v1() TO cartulary_recovery;

-- +goose StatementBegin
CREATE FUNCTION public.entities_rebuild_active_identifier_claims_v1()
 RETURNS bigint
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
DECLARE
    rebuilt_count bigint;
BEGIN
    LOCK TABLE public.records IN SHARE MODE;
    LOCK TABLE public.hosts IN SHARE MODE;
    LOCK TABLE public.identities IN SHARE MODE;
    LOCK TABLE public.entity_preserved_identifiers IN SHARE MODE;
    LOCK TABLE public.entity_active_identifier_claims IN EXCLUSIVE MODE;
    DELETE FROM public.entity_active_identifier_claims;
    INSERT INTO public.entity_active_identifier_claims (
        incident_id,
        entity_type,
        identifier_type,
        normalized_value,
        record_id
    )
    SELECT incident_id, entity_type, identifier_type,
           normalized_value, record_id
      FROM public.entities_expected_active_identifier_claims_v1(NULL::uuid)
     ORDER BY incident_id, entity_type, identifier_type, normalized_value;
    GET DIAGNOSTICS rebuilt_count = ROW_COUNT;
    RETURN rebuilt_count;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.entities_rebuild_active_identifier_claims_v1() FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.entities_rebuild_active_identifier_claims_v1() TO cartulary_recovery;

-- +goose StatementBegin
CREATE FUNCTION public.entities_refresh_active_identifier_claims_v1(target_record_id uuid)
 RETURNS bigint
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
DECLARE
    refreshed_count bigint;
BEGIN
    DELETE FROM public.entity_active_identifier_claims
     WHERE record_id = target_record_id;
    INSERT INTO public.entity_active_identifier_claims (
        incident_id,
        entity_type,
        identifier_type,
        normalized_value,
        record_id
    )
    SELECT expected.incident_id, expected.entity_type,
           expected.identifier_type, expected.normalized_value,
           expected.record_id
      FROM public.entities_expected_active_identifier_claims_v1(
          target_record_id
      ) expected
     ORDER BY expected.incident_id, expected.entity_type,
              expected.identifier_type, expected.normalized_value;
    GET DIAGNOSTICS refreshed_count = ROW_COUNT;
    RETURN refreshed_count;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.entities_refresh_active_identifier_claims_v1(target_record_id uuid) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.entities_refresh_active_identifier_claims_v1(target_record_id uuid) TO cartulary_runtime;
