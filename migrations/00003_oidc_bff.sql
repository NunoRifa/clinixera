-- +goose Up
CREATE TABLE access.principals (
 issuer text NOT NULL,
 subject text NOT NULL,
 actor_id uuid NOT NULL,
 facility_id uuid NOT NULL,
 enabled boolean NOT NULL DEFAULT false,
 PRIMARY KEY(issuer,subject),
 CHECK(actor_id<>'00000000-0000-0000-0000-000000000000'::uuid),
 CHECK(facility_id<>'00000000-0000-0000-0000-000000000000'::uuid)
);
CREATE TABLE access.grants (
 issuer text NOT NULL,
 subject text NOT NULL,
 permission text NOT NULL CHECK(length(permission) BETWEEN 1 AND 128),
 unit_id uuid NOT NULL,
 patient_id uuid NOT NULL,
 PRIMARY KEY(issuer,subject,permission,unit_id,patient_id),
 FOREIGN KEY(issuer,subject) REFERENCES access.principals(issuer,subject),
 CHECK(unit_id<>'00000000-0000-0000-0000-000000000000'::uuid),
 CHECK(patient_id<>'00000000-0000-0000-0000-000000000000'::uuid)
);
CREATE TABLE access.login_flows (
 state_hash bytea PRIMARY KEY CHECK(octet_length(state_hash)=32),
 binding_hash bytea NOT NULL CHECK(octet_length(binding_hash)=32),
 key_id text NOT NULL,
 payload bytea NOT NULL,
 expires_at timestamptz NOT NULL DEFAULT (clock_timestamp()+interval '5 minutes')
);
CREATE INDEX login_flows_expiry ON access.login_flows(expires_at);
ALTER TABLE audit.events DROP CONSTRAINT events_action_check;
ALTER TABLE audit.events ADD CONSTRAINT events_action_check CHECK(action IN ('patients.read','patients.search','clinical.notes.read','medication.dispense.approve','reports.export','auth.login','auth.logout','session.read'));

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'auth rollback requires separately approved invalidation procedure'; END $$;
-- +goose StatementEnd
