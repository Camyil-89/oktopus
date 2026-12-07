-- Однократный бэкфилл для существующих баз (новые — колонка в 01_schema.sql).
ALTER TABLE oktopus.proxy_access_log
    ADD COLUMN IF NOT EXISTS policy_anomaly_attack UInt8 DEFAULT 0;

-- Мутация: совпадает с policyanomaly.Payload.AnyDetected() и CHSearchDetectTrue.
ALTER TABLE oktopus.proxy_access_log
    UPDATE policy_anomaly_attack = 1
    WHERE policy_anomaly_attack = 0
      AND id IN (
        SELECT log_id
        FROM oktopus.proxy_access_log_inspect_kv
        WHERE inspect_rule_id = '00000000-0000-4000-8000-000000000001'
          AND field_key = 'policy_anomaly'
          AND positionCaseInsensitive(field_value, '"detect":true') > 0
      );