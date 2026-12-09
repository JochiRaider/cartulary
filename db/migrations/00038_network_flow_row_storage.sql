-- +goose Up
-- Network Flow rows repeated values that their table already determines.
-- Retained unmapped cells repeated their header text and two digests on every
-- row: about 29 KB of stored JSON for each 1 KB row of a 116-column export.
-- Direction evidence repeated the table's input keys, ordinals and header
-- digests, and the observation source reference repeated the table's source
-- columns. A table now keeps its unmapped header text and its evidence inputs
-- once. A row keeps its non-empty unmapped values, its evidence slot, roles and
-- input value digests, and no source reference. Reads rebuild the public
-- unmapped_raw, direction_evidence and observation_source_ref objects, so row
-- objects and digests are unchanged (NF-REQ-080g, NF-REQ-106a, NF-REQ-109a).

-- A table's evidence inputs are the inputs of its approved mapping without
-- the row's value digests: four declared inputs or six Flow Search inputs, in
-- NF-REQ-080f order, each with a unique positive ordinal and a header digest.
-- +goose StatementBegin
CREATE FUNCTION public.network_flow_direction_evidence_inputs_are_valid_v1(inputs jsonb, source_profile text)
RETURNS boolean LANGUAGE plpgsql IMMUTABLE PARALLEL SAFE SET search_path = pg_catalog, public AS $$
DECLARE
    expected text[]; item jsonb; ordinals text[] := '{}';
BEGIN
    IF jsonb_typeof(inputs) IS DISTINCT FROM 'array' OR source_profile IS NULL THEN RETURN false; END IF;
    expected := CASE source_profile
        WHEN 'cisco_sna_flow_search_csv_v2' THEN ARRAY['network_flow.input_first_ip','network_flow.input_first_port','network_flow.input_first_orientation','network_flow.input_second_ip','network_flow.input_second_port','network_flow.input_second_orientation']
        WHEN 'cisco_sna_netflow_csv_v2' THEN ARRAY['network_flow.input_first_ip','network_flow.input_first_port','network_flow.input_second_ip','network_flow.input_second_port']
    END;
    IF expected IS NULL OR jsonb_array_length(inputs) <> cardinality(expected) THEN RETURN false; END IF;
    FOR input_index IN 1..cardinality(expected) LOOP
        item := inputs->(input_index-1);
        IF jsonb_typeof(item) IS DISTINCT FROM 'object'
           OR item - ARRAY['input_key','source_column_ordinal','raw_header_sha256'] <> '{}'::jsonb
           OR NOT (item ?& ARRAY['input_key','source_column_ordinal','raw_header_sha256'])
           OR jsonb_typeof(item->'input_key') <> 'string' OR item->>'input_key' <> expected[input_index]
           OR jsonb_typeof(item->'source_column_ordinal') <> 'number' OR (item->>'source_column_ordinal') !~ '^[1-9][0-9]*$'
           OR NOT pg_input_is_valid(item->>'source_column_ordinal', 'bigint')
           OR (item->>'source_column_ordinal') = ANY(ordinals)
           OR jsonb_typeof(item->'raw_header_sha256') <> 'string'
           OR NOT (char_length(item->>'raw_header_sha256') = 64 AND (item->>'raw_header_sha256') ~ '^[0-9a-f]+$') THEN RETURN false; END IF;
        ordinals := array_append(ordinals, item->>'source_column_ordinal');
    END LOOP;
    RETURN true;
END
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.network_flow_direction_evidence_inputs_are_valid_v1(jsonb,text) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.network_flow_direction_evidence_inputs_are_valid_v1(jsonb,text) TO cartulary_runtime, cartulary_recovery;

ALTER TABLE public.network_flow_tables
    ADD COLUMN unmapped_source_columns jsonb DEFAULT '{}'::jsonb NOT NULL,
    ADD COLUMN direction_evidence_inputs jsonb;

-- Every accepted row of a table retains the same unmapped columns and the same
-- evidence inputs, so the first row supplies the table's. A table always has
-- at least one accepted row.
UPDATE public.network_flow_tables t
   SET unmapped_source_columns = first_row.columns,
       direction_evidence_inputs = first_row.inputs
  FROM (SELECT DISTINCT ON (r.network_flow_table_id) r.network_flow_table_id,
               (SELECT COALESCE(jsonb_object_agg(e.key, e.value -> 'raw_header_text'), '{}'::jsonb)
                  FROM jsonb_each(r.unmapped_raw) e) AS columns,
               (SELECT jsonb_agg(i.item - 'raw_value_sha256' ORDER BY i.position)
                  FROM jsonb_array_elements(r.direction_evidence -> 'inputs') WITH ORDINALITY i(item, position)) AS inputs
          FROM public.network_flow_rows r
         ORDER BY r.network_flow_table_id, r.source_row_number) first_row
 WHERE first_row.network_flow_table_id = t.network_flow_table_id;

-- The compact form is lossless only when every row's evidence and source
-- reference are exactly what its table rebuilds.
-- +goose StatementBegin
DO $guard$
BEGIN
    IF EXISTS (
        SELECT 1
          FROM public.network_flow_rows r
          JOIN public.network_flow_tables t USING (network_flow_table_id)
         WHERE r.direction_evidence ->> 'derivation_id' IS DISTINCT FROM
                   CASE t.source_profile_id WHEN 'cisco_sna_flow_search_csv_v2' THEN 'cisco_flow_search_orientation_v1' ELSE 'declared_source_destination_v1' END
            OR (SELECT jsonb_agg(i.item - 'raw_value_sha256' ORDER BY i.position)
                  FROM jsonb_array_elements(r.direction_evidence -> 'inputs') WITH ORDINALITY i(item, position)) IS DISTINCT FROM t.direction_evidence_inputs
            OR r.observation_source_ref IS DISTINCT FROM jsonb_build_object(
                   'committed_source_id', t.committed_source_id,
                   'source_content_sha256', t.source_content_sha256,
                   'source_profile_id', t.source_profile_id,
                   'parser_profile_id', t.parser_profile_id,
                   'mapping_fingerprint', t.mapping_fingerprint,
                   'source_row_number', r.source_row_number,
                   'source_row_digest_sha256', r.source_row_digest_sha256)) THEN
        RAISE EXCEPTION 'Network Flow rows hold direction evidence or source references their tables do not determine';
    END IF;
END
$guard$;
-- +goose StatementEnd

ALTER TABLE public.network_flow_tables ALTER COLUMN direction_evidence_inputs SET NOT NULL;

ALTER TABLE public.network_flow_tables
    ADD CONSTRAINT network_flow_tables_unmapped_source_columns_object_ck
    CHECK (jsonb_typeof(unmapped_source_columns) = 'object'::text),
    ADD CONSTRAINT network_flow_tables_direction_evidence_inputs_ck
    CHECK (public.network_flow_direction_evidence_inputs_are_valid_v1(direction_evidence_inputs, source_profile_id) IS TRUE);

ALTER TABLE public.network_flow_rows
    DROP CONSTRAINT network_flow_rows_unmapped_raw_object_ck,
    DROP CONSTRAINT network_flow_rows_direction_evidence_ck,
    DROP CONSTRAINT network_flow_rows_observation_source_ref_object_ck;

DROP FUNCTION public.network_flow_direction_evidence_is_valid_v2(jsonb,text,text,text,boolean);

ALTER TABLE public.network_flow_rows RENAME COLUMN unmapped_raw TO unmapped_values;

ALTER TABLE public.network_flow_rows
    ADD COLUMN direction_first_endpoint text,
    ADD COLUMN direction_first_role text,
    ADD COLUMN direction_second_role text,
    ADD COLUMN direction_input_value_digests text;

-- Rows are immutable to the runtime; this one rewrite changes only their
-- stored form.
ALTER TABLE public.network_flow_rows DISABLE TRIGGER network_flow_rows_immutable_update;

UPDATE public.network_flow_rows
   SET unmapped_values = CASE WHEN unmapped_values = '{}'::jsonb THEN unmapped_values ELSE
           (SELECT COALESCE(jsonb_object_agg(e.key, e.value -> 'decoded_value'), '{}'::jsonb)
              FROM jsonb_each(unmapped_values) e
             WHERE e.value ->> 'decoded_value' <> '') END,
       direction_first_endpoint = direction_evidence ->> 'first_endpoint',
       direction_first_role = direction_evidence ->> 'first_role',
       direction_second_role = direction_evidence ->> 'second_role',
       direction_input_value_digests =
           (SELECT string_agg(i.item ->> 'raw_value_sha256', '' ORDER BY i.position)
              FROM jsonb_array_elements(direction_evidence -> 'inputs') WITH ORDINALITY i(item, position));

ALTER TABLE public.network_flow_rows ENABLE TRIGGER network_flow_rows_immutable_update;

ALTER TABLE public.network_flow_rows
    DROP COLUMN direction_evidence,
    DROP COLUMN observation_source_ref,
    ALTER COLUMN direction_first_endpoint SET NOT NULL,
    ALTER COLUMN direction_first_role SET NOT NULL,
    ALTER COLUMN direction_second_role SET NOT NULL,
    ALTER COLUMN direction_input_value_digests SET NOT NULL;

-- The slot, roles and digest count agree with the row's direction exactly as
-- the evidence object did; each digest is 64 lowercase hexadecimal digits.
ALTER TABLE public.network_flow_rows
    ADD CONSTRAINT network_flow_rows_unmapped_values_object_ck
    CHECK (jsonb_typeof(unmapped_values) = 'object'::text),
    ADD CONSTRAINT network_flow_rows_direction_evidence_ck CHECK (
        direction_first_endpoint IN ('a','b')
        AND direction_first_role IN ('','client','server')
        AND direction_second_role IN ('','client','server')
        AND (endpoint_a_ip <> endpoint_b_ip OR endpoint_a_port IS DISTINCT FROM endpoint_b_port OR direction_first_endpoint = 'a')
        AND direction_input_value_digests ~ '^[0-9a-f]+$'
        AND CASE direction_kind
            WHEN 'source_to_destination' THEN
                direction_first_role = '' AND direction_second_role = ''
                AND from_endpoint = direction_first_endpoint
                AND char_length(direction_input_value_digests) = 256
            WHEN 'client_to_server' THEN
                direction_first_role <> '' AND direction_second_role <> '' AND direction_first_role <> direction_second_role
                AND from_endpoint = CASE
                    WHEN endpoint_a_ip = endpoint_b_ip AND endpoint_a_port IS NOT DISTINCT FROM endpoint_b_port THEN 'a'
                    WHEN direction_first_role = 'client' THEN direction_first_endpoint
                    WHEN direction_first_endpoint = 'a' THEN 'b'
                    ELSE 'a' END
                AND char_length(direction_input_value_digests) = 384
            WHEN 'unknown' THEN
                (direction_first_role = '' OR direction_second_role = '')
                AND direction_reason = CASE WHEN direction_first_role = '' AND direction_second_role = '' THEN 'missing_orientation' ELSE 'incomplete_orientation' END
                AND char_length(direction_input_value_digests) = 384
            ELSE false END);

-- Claim and restore check each row against its table's evidence inputs.
DROP FUNCTION public.network_flow_orientation_state_is_valid_v2();

-- +goose StatementBegin
CREATE FUNCTION public.network_flow_orientation_state_is_valid_v2()
RETURNS boolean LANGUAGE sql STABLE SET search_path = pg_catalog, public AS $$
 SELECT NOT EXISTS (
   SELECT 1 FROM public.network_flow_tables
    WHERE source_profile_id NOT IN ('cisco_sna_netflow_csv_v2','cisco_sna_flow_search_csv_v2')
       OR public.network_flow_direction_evidence_inputs_are_valid_v1(direction_evidence_inputs, source_profile_id) IS NOT TRUE)
 AND NOT EXISTS (
   SELECT 1 FROM public.network_flow_rows r JOIN public.network_flow_tables t USING (network_flow_table_id)
   WHERE r.incident_id <> t.incident_id
      OR public.network_flow_endpoints_are_valid_v1(r.endpoint_a_ip,r.endpoint_a_port,r.endpoint_b_ip,r.endpoint_b_port) IS NOT TRUE
      OR (r.direction_kind = 'source_to_destination') <> (t.source_profile_id = 'cisco_sna_netflow_csv_v2')
      OR char_length(r.direction_input_value_digests) <> 64 * jsonb_array_length(t.direction_evidence_inputs)
 );
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.network_flow_orientation_state_is_valid_v2() FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.network_flow_orientation_state_is_valid_v2() TO cartulary_runtime, cartulary_recovery;

-- +goose Down
ALTER TABLE public.network_flow_rows
    DROP CONSTRAINT network_flow_rows_unmapped_values_object_ck,
    DROP CONSTRAINT network_flow_rows_direction_evidence_ck;

ALTER TABLE public.network_flow_rows
    ADD COLUMN direction_evidence jsonb,
    ADD COLUMN observation_source_ref jsonb;

ALTER TABLE public.network_flow_rows ALTER COLUMN direction_evidence SET COMPRESSION lz4;

ALTER TABLE public.network_flow_rows ALTER COLUMN observation_source_ref SET COMPRESSION lz4;

ALTER TABLE public.network_flow_rows DISABLE TRIGGER network_flow_rows_immutable_update;

-- Each table header gets its row's value, or the empty string it stood for;
-- each table evidence input gets its row's value digest.
UPDATE public.network_flow_rows r
   SET unmapped_values = (
       SELECT COALESCE(jsonb_object_agg(c.key, jsonb_build_object(
                  'source_column_ordinal', c.key::bigint,
                  'raw_header_text', c.value,
                  'raw_header_sha256', encode(sha256(convert_to(c.value #>> '{}', 'UTF8')), 'hex'),
                  'decoded_value', COALESCE(r.unmapped_values -> c.key, '""'::jsonb),
                  'decoded_value_sha256', encode(sha256(convert_to(COALESCE(r.unmapped_values ->> c.key, ''), 'UTF8')), 'hex'))),
              '{}'::jsonb)
         FROM jsonb_each(t.unmapped_source_columns) c),
       direction_evidence = jsonb_build_object(
           'derivation_id', CASE t.source_profile_id WHEN 'cisco_sna_flow_search_csv_v2' THEN 'cisco_flow_search_orientation_v1' ELSE 'declared_source_destination_v1' END,
           'first_endpoint', r.direction_first_endpoint,
           'first_role', r.direction_first_role,
           'second_role', r.direction_second_role,
           'inputs', (SELECT jsonb_agg(i.item || jsonb_build_object('raw_value_sha256', substr(r.direction_input_value_digests, 64 * (i.position::integer - 1) + 1, 64)) ORDER BY i.position)
                        FROM jsonb_array_elements(t.direction_evidence_inputs) WITH ORDINALITY i(item, position))),
       observation_source_ref = jsonb_build_object(
           'committed_source_id', t.committed_source_id,
           'source_content_sha256', t.source_content_sha256,
           'source_profile_id', t.source_profile_id,
           'parser_profile_id', t.parser_profile_id,
           'mapping_fingerprint', t.mapping_fingerprint,
           'source_row_number', r.source_row_number,
           'source_row_digest_sha256', r.source_row_digest_sha256)
  FROM public.network_flow_tables t
 WHERE t.network_flow_table_id = r.network_flow_table_id;

ALTER TABLE public.network_flow_rows ENABLE TRIGGER network_flow_rows_immutable_update;

ALTER TABLE public.network_flow_rows
    DROP COLUMN direction_first_endpoint,
    DROP COLUMN direction_first_role,
    DROP COLUMN direction_second_role,
    DROP COLUMN direction_input_value_digests,
    ALTER COLUMN direction_evidence SET NOT NULL,
    ALTER COLUMN observation_source_ref SET NOT NULL;

ALTER TABLE public.network_flow_rows RENAME COLUMN unmapped_values TO unmapped_raw;

-- +goose StatementBegin
CREATE FUNCTION public.network_flow_direction_evidence_is_valid_v2(e jsonb, kind text, origin text, reason text, identical boolean)
RETURNS boolean LANGUAGE plpgsql IMMUTABLE PARALLEL SAFE SET search_path = pg_catalog, public AS $$
DECLARE
    role_a text; role_b text; first_slot text; algorithm text;
    item jsonb; input_key text; expected text[]; ordinals text[] := '{}'; expected_origin text;
BEGIN
    IF jsonb_typeof(e) IS DISTINCT FROM 'object' OR kind IS NULL OR origin IS NULL
       OR reason IS NULL OR identical IS NULL THEN RETURN false; END IF;
    -- e is a non-null object here, and #> '{}' returns it unchanged. Binding the
    -- result reads a stored, compressed argument once instead of once per operator.
    e := e #> '{}';
    IF e - ARRAY['derivation_id','first_endpoint','first_role','second_role','inputs'] <> '{}'::jsonb
       OR NOT (e ?& ARRAY['derivation_id','first_endpoint','first_role','second_role','inputs']) THEN RETURN false; END IF;
    algorithm := e->>'derivation_id'; first_slot := e->>'first_endpoint'; role_a := e->>'first_role'; role_b := e->>'second_role';
    IF jsonb_typeof(e->'derivation_id') <> 'string' OR jsonb_typeof(e->'first_endpoint') <> 'string'
       OR jsonb_typeof(e->'first_role') <> 'string' OR jsonb_typeof(e->'second_role') <> 'string'
       OR first_slot NOT IN ('a','b') OR role_a NOT IN ('','client','server') OR role_b NOT IN ('','client','server')
       OR jsonb_typeof(e->'inputs') <> 'array' THEN RETURN false; END IF;
    IF identical AND first_slot <> 'a' THEN RETURN false; END IF;
    expected := ARRAY['network_flow.input_first_ip','network_flow.input_first_port','network_flow.input_second_ip','network_flow.input_second_port'];
    IF algorithm = 'cisco_flow_search_orientation_v1' THEN
        expected := ARRAY['network_flow.input_first_ip','network_flow.input_first_port','network_flow.input_first_orientation','network_flow.input_second_ip','network_flow.input_second_port','network_flow.input_second_orientation'];
        IF role_a = '' OR role_b = '' THEN
            IF kind <> 'unknown' OR origin <> '' OR reason <> (CASE WHEN role_a = '' AND role_b = '' THEN 'missing_orientation' ELSE 'incomplete_orientation' END) THEN RETURN false; END IF;
        ELSE
            IF role_a = role_b OR kind <> 'client_to_server' OR reason <> '' THEN RETURN false; END IF;
            expected_origin := CASE WHEN identical THEN 'a' WHEN role_a = 'client' THEN first_slot WHEN first_slot = 'a' THEN 'b' ELSE 'a' END;
            IF origin <> expected_origin THEN RETURN false; END IF;
        END IF;
    ELSIF algorithm = 'declared_source_destination_v1' THEN
        IF role_a <> '' OR role_b <> '' OR kind <> 'source_to_destination' OR reason <> '' OR origin <> first_slot THEN RETURN false; END IF;
    ELSE RETURN false;
    END IF;
    IF jsonb_array_length(e->'inputs') <> cardinality(expected) THEN RETURN false; END IF;
    -- The derivation fixes this array at four or six inputs. Avoid per-row
    -- aggregate/iterator queries in the bulk import constraint path.
    FOR input_index IN 1..cardinality(expected) LOOP
        item := e->'inputs'->(input_index-1);
        IF jsonb_typeof(item) IS DISTINCT FROM 'object' THEN RETURN false; END IF;
        IF item - ARRAY['input_key','source_column_ordinal','raw_header_sha256','raw_value_sha256'] <> '{}'::jsonb
           OR NOT (item ?& ARRAY['input_key','source_column_ordinal','raw_header_sha256','raw_value_sha256']) THEN RETURN false; END IF;
        input_key := item->>'input_key';
        IF jsonb_typeof(item->'input_key') <> 'string' OR input_key <> expected[input_index]
           OR jsonb_typeof(item->'source_column_ordinal') <> 'number' OR (item->>'source_column_ordinal') !~ '^[1-9][0-9]*$'
           OR NOT pg_input_is_valid(item->>'source_column_ordinal', 'bigint')
           OR (item->>'source_column_ordinal') = ANY(ordinals)
           OR jsonb_typeof(item->'raw_header_sha256') <> 'string' OR NOT (char_length(item->>'raw_header_sha256') = 64 AND (item->>'raw_header_sha256') ~ '^[0-9a-f]+$')
           OR jsonb_typeof(item->'raw_value_sha256') <> 'string' OR NOT (char_length(item->>'raw_value_sha256') = 64 AND (item->>'raw_value_sha256') ~ '^[0-9a-f]+$') THEN RETURN false; END IF;
        ordinals := array_append(ordinals,item->>'source_column_ordinal');
    END LOOP;
    RETURN true;
END
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.network_flow_direction_evidence_is_valid_v2(jsonb,text,text,text,boolean) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.network_flow_direction_evidence_is_valid_v2(jsonb,text,text,text,boolean) TO cartulary_runtime, cartulary_recovery;

ALTER TABLE public.network_flow_rows
    ADD CONSTRAINT network_flow_rows_unmapped_raw_object_ck
    CHECK (jsonb_typeof(unmapped_raw) = 'object'::text),
    ADD CONSTRAINT network_flow_rows_direction_evidence_ck
    CHECK (public.network_flow_direction_evidence_is_valid_v2(direction_evidence,direction_kind,from_endpoint,direction_reason,endpoint_a_ip = endpoint_b_ip AND endpoint_a_port IS NOT DISTINCT FROM endpoint_b_port) IS TRUE),
    ADD CONSTRAINT network_flow_rows_observation_source_ref_object_ck
    CHECK (jsonb_typeof(observation_source_ref) = 'object'::text);

DROP FUNCTION public.network_flow_orientation_state_is_valid_v2();

-- +goose StatementBegin
CREATE FUNCTION public.network_flow_orientation_state_is_valid_v2()
RETURNS boolean LANGUAGE sql STABLE SET search_path = pg_catalog, public AS $$
 SELECT NOT EXISTS (SELECT 1 FROM public.network_flow_tables WHERE source_profile_id NOT IN ('cisco_sna_netflow_csv_v2','cisco_sna_flow_search_csv_v2'))
 AND NOT EXISTS (
   SELECT 1 FROM public.network_flow_rows r JOIN public.network_flow_tables t USING (network_flow_table_id)
   WHERE r.incident_id <> t.incident_id
      OR public.network_flow_endpoints_are_valid_v1(r.endpoint_a_ip,r.endpoint_a_port,r.endpoint_b_ip,r.endpoint_b_port) IS NOT TRUE
      OR public.network_flow_direction_evidence_is_valid_v2(r.direction_evidence,r.direction_kind,r.from_endpoint,r.direction_reason,r.endpoint_a_ip=r.endpoint_b_ip AND r.endpoint_a_port IS NOT DISTINCT FROM r.endpoint_b_port) IS NOT TRUE
      OR r.direction_evidence->>'derivation_id' <> CASE t.source_profile_id WHEN 'cisco_sna_flow_search_csv_v2' THEN 'cisco_flow_search_orientation_v1' ELSE 'declared_source_destination_v1' END
 );
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.network_flow_orientation_state_is_valid_v2() FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.network_flow_orientation_state_is_valid_v2() TO cartulary_runtime, cartulary_recovery;

ALTER TABLE public.network_flow_tables
    DROP CONSTRAINT network_flow_tables_unmapped_source_columns_object_ck,
    DROP CONSTRAINT network_flow_tables_direction_evidence_inputs_ck;

ALTER TABLE public.network_flow_tables
    DROP COLUMN unmapped_source_columns,
    DROP COLUMN direction_evidence_inputs;

DROP FUNCTION public.network_flow_direction_evidence_inputs_are_valid_v1(jsonb,text);
