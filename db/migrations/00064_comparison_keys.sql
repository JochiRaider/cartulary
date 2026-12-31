-- +goose Up
-- Three text contracts decide by a comparison key whether two values are one:
-- an email address folds the letters A to Z and compares every other character
-- exactly, and a tag label and an alias fold under full case folding. The
-- server derives the same keys. A stored value keeps its own letter case.
LOCK TABLE public.users, public.entity_aliases, public.record_tags IN ACCESS EXCLUSIVE MODE;

-- Text arrives in NFC. The two alphabets bridge PostgreSQL 18's Unicode 16
-- fold to Unicode 17.
-- +goose StatementBegin
CREATE FUNCTION public.cartulary_text_fold_key_v1(value text) RETURNS text
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
    SET search_path = pg_catalog, public
AS $key$
    SELECT casefold(translate(normalize(value, NFC),
        U&'\A7CE\A7D2\A7D4\+016EA0\+016EA1\+016EA2\+016EA3\+016EA4\+016EA5\+016EA6\+016EA7\+016EA8\+016EA9\+016EAA\+016EAB\+016EAC\+016EAD\+016EAE\+016EAF\+016EB0\+016EB1\+016EB2\+016EB3\+016EB4\+016EB5\+016EB6\+016EB7\+016EB8',
        U&'\A7CF\A7D3\A7D5\+016EBB\+016EBC\+016EBD\+016EBE\+016EBF\+016EC0\+016EC1\+016EC2\+016EC3\+016EC4\+016EC5\+016EC6\+016EC7\+016EC8\+016EC9\+016ECA\+016ECB\+016ECC\+016ECD\+016ECE\+016ECF\+016ED0\+016ED1\+016ED2\+016ED3')
        COLLATE pg_catalog.pg_unicode_fast) COLLATE "C"
$key$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.cartulary_text_fold_key_v1(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.cartulary_text_fold_key_v1(text) TO cartulary_runtime;
GRANT EXECUTE ON FUNCTION public.cartulary_text_fold_key_v1(text) TO cartulary_recovery;

-- Read every stored value under its new rule before a key, a column or an
-- index changes. A collision ends the migration: which of two accounts or
-- aliases is right is not decided here, and no value enters the message.
-- +goose StatementBegin
DO $audit$
DECLARE
    email_collisions bigint;
    alias_collisions bigint;
BEGIN
    SELECT count(*) INTO email_collisions FROM (
        SELECT FROM public.users
        GROUP BY lower(email::text COLLATE "C") HAVING count(*) > 1
    ) collision;
    SELECT count(*) INTO alias_collisions FROM (
        SELECT FROM public.entity_aliases WHERE deleted_at IS NULL
        GROUP BY record_id, entity_type, public.cartulary_text_fold_key_v1(normalized_text::text) COLLATE "C"
        HAVING count(*) > 1
    ) collision;
    IF email_collisions <> 0 OR alias_collisions <> 0 THEN
        RAISE EXCEPTION 'comparison key audit: % collisions of email_address_v1, % collisions of alias_text_v1',
            email_collisions, alias_collisions;
    END IF;
END
$audit$;
-- +goose StatementEnd

-- The rule for tag labels does not change, so their stored keys do not either.
-- The constraint checks each of them again.
ALTER TABLE public.record_tags DROP CONSTRAINT record_tags_label_key_v1_ck;
ALTER TABLE public.record_tags ADD CONSTRAINT record_tags_label_key_v1_ck
    CHECK (normalized_tag_name COLLATE "C" = public.cartulary_text_fold_key_v1(tag_name));
DROP FUNCTION public.links_tag_label_key_v1(text);

ALTER TABLE public.users DROP CONSTRAINT users_email_key;
ALTER TABLE public.users ALTER COLUMN email TYPE text;
CREATE UNIQUE INDEX users_email_unique_idx ON public.users USING btree (lower(email COLLATE "C"));

DROP INDEX public.entity_aliases_lookup_idx;
DROP INDEX public.entity_aliases_record_unique_idx;
ALTER TABLE public.entity_aliases ALTER COLUMN normalized_text TYPE text;
CREATE INDEX entity_aliases_lookup_idx ON public.entity_aliases USING btree
    (incident_id, entity_type, (public.cartulary_text_fold_key_v1(normalized_text) COLLATE "C"), record_id) WHERE (deleted_at IS NULL);
CREATE UNIQUE INDEX entity_aliases_record_unique_idx ON public.entity_aliases USING btree
    (record_id, entity_type, (public.cartulary_text_fold_key_v1(normalized_text) COLLATE "C")) WHERE (deleted_at IS NULL);

-- +goose Down
LOCK TABLE public.users, public.entity_aliases, public.record_tags IN ACCESS EXCLUSIVE MODE;

-- The case-insensitive column type joins values that the keys above keep
-- apart, so the way back is audited as well.
-- +goose StatementBegin
DO $audit$
DECLARE
    email_collisions bigint;
    alias_collisions bigint;
BEGIN
    SELECT count(*) INTO email_collisions FROM (
        SELECT FROM public.users
        GROUP BY email::public.citext HAVING count(*) > 1
    ) collision;
    SELECT count(*) INTO alias_collisions FROM (
        SELECT FROM public.entity_aliases WHERE deleted_at IS NULL
        GROUP BY record_id, entity_type, normalized_text::public.citext
        HAVING count(*) > 1
    ) collision;
    IF email_collisions <> 0 OR alias_collisions <> 0 THEN
        RAISE EXCEPTION 'comparison key audit: % collisions of email_address_v1, % collisions of alias_text_v1',
            email_collisions, alias_collisions;
    END IF;
END
$audit$;
-- +goose StatementEnd

DROP INDEX public.entity_aliases_record_unique_idx;
DROP INDEX public.entity_aliases_lookup_idx;
ALTER TABLE public.entity_aliases ALTER COLUMN normalized_text TYPE public.citext;
-- The type change gives this check the pattern operator of the column type.
ALTER TABLE public.entity_aliases DROP CONSTRAINT entity_aliases_alias_text_controls_ck;
ALTER TABLE public.entity_aliases ADD CONSTRAINT entity_aliases_alias_text_controls_ck
    CHECK (normalized_text::text !~ '[[:cntrl:]]');
CREATE INDEX entity_aliases_lookup_idx ON public.entity_aliases USING btree (incident_id, entity_type, normalized_text, record_id) WHERE (deleted_at IS NULL);
CREATE UNIQUE INDEX entity_aliases_record_unique_idx ON public.entity_aliases USING btree (record_id, entity_type, normalized_text) WHERE (deleted_at IS NULL);

DROP INDEX public.users_email_unique_idx;
ALTER TABLE public.users ALTER COLUMN email TYPE public.citext;
ALTER TABLE public.users ADD CONSTRAINT users_email_key UNIQUE (email);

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
ALTER TABLE public.record_tags DROP CONSTRAINT record_tags_label_key_v1_ck;
ALTER TABLE public.record_tags ADD CONSTRAINT record_tags_label_key_v1_ck
    CHECK (normalized_tag_name COLLATE "C" = public.links_tag_label_key_v1(tag_name));
DROP FUNCTION public.cartulary_text_fold_key_v1(text);
