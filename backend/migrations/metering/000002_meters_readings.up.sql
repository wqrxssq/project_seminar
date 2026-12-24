-- Meters and one current reading per meter and calendar month (FR-9, FR-10, NFR-13).
CREATE TABLE meters (
    id uuid PRIMARY KEY,
    apartment_id uuid NOT NULL,
    kind text NOT NULL,
    name text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT meters_kind CHECK (kind IN ('electricity', 'cold_water', 'hot_water', 'gas', 'custom')),
    CONSTRAINT meters_custom_name CHECK (kind <> 'custom' OR name <> ''),
    CONSTRAINT meters_name_len CHECK (char_length(name) <= 200)
);

CREATE INDEX meters_apartment_id_idx ON meters (apartment_id);

CREATE TABLE readings (
    meter_id uuid NOT NULL REFERENCES meters (id),
    month text NOT NULL,
    value double precision NOT NULL,
    read_on date NOT NULL,
    photo_object_id uuid,
    committed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (meter_id, month),
    CONSTRAINT readings_month CHECK (month ~ '^[0-9]{4}-(0[1-9]|1[0-2])$')
);

-- Pending photo submit. The current month row stays until object.committed.
CREATE TABLE reading_uploads (
    meter_id uuid NOT NULL REFERENCES meters (id),
    month text NOT NULL,
    value double precision NOT NULL,
    read_on date NOT NULL,
    photo_object_id uuid NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (meter_id, month),
    CONSTRAINT reading_uploads_month CHECK (month ~ '^[0-9]{4}-(0[1-9]|1[0-2])$')
);
