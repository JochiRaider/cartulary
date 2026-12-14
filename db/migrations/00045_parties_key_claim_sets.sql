-- +goose Up
-- Active key claims are kept for a set of Parties with one statement: the
-- expected claims, refresh and release take a record array and match it
-- with = ANY, so no plan of theirs reads Parties outside the set. The
-- single-record refresh the row triggers call passes a one-record set, and
-- the rebuild and validity check pass every Party.
DROP FUNCTION public.parties_active_key_claims_are_valid_v1();
DROP FUNCTION public.parties_rebuild_active_key_claims_v1();
DROP FUNCTION public.parties_refresh_active_key_claims_v1(target_party_record_id uuid);
DROP FUNCTION public.parties_release_active_key_claims_v1(target_party_record_id uuid);
DROP FUNCTION public.parties_expected_active_key_claims_v1(target_party_record_id uuid);

-- +goose StatementBegin
CREATE FUNCTION public.parties_expected_active_key_claims_v2(target_party_record_ids uuid[])
 RETURNS TABLE(incident_id uuid, key_kind text, normalized_value text, party_record_id uuid)
 LANGUAGE sql
 STABLE
 SET search_path = pg_catalog, public
AS $$
    SELECT p.incident_id,
           candidate.key_kind,
           public.parties_normalize_active_key_v1(
               candidate.key_kind,
               candidate.raw_value
           ) AS normalized_value,
           p.record_id AS party_record_id
      FROM public.parties p
      JOIN public.records r
        ON r.record_id = p.record_id
       AND r.incident_id = p.incident_id
       AND r.record_type = 'party'
      CROSS JOIN LATERAL (VALUES
          ('primary_email'::text, p.primary_email),
          ('external_ref'::text, p.external_ref)
      ) AS candidate(key_kind, raw_value)
     WHERE r.deleted_at IS NULL
       AND candidate.raw_value IS NOT NULL
       AND p.record_id = ANY(target_party_record_ids)
     ORDER BY p.incident_id,
              candidate.key_kind COLLATE "C",
              public.parties_normalize_active_key_v1(
                  candidate.key_kind,
                  candidate.raw_value
              ) COLLATE "C",
              p.record_id
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.parties_expected_active_key_claims_v2(target_party_record_ids uuid[]) FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.parties_release_active_key_claims_v2(target_party_record_ids uuid[])
 RETURNS bigint
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
DECLARE
    released_count bigint;
BEGIN
    DELETE FROM public.party_active_key_claims
     WHERE party_record_id = ANY(target_party_record_ids);
    GET DIAGNOSTICS released_count = ROW_COUNT;
    RETURN released_count;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.parties_release_active_key_claims_v2(target_party_record_ids uuid[]) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.parties_release_active_key_claims_v2(target_party_record_ids uuid[]) TO cartulary_runtime;

-- +goose StatementBegin
CREATE FUNCTION public.parties_refresh_active_key_claims_v2(target_party_record_ids uuid[])
 RETURNS bigint
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
DECLARE
    refreshed_count bigint;
BEGIN
    DELETE FROM public.party_active_key_claims
     WHERE party_record_id = ANY(target_party_record_ids);
    INSERT INTO public.party_active_key_claims (
        incident_id,
        key_kind,
        normalized_value,
        party_record_id
    )
    SELECT expected.incident_id,
           expected.key_kind,
           expected.normalized_value,
           expected.party_record_id
      FROM public.parties_expected_active_key_claims_v2(
          target_party_record_ids
      ) expected
     ORDER BY expected.incident_id, expected.key_kind COLLATE "C",
              expected.normalized_value COLLATE "C";
    GET DIAGNOSTICS refreshed_count = ROW_COUNT;
    RETURN refreshed_count;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.parties_refresh_active_key_claims_v2(target_party_record_ids uuid[]) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.parties_refresh_active_key_claims_v2(target_party_record_ids uuid[]) TO cartulary_runtime;

-- +goose StatementBegin
CREATE FUNCTION public.parties_refresh_active_key_claims_v1(target_party_record_id uuid)
 RETURNS bigint
 LANGUAGE sql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
    SELECT public.parties_refresh_active_key_claims_v2(ARRAY[target_party_record_id])
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.parties_refresh_active_key_claims_v1(target_party_record_id uuid) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.parties_refresh_active_key_claims_v1(target_party_record_id uuid) TO cartulary_runtime;

-- +goose StatementBegin
CREATE FUNCTION public.parties_rebuild_active_key_claims_v1()
 RETURNS bigint
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
DECLARE
    rebuilt_count bigint;
BEGIN
    LOCK TABLE public.records IN SHARE MODE;
    LOCK TABLE public.parties IN SHARE MODE;
    LOCK TABLE public.party_active_key_claims IN EXCLUSIVE MODE;
    DELETE FROM public.party_active_key_claims;
    INSERT INTO public.party_active_key_claims (
        incident_id,
        key_kind,
        normalized_value,
        party_record_id
    )
    SELECT incident_id, key_kind, normalized_value, party_record_id
      FROM public.parties_expected_active_key_claims_v2(ARRAY(SELECT record_id FROM public.parties))
     ORDER BY incident_id, key_kind COLLATE "C", normalized_value COLLATE "C";
    GET DIAGNOSTICS rebuilt_count = ROW_COUNT;
    RETURN rebuilt_count;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.parties_rebuild_active_key_claims_v1() FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.parties_rebuild_active_key_claims_v1() TO cartulary_recovery;

-- +goose StatementBegin
CREATE FUNCTION public.parties_active_key_claims_are_valid_v1()
 RETURNS boolean
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
    WITH expected AS (
        SELECT *
          FROM public.parties_expected_active_key_claims_v2(ARRAY(SELECT record_id FROM public.parties))
    ), difference AS (
        (SELECT * FROM expected
         EXCEPT
         SELECT incident_id, key_kind, normalized_value, party_record_id
           FROM public.party_active_key_claims)
        UNION ALL
        (SELECT incident_id, key_kind, normalized_value, party_record_id
           FROM public.party_active_key_claims
         EXCEPT
         SELECT * FROM expected)
    )
    SELECT NOT EXISTS (SELECT 1 FROM difference)
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.parties_active_key_claims_are_valid_v1() FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.parties_active_key_claims_are_valid_v1() TO cartulary_recovery;

-- +goose Down
DROP FUNCTION public.parties_active_key_claims_are_valid_v1();
DROP FUNCTION public.parties_rebuild_active_key_claims_v1();
DROP FUNCTION public.parties_refresh_active_key_claims_v1(target_party_record_id uuid);
DROP FUNCTION public.parties_refresh_active_key_claims_v2(target_party_record_ids uuid[]);
DROP FUNCTION public.parties_release_active_key_claims_v2(target_party_record_ids uuid[]);
DROP FUNCTION public.parties_expected_active_key_claims_v2(target_party_record_ids uuid[]);

-- +goose StatementBegin
CREATE FUNCTION public.parties_expected_active_key_claims_v1(target_party_record_id uuid)
 RETURNS TABLE(incident_id uuid, key_kind text, normalized_value text, party_record_id uuid)
 LANGUAGE sql
 STABLE
 SET search_path = pg_catalog, public
AS $$
    SELECT p.incident_id,
           candidate.key_kind,
           public.parties_normalize_active_key_v1(
               candidate.key_kind,
               candidate.raw_value
           ) AS normalized_value,
           p.record_id AS party_record_id
      FROM public.parties p
      JOIN public.records r
        ON r.record_id = p.record_id
       AND r.incident_id = p.incident_id
       AND r.record_type = 'party'
      CROSS JOIN LATERAL (VALUES
          ('primary_email'::text, p.primary_email),
          ('external_ref'::text, p.external_ref)
      ) AS candidate(key_kind, raw_value)
     WHERE r.deleted_at IS NULL
       AND candidate.raw_value IS NOT NULL
       AND (target_party_record_id IS NULL
            OR p.record_id = target_party_record_id)
     ORDER BY p.incident_id,
              candidate.key_kind COLLATE "C",
              public.parties_normalize_active_key_v1(
                  candidate.key_kind,
                  candidate.raw_value
              ) COLLATE "C",
              p.record_id
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.parties_expected_active_key_claims_v1(target_party_record_id uuid) FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION public.parties_release_active_key_claims_v1(target_party_record_id uuid)
 RETURNS bigint
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
DECLARE
    released_count bigint;
BEGIN
    DELETE FROM public.party_active_key_claims
     WHERE party_record_id = target_party_record_id;
    GET DIAGNOSTICS released_count = ROW_COUNT;
    RETURN released_count;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.parties_release_active_key_claims_v1(target_party_record_id uuid) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.parties_release_active_key_claims_v1(target_party_record_id uuid) TO cartulary_runtime;

-- +goose StatementBegin
CREATE FUNCTION public.parties_active_key_claims_are_valid_v1()
 RETURNS boolean
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
    WITH expected AS (
        SELECT *
          FROM public.parties_expected_active_key_claims_v1(NULL::uuid)
    ), difference AS (
        (SELECT * FROM expected
         EXCEPT
         SELECT incident_id, key_kind, normalized_value, party_record_id
           FROM public.party_active_key_claims)
        UNION ALL
        (SELECT incident_id, key_kind, normalized_value, party_record_id
           FROM public.party_active_key_claims
         EXCEPT
         SELECT * FROM expected)
    )
    SELECT NOT EXISTS (SELECT 1 FROM difference)
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.parties_active_key_claims_are_valid_v1() FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.parties_active_key_claims_are_valid_v1() TO cartulary_recovery;

-- +goose StatementBegin
CREATE FUNCTION public.parties_rebuild_active_key_claims_v1()
 RETURNS bigint
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
DECLARE
    rebuilt_count bigint;
BEGIN
    LOCK TABLE public.records IN SHARE MODE;
    LOCK TABLE public.parties IN SHARE MODE;
    LOCK TABLE public.party_active_key_claims IN EXCLUSIVE MODE;
    DELETE FROM public.party_active_key_claims;
    INSERT INTO public.party_active_key_claims (
        incident_id,
        key_kind,
        normalized_value,
        party_record_id
    )
    SELECT incident_id, key_kind, normalized_value, party_record_id
      FROM public.parties_expected_active_key_claims_v1(NULL::uuid)
     ORDER BY incident_id, key_kind COLLATE "C", normalized_value COLLATE "C";
    GET DIAGNOSTICS rebuilt_count = ROW_COUNT;
    RETURN rebuilt_count;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.parties_rebuild_active_key_claims_v1() FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.parties_rebuild_active_key_claims_v1() TO cartulary_recovery;

-- +goose StatementBegin
CREATE FUNCTION public.parties_refresh_active_key_claims_v1(target_party_record_id uuid)
 RETURNS bigint
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path = pg_catalog, public
AS $$
DECLARE
    refreshed_count bigint;
BEGIN
    DELETE FROM public.party_active_key_claims
     WHERE party_record_id = target_party_record_id;
    INSERT INTO public.party_active_key_claims (
        incident_id,
        key_kind,
        normalized_value,
        party_record_id
    )
    SELECT expected.incident_id,
           expected.key_kind,
           expected.normalized_value,
           expected.party_record_id
      FROM public.parties_expected_active_key_claims_v1(
          target_party_record_id
      ) expected
     ORDER BY expected.incident_id, expected.key_kind COLLATE "C",
              expected.normalized_value COLLATE "C";
    GET DIAGNOSTICS refreshed_count = ROW_COUNT;
    RETURN refreshed_count;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.parties_refresh_active_key_claims_v1(target_party_record_id uuid) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.parties_refresh_active_key_claims_v1(target_party_record_id uuid) TO cartulary_runtime;
