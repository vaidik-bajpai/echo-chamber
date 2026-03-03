-- +migrate Down
DROP INDEX idx_voices_org_id;
DROP INDEX idx_voices_variant;
DROP TABLE voices;
DROP TYPE voice_category;
DROP TYPE voice_variant;
