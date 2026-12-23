-- Apartment identity and lifecycle. Owner lives in membership, not here.
CREATE TABLE apartments (
    id uuid PRIMARY KEY,
    status text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT apartments_status CHECK (status IN ('provisioning', 'active'))
);
