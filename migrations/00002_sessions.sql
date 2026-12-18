-- +goose Up
CREATE SCHEMA access;
REVOKE ALL ON SCHEMA access FROM PUBLIC;
CREATE TABLE access.sessions (
 id_hash bytea PRIMARY KEY CHECK(octet_length(id_hash)=32),
 actor_id uuid NOT NULL CHECK(actor_id<>'00000000-0000-0000-0000-000000000000'::uuid),
 facility_id uuid NOT NULL CHECK(facility_id<>'00000000-0000-0000-0000-000000000000'::uuid),
 issuer text NOT NULL CHECK(length(issuer) BETWEEN 1 AND 2048),
 subject text NOT NULL CHECK(length(subject) BETWEEN 1 AND 255),
 key_id text NOT NULL CHECK(key_id ~ '^[a-zA-Z0-9_-]{1,64}$'),
 payload bytea NOT NULL CHECK(octet_length(payload) BETWEEN 28 AND 65536),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 expires_at timestamptz NOT NULL,
 revoked_at timestamptz,
 CHECK(expires_at>created_at)
);
CREATE INDEX sessions_expiry ON access.sessions(expires_at);
-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'session rollback requires separately approved invalidation procedure'; END $$;
-- +goose StatementEnd
