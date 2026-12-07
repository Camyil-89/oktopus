-- +goose Up
ALTER TABLE settings
    ADD COLUMN access_log_suspicious_retention_days INTEGER NOT NULL DEFAULT 365
        CHECK (access_log_suspicious_retention_days = 0 OR access_log_suspicious_retention_days >= 1);

-- +goose Down
ALTER TABLE settings DROP COLUMN IF EXISTS access_log_suspicious_retention_days;