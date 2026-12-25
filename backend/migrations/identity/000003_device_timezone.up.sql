-- Optional IANA zone so notification can compute the device calendar date (ADR 0012).
ALTER TABLE devices
    ADD COLUMN timezone text NOT NULL DEFAULT 'UTC';

ALTER TABLE devices
    ADD CONSTRAINT devices_timezone CHECK (timezone <> '');
