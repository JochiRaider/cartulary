-- +goose Up
-- A Host or Identity row refreshes its active identifier claims only when a
-- claim input changes: the inputs the expected-claims function reads from
-- that row. An update of any other column, such as the envelope mirror's
-- row_version, updated_at and updated_by_user_id, leaves the expected claims
-- unchanged and no longer refreshes them. The records trigger already names
-- its inputs. email is citext and is compared as text, so a change of case
-- alone still refreshes, as before.
DROP TRIGGER hosts_sync_active_identifier_claims ON public.hosts;

CREATE TRIGGER hosts_sync_active_identifier_claims_insert_delete AFTER INSERT OR DELETE ON public.hosts FOR EACH ROW EXECUTE FUNCTION public.entities_sync_active_identifier_claims_v1();

ALTER TABLE public.hosts ENABLE ALWAYS TRIGGER hosts_sync_active_identifier_claims_insert_delete;

CREATE TRIGGER hosts_sync_active_identifier_claims_update AFTER UPDATE ON public.hosts FOR EACH ROW
    WHEN ((OLD.record_id, OLD.incident_id, OLD.host_state, OLD.aad_device_id, OLD.fqdn, OLD.hostname)
        IS DISTINCT FROM (NEW.record_id, NEW.incident_id, NEW.host_state, NEW.aad_device_id, NEW.fqdn, NEW.hostname))
    EXECUTE FUNCTION public.entities_sync_active_identifier_claims_v1();

ALTER TABLE public.hosts ENABLE ALWAYS TRIGGER hosts_sync_active_identifier_claims_update;

DROP TRIGGER identities_sync_active_identifier_claims ON public.identities;

CREATE TRIGGER identities_sync_active_identifier_claims_insert_delete AFTER INSERT OR DELETE ON public.identities FOR EACH ROW EXECUTE FUNCTION public.entities_sync_active_identifier_claims_v1();

ALTER TABLE public.identities ENABLE ALWAYS TRIGGER identities_sync_active_identifier_claims_insert_delete;

CREATE TRIGGER identities_sync_active_identifier_claims_update AFTER UPDATE ON public.identities FOR EACH ROW
    WHEN ((OLD.record_id, OLD.incident_id, OLD.identity_state, OLD.aad_object_id, OLD.sid, OLD.upn, OLD.email::text, OLD.sam_account_name)
        IS DISTINCT FROM (NEW.record_id, NEW.incident_id, NEW.identity_state, NEW.aad_object_id, NEW.sid, NEW.upn, NEW.email::text, NEW.sam_account_name))
    EXECUTE FUNCTION public.entities_sync_active_identifier_claims_v1();

ALTER TABLE public.identities ENABLE ALWAYS TRIGGER identities_sync_active_identifier_claims_update;

-- +goose Down
DROP TRIGGER identities_sync_active_identifier_claims_update ON public.identities;

DROP TRIGGER identities_sync_active_identifier_claims_insert_delete ON public.identities;

CREATE TRIGGER identities_sync_active_identifier_claims AFTER INSERT OR DELETE OR UPDATE ON public.identities FOR EACH ROW EXECUTE FUNCTION public.entities_sync_active_identifier_claims_v1();

ALTER TABLE public.identities ENABLE ALWAYS TRIGGER identities_sync_active_identifier_claims;

DROP TRIGGER hosts_sync_active_identifier_claims_update ON public.hosts;

DROP TRIGGER hosts_sync_active_identifier_claims_insert_delete ON public.hosts;

CREATE TRIGGER hosts_sync_active_identifier_claims AFTER INSERT OR DELETE OR UPDATE ON public.hosts FOR EACH ROW EXECUTE FUNCTION public.entities_sync_active_identifier_claims_v1();

ALTER TABLE public.hosts ENABLE ALWAYS TRIGGER hosts_sync_active_identifier_claims;
