-- +goose Up
ALTER TABLE proxy_inspect_rules
    ADD COLUMN mark_suspicious BOOLEAN NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE proxy_inspect_rules DROP COLUMN IF EXISTS mark_suspicious;