-- Append-only Premium feed. Source domains are not rewritten.
CREATE TABLE history_entries (
    id uuid PRIMARY KEY,
    apartment_id uuid NOT NULL,
    kind text NOT NULL,
    at timestamptz NOT NULL,
    text text NOT NULL,
    source_key text NOT NULL,
    CONSTRAINT history_kind CHECK (kind IN ('appliance_replaced', 'maintenance_completed', 'payment_settled')),
    CONSTRAINT history_text CHECK (char_length(text) BETWEEN 1 AND 500),
    CONSTRAINT history_source_key UNIQUE (apartment_id, source_key)
);

CREATE INDEX history_entries_apartment_at_idx ON history_entries (apartment_id, at DESC, id);
