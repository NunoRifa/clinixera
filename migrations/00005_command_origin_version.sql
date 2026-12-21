-- +goose Up
ALTER TABLE commands.receipts ADD COLUMN origin_if_match text NOT NULL DEFAULT '' CHECK(octet_length(origin_if_match)<=256);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION commands.protect_receipt() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='DELETE' OR OLD.result IS NOT NULL THEN
  RAISE EXCEPTION 'completed receipt is immutable' USING ERRCODE='42501';
 END IF;
 IF (NEW.facility_id,NEW.actor_id,NEW.command,NEW.request_key,NEW.fingerprint,NEW.created_at,NEW.origin_if_match)
    IS DISTINCT FROM (OLD.facility_id,OLD.actor_id,OLD.command,OLD.request_key,OLD.fingerprint,OLD.created_at,OLD.origin_if_match) THEN
  RAISE EXCEPTION 'receipt identity is immutable' USING ERRCODE='42501';
 END IF;
 RETURN NEW;
END; $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'command origin rollback requires separately approved evidence procedure'; END $$;
-- +goose StatementEnd
