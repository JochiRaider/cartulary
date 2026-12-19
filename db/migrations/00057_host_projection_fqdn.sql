-- +goose Up
-- Keep the backfill and subsequent refreshes on the same side of the cutover.
LOCK TABLE public.hosts IN SHARE MODE;
ALTER TABLE public.host_grid_projection ADD COLUMN fqdn text;
UPDATE public.host_grid_projection AS p
   SET fqdn = h.fqdn
  FROM public.hosts AS h
 WHERE h.incident_id = p.incident_id AND h.record_id = p.record_id
   AND h.fqdn IS NOT NULL;

-- +goose Down
ALTER TABLE public.host_grid_projection DROP COLUMN fqdn;
