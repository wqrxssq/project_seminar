-- Rooms belong to an apartment. An appliance is bound to a room of the same
-- apartment, or sits on the apartment when room_id is null.
CREATE TABLE rooms (
    id uuid PRIMARY KEY,
    apartment_id uuid NOT NULL REFERENCES apartments (id),
    name text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT rooms_name CHECK (char_length(btrim(name)) BETWEEN 1 AND 200),
    CONSTRAINT rooms_apartment_id_id UNIQUE (apartment_id, id)
);

CREATE INDEX rooms_apartment_id_idx ON rooms (apartment_id);

CREATE TABLE appliances (
    id uuid PRIMARY KEY,
    apartment_id uuid NOT NULL REFERENCES apartments (id),
    room_id uuid,
    name text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT appliances_name CHECK (char_length(btrim(name)) BETWEEN 1 AND 200),
    CONSTRAINT appliances_room_fk FOREIGN KEY (apartment_id, room_id)
        REFERENCES rooms (apartment_id, id)
);

CREATE INDEX appliances_apartment_id_idx ON appliances (apartment_id);
