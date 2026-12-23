-- Sides, memberships, and per-user apartment slots (FR-1, FR-6, NFR-6).
-- One owner per side; a person is on at most one side of an apartment.

CREATE TABLE user_slots (
    user_id uuid PRIMARY KEY
);

CREATE TABLE sides (
    apartment_id uuid NOT NULL,
    side text NOT NULL,
    generation integer NOT NULL DEFAULT 1,
    PRIMARY KEY (apartment_id, side),
    CONSTRAINT sides_side CHECK (side IN ('landlord', 'tenant')),
    CONSTRAINT sides_generation CHECK (generation >= 1)
);

CREATE TABLE memberships (
    apartment_id uuid NOT NULL,
    user_id uuid NOT NULL,
    side text NOT NULL,
    role text NOT NULL,
    is_owner boolean NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (apartment_id, user_id),
    CONSTRAINT memberships_side_fk FOREIGN KEY (apartment_id, side)
        REFERENCES sides (apartment_id, side),
    CONSTRAINT memberships_role CHECK (role IN ('landlord', 'tenant', 'resident')),
    CONSTRAINT memberships_role_side CHECK (
        (role = 'tenant' AND side = 'tenant')
        OR (role IN ('landlord', 'resident') AND side = 'landlord')
    )
);

CREATE UNIQUE INDEX memberships_one_owner_per_side
    ON memberships (apartment_id, side)
    WHERE is_owner;

CREATE INDEX memberships_user_id_idx ON memberships (user_id);
