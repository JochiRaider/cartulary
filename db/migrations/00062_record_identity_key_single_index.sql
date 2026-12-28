-- +goose Up
-- Each of these tables has a unique constraint on (incident_id, record_id), the
-- record identity key. The index of that constraint serves every lookup on the
-- key and covers both foreign keys on those columns, to the incident and to the
-- record envelope. A second index on the same columns in the same order only
-- adds write work, so each table keeps the index of its constraint alone.
DROP INDEX public.parties_incident_id_record_id_fk_idx;
DROP INDEX public.timeline_events_incident_id_record_id_fk_idx;
DROP INDEX public.hosts_incident_id_record_id_fk_idx;
DROP INDEX public.identities_incident_id_record_id_fk_idx;
DROP INDEX public.assessments_incident_id_record_id_fk_idx;
DROP INDEX public.decisions_incident_id_record_id_fk_idx;
DROP INDEX public.task_requests_incident_id_record_id_fk_idx;
DROP INDEX public.artifacts_incident_id_record_id_fk_idx;
-- Evidence held a second unique index on the key. The constraint enforces the
-- same uniqueness, and the foreign keys that reference the key use its index.
DROP INDEX public.evidence_incident_record_unique_idx;

-- +goose Down
CREATE UNIQUE INDEX evidence_incident_record_unique_idx ON public.evidence USING btree (incident_id, record_id);
CREATE INDEX artifacts_incident_id_record_id_fk_idx ON public.artifacts USING btree (incident_id, record_id);
CREATE INDEX task_requests_incident_id_record_id_fk_idx ON public.task_requests USING btree (incident_id, record_id);
CREATE INDEX decisions_incident_id_record_id_fk_idx ON public.decisions USING btree (incident_id, record_id);
CREATE INDEX assessments_incident_id_record_id_fk_idx ON public.assessments USING btree (incident_id, record_id);
CREATE INDEX identities_incident_id_record_id_fk_idx ON public.identities USING btree (incident_id, record_id);
CREATE INDEX hosts_incident_id_record_id_fk_idx ON public.hosts USING btree (incident_id, record_id);
CREATE INDEX timeline_events_incident_id_record_id_fk_idx ON public.timeline_events USING btree (incident_id, record_id);
CREATE INDEX parties_incident_id_record_id_fk_idx ON public.parties USING btree (incident_id, record_id);
