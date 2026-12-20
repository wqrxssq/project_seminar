-- Invite links for 7x24h (FR-4, FR-5, NFR-10). Codes are unguessable and
-- do not encode apartment ids.

CREATE TABLE invites (
    code text PRIMARY KEY,
    apartment_id uuid NOT NULL,
    kind text NOT NULL,
    invited_role text NOT NULL,
    invited_side text NOT NULL,
    created_by uuid NOT NULL,
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    CONSTRAINT invites_kind CHECK (kind IN ('counterparty', 'same_side')),
    CONSTRAINT invites_role CHECK (invited_role IN ('landlord', 'tenant', 'resident')),
    CONSTRAINT invites_side CHECK (invited_side IN ('landlord', 'tenant')),
    CONSTRAINT invites_role_side CHECK (
        (invited_role = 'tenant' AND invited_side = 'tenant')
        OR (invited_role IN ('landlord', 'resident') AND invited_side = 'landlord')
    ),
    CONSTRAINT invites_ttl CHECK (expires_at > created_at)
);

CREATE INDEX invites_apartment_id_idx ON invites (apartment_id);
