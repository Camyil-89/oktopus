-- +goose Up
ALTER TABLE proxy_inspect_rules
    ADD COLUMN rule_type TEXT NOT NULL DEFAULT 'request';

ALTER TABLE proxy_inspect_rules
    ADD CONSTRAINT proxy_inspect_rules_rule_type_check CHECK (rule_type IN ('request', 'response'));

DROP INDEX IF EXISTS proxy_inspect_rules_instance_sort_idx;

CREATE INDEX proxy_inspect_rules_instance_type_sort_idx
    ON proxy_inspect_rules (instance_id, rule_type, sort_order);

-- +goose Down
DROP INDEX IF EXISTS proxy_inspect_rules_instance_type_sort_idx;

CREATE INDEX proxy_inspect_rules_instance_sort_idx ON proxy_inspect_rules (instance_id, sort_order);

ALTER TABLE proxy_inspect_rules DROP CONSTRAINT IF EXISTS proxy_inspect_rules_rule_type_check;

ALTER TABLE proxy_inspect_rules DROP COLUMN IF EXISTS rule_type;