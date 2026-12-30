-- +goose Up
-- On each of these tables another index begins with the same keys in the same
-- order. That index finds and orders rows by those keys as well, and it covers
-- the foreign key, so the shorter index only adds write work.
DROP INDEX public.jobs_incident_id_fk_idx;
DROP INDEX public.record_history_entry_refs_change_set_id_fk_idx;
DROP INDEX public.entity_active_identifier_claims_record_envelope_idx;
DROP INDEX public.entity_aliases_incident_id_fk_idx;
DROP INDEX public.entity_preserved_identifiers_incident_id_fk_idx;
DROP INDEX public.indicator_state_intervals_incident_id_fk_idx;
DROP INDEX public.handoff_risk_refs_incident_id_fk_idx;
DROP INDEX public.evidence_custody_events_incident_id_fk_idx;
DROP INDEX public.evidence_object_upload_leases_incident_id_fk_idx;
DROP INDEX public.network_flow_rejected_row_diagnostics_incident_id_fk_idx;

-- +goose Down
CREATE INDEX network_flow_rejected_row_diagnostics_incident_id_fk_idx ON public.network_flow_rejected_row_diagnostics USING btree (incident_id);
CREATE INDEX evidence_object_upload_leases_incident_id_fk_idx ON public.evidence_object_upload_leases USING btree (incident_id);
CREATE INDEX evidence_custody_events_incident_id_fk_idx ON public.evidence_custody_events USING btree (incident_id);
CREATE INDEX handoff_risk_refs_incident_id_fk_idx ON public.handoff_risk_refs USING btree (incident_id);
CREATE INDEX indicator_state_intervals_incident_id_fk_idx ON public.indicator_state_intervals USING btree (incident_id);
CREATE INDEX entity_preserved_identifiers_incident_id_fk_idx ON public.entity_preserved_identifiers USING btree (incident_id);
CREATE INDEX entity_aliases_incident_id_fk_idx ON public.entity_aliases USING btree (incident_id);
CREATE INDEX entity_active_identifier_claims_record_envelope_idx ON public.entity_active_identifier_claims USING btree (incident_id, record_id);
CREATE INDEX record_history_entry_refs_change_set_id_fk_idx ON public.record_history_entry_refs USING btree (change_set_id);
CREATE INDEX jobs_incident_id_fk_idx ON public.jobs USING btree (incident_id);
