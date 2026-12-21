-- +goose Up
CREATE SCHEMA commands;
REVOKE ALL ON SCHEMA commands FROM PUBLIC;
CREATE TABLE commands.receipts (
 facility_id uuid NOT NULL CHECK(facility_id<>'00000000-0000-0000-0000-000000000000'::uuid),
 actor_id uuid NOT NULL CHECK(actor_id<>'00000000-0000-0000-0000-000000000000'::uuid),
 command text NOT NULL CHECK(command ~ '^[a-z][a-z0-9_.-]{0,127}$'),
 request_key text NOT NULL CHECK(request_key ~ '^[A-Za-z0-9_-]{1,128}$'),
 fingerprint text NOT NULL CHECK(fingerprint ~ '^[0-9a-f]{64}$'),
 key_id text CHECK(key_id ~ '^[A-Za-z0-9_-]{1,64}$'),
 result bytea CHECK(octet_length(result) BETWEEN 28 AND 100000),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(facility_id,actor_id,command,request_key),
 CHECK((key_id IS NULL)=(result IS NULL))
);
-- +goose StatementBegin
CREATE FUNCTION commands.protect_receipt() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='DELETE' OR OLD.result IS NOT NULL THEN
  RAISE EXCEPTION 'completed receipt is immutable' USING ERRCODE='42501';
 END IF;
 IF (NEW.facility_id,NEW.actor_id,NEW.command,NEW.request_key,NEW.fingerprint,NEW.created_at)
    IS DISTINCT FROM (OLD.facility_id,OLD.actor_id,OLD.command,OLD.request_key,OLD.fingerprint,OLD.created_at) THEN
  RAISE EXCEPTION 'receipt identity is immutable' USING ERRCODE='42501';
 END IF;
 RETURN NEW;
END; $$;
CREATE FUNCTION commands.require_completed_receipt() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF NOT EXISTS(SELECT 1 FROM commands.receipts WHERE facility_id=NEW.facility_id AND actor_id=NEW.actor_id
   AND command=NEW.command AND request_key=NEW.request_key AND result IS NOT NULL) THEN
  RAISE EXCEPTION 'receipt must complete in transaction' USING ERRCODE='23514';
 END IF;
 RETURN NULL;
END; $$;
CREATE FUNCTION commands.reject_truncate() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'receipt retention approval required' USING ERRCODE='42501'; END; $$;
-- +goose StatementEnd
CREATE TRIGGER receipts_protected BEFORE UPDATE OR DELETE ON commands.receipts FOR EACH ROW EXECUTE FUNCTION commands.protect_receipt();
CREATE TRIGGER receipts_no_truncate BEFORE TRUNCATE ON commands.receipts FOR EACH STATEMENT EXECUTE FUNCTION commands.reject_truncate();
CREATE CONSTRAINT TRIGGER receipts_complete AFTER INSERT OR UPDATE ON commands.receipts DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION commands.require_completed_receipt();
CREATE TABLE commands.outbox (
 id uuid PRIMARY KEY CHECK(id<>'00000000-0000-0000-0000-000000000000'::uuid),
 facility_id uuid NOT NULL,
 actor_id uuid NOT NULL,
 command text NOT NULL,
 request_key text NOT NULL,
 kind text NOT NULL CHECK(kind ~ '^[a-z][a-z0-9_.-]{0,127}$'),
 resource_id uuid NOT NULL CHECK(resource_id<>'00000000-0000-0000-0000-000000000000'::uuid),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 FOREIGN KEY(facility_id,actor_id,command,request_key) REFERENCES commands.receipts(facility_id,actor_id,command,request_key),
 UNIQUE(facility_id,actor_id,command,request_key,kind,resource_id)
);
REVOKE ALL ON commands.receipts,commands.outbox FROM PUBLIC;
-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'command rollback requires separately approved retention procedure'; END $$;
-- +goose StatementEnd
