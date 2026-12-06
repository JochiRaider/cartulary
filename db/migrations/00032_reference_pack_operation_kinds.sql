-- +goose Up
-- An operation's kind is one of the nine kinds the owner writes. The earlier
-- constraint also admitted 'renewal', which no input contract defines and no
-- writer stores: a renewed release is recorded as an import. Adding the
-- narrower constraint validates every stored row, so a row holding the dropped
-- kind stops the upgrade instead of surviving it.
ALTER TABLE public.reference_pack_operations DROP CONSTRAINT rp_operations_ck1;
ALTER TABLE public.reference_pack_operations ADD CONSTRAINT rp_operations_ck1 CHECK (kind = ANY (ARRAY['import'::text, 'reverify'::text, 'refresh'::text, 'activate'::text, 'disable'::text, 'remove'::text, 'integrity'::text, 'reconcile'::text, 'portable_retention'::text]));

-- +goose Down
ALTER TABLE public.reference_pack_operations DROP CONSTRAINT rp_operations_ck1;
ALTER TABLE public.reference_pack_operations ADD CONSTRAINT rp_operations_ck1 CHECK (kind = ANY (ARRAY['import'::text, 'renewal'::text, 'reverify'::text, 'refresh'::text, 'activate'::text, 'disable'::text, 'remove'::text, 'integrity'::text, 'reconcile'::text, 'portable_retention'::text]));
