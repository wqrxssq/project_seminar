CREATE TABLE stories (
    id text PRIMARY KEY
        CHECK (id IN ('utilities', 'electricity_modes', 'insurance', 'registration')),
    position smallint NOT NULL UNIQUE CHECK (position BETWEEN 1 AND 4),
    title text NOT NULL CHECK (title <> ''),
    body text NOT NULL CHECK (body <> ''),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- Draft copy. Product text is not final; see docs/PRD.md WHAT-13.
INSERT INTO stories (id, position, title, body) VALUES
    ('utilities', 1, 'Что входит в ЖКХ',
     'Квартплата складывается из содержания дома, коммунальных услуг и взносов на капремонт.'),
    ('electricity_modes', 2, 'Режимы счётчика электричества',
     'Однотарифный счётчик считает всё вместе, многотарифный — отдельно день и ночь.'),
    ('insurance', 3, 'Страховка',
     'Страховка квартиры покрывает ущерб от залива, пожара и кражи. Условия зависят от полиса.'),
    ('registration', 4, 'Регистрация в квартире',
     'Наниматель может оформить временную регистрацию с согласия собственника.');
