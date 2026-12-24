CREATE TABLE outbox (
    id uuid PRIMARY KEY,
    event_type text NOT NULL CHECK (event_type <> ''),
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz
);

CREATE INDEX outbox_unpublished_idx ON outbox (created_at) WHERE published_at IS NULL;

CREATE TABLE inbox (
    event_id uuid PRIMARY KEY,
    event_type text NOT NULL CHECK (event_type <> ''),
    processed_at timestamptz NOT NULL DEFAULT now()
);
