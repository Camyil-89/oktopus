ALTER TABLE oktopus.proxy_access_log
    ADD COLUMN IF NOT EXISTS viewed UInt8 DEFAULT 0;