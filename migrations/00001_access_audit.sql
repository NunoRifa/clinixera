-- +goose Up
CREATE SCHEMA audit;
CREATE TABLE audit.events (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 occurred_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 actor_id uuid NOT NULL CHECK(actor_id <> '00000000-0000-0000-0000-000000000000'::uuid),
 facility_id uuid NOT NULL CHECK(facility_id <> '00000000-0000-0000-0000-000000000000'::uuid),
 unit_id uuid CHECK(unit_id <> '00000000-0000-0000-0000-000000000000'::uuid),
 resource_id uuid NOT NULL CHECK(resource_id <> '00000000-0000-0000-0000-000000000000'::uuid),
 correlation_id uuid NOT NULL CHECK(correlation_id <> '00000000-0000-0000-0000-000000000000'::uuid),
 action text NOT NULL CHECK(action IN ('patients.read','patients.search','clinical.notes.read','medication.dispense.approve','reports.export'))
);
REVOKE ALL ON SCHEMA audit FROM PUBLIC;
REVOKE ALL ON audit.events FROM PUBLIC;
-- +goose StatementBegin
CREATE FUNCTION audit.reject_event_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 RAISE EXCEPTION 'audit events are append-only' USING ERRCODE = '42501';
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER events_immutable BEFORE UPDATE OR DELETE ON audit.events
 FOR EACH ROW EXECUTE FUNCTION audit.reject_event_change();
CREATE TRIGGER events_no_truncate BEFORE TRUNCATE ON audit.events
 FOR EACH STATEMENT EXECUTE FUNCTION audit.reject_event_change();

-- +goose Down
-- Retention/deletion policy is not approved. Down intentionally cannot delete evidence.
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'audit rollback requires separately approved retention procedure'; END $$;
-- +goose StatementEnd
