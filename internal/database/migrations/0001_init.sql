-- Initial schema and reference data.
--
-- Written to be idempotent: on an empty database it creates everything; on a database
-- created earlier by the Java backend (Liquibase changesets 001–006) it only fills in
-- what may be missing and leaves existing data alone.

CREATE TABLE IF NOT EXISTS cities (
    id         UUID PRIMARY KEY,
    name       VARCHAR(100) NOT NULL UNIQUE,
    code       VARCHAR(50)  NOT NULL UNIQUE,
    created_at TIMESTAMPTZ  NOT NULL
);

CREATE TABLE IF NOT EXISTS users (
    id                 UUID PRIMARY KEY,
    email              VARCHAR(255) NOT NULL UNIQUE,
    password_hash      VARCHAR(255) NOT NULL,
    full_name          VARCHAR(150) NOT NULL,
    city_id            UUID CONSTRAINT fk_users_city REFERENCES cities (id),
    preferred_language VARCHAR(10)  NOT NULL DEFAULT 'RU',
    status             VARCHAR(20)  NOT NULL DEFAULT 'ACTIVE',
    created_at         TIMESTAMPTZ  NOT NULL,
    updated_at         TIMESTAMPTZ  NOT NULL
);

CREATE TABLE IF NOT EXISTS user_roles (
    user_id UUID        NOT NULL CONSTRAINT fk_user_roles_user REFERENCES users (id) ON DELETE CASCADE,
    role    VARCHAR(50) NOT NULL,
    PRIMARY KEY (user_id, role)
);

CREATE TABLE IF NOT EXISTS refresh_tokens (
    id         UUID PRIMARY KEY,
    user_id    UUID         NOT NULL CONSTRAINT fk_refresh_tokens_user REFERENCES users (id) ON DELETE CASCADE,
    token      VARCHAR(500) NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ  NOT NULL,
    revoked    BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ  NOT NULL
);

CREATE TABLE IF NOT EXISTS categories (
    id          UUID PRIMARY KEY,
    name        VARCHAR(100) NOT NULL UNIQUE,
    code        VARCHAR(50)  NOT NULL UNIQUE,
    description TEXT,
    created_at  TIMESTAMPTZ  NOT NULL
);

CREATE TABLE IF NOT EXISTS tags (
    id         UUID PRIMARY KEY,
    name       VARCHAR(50) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS organizations (
    id                  UUID PRIMARY KEY,
    name                VARCHAR(250) NOT NULL,
    description         TEXT,
    contacts            TEXT,
    verification_status VARCHAR(30)  NOT NULL DEFAULT 'PENDING',
    created_by          UUID         NOT NULL CONSTRAINT fk_organizations_created_by REFERENCES users (id),
    created_at          TIMESTAMPTZ  NOT NULL,
    updated_at          TIMESTAMPTZ  NOT NULL
);

CREATE TABLE IF NOT EXISTS organization_members (
    id              UUID PRIMARY KEY,
    organization_id UUID        NOT NULL CONSTRAINT fk_org_members_org REFERENCES organizations (id) ON DELETE CASCADE,
    user_id         UUID        NOT NULL CONSTRAINT fk_org_members_user REFERENCES users (id) ON DELETE CASCADE,
    role            VARCHAR(50) NOT NULL DEFAULT 'MEMBER',
    created_at      TIMESTAMPTZ NOT NULL,
    CONSTRAINT uk_org_user UNIQUE (organization_id, user_id)
);

CREATE TABLE IF NOT EXISTS events (
    id                    UUID PRIMARY KEY,
    organization_id       UUID CONSTRAINT fk_events_organization REFERENCES organizations (id),
    city_id               UUID          NOT NULL CONSTRAINT fk_events_city REFERENCES cities (id),
    title                 VARCHAR(250)  NOT NULL,
    description           TEXT          NOT NULL,
    start_at              TIMESTAMPTZ   NOT NULL,
    end_at                TIMESTAMPTZ   NOT NULL,
    registration_deadline TIMESTAMPTZ,
    location              VARCHAR(500),
    event_format          VARCHAR(20)   NOT NULL DEFAULT 'OFFLINE',
    price                 DECIMAL(12, 2)         DEFAULT 0.00,
    currency              VARCHAR(10)            DEFAULT 'KZT',
    is_free               BOOLEAN       NOT NULL DEFAULT TRUE,
    has_certificate       BOOLEAN       NOT NULL DEFAULT FALSE,
    has_prizes            BOOLEAN       NOT NULL DEFAULT FALSE,
    publication_status    VARCHAR(30)   NOT NULL DEFAULT 'DRAFT',
    event_status          VARCHAR(30)   NOT NULL DEFAULT 'SCHEDULED',
    source_url            VARCHAR(1000),
    rejection_reason      TEXT,
    created_by            UUID          NOT NULL CONSTRAINT fk_events_created_by REFERENCES users (id),
    created_at            TIMESTAMPTZ   NOT NULL,
    updated_at            TIMESTAMPTZ   NOT NULL,
    published_at          TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS event_categories (
    event_id    UUID NOT NULL CONSTRAINT fk_event_cat_event REFERENCES events (id) ON DELETE CASCADE,
    category_id UUID NOT NULL CONSTRAINT fk_event_cat_cat REFERENCES categories (id) ON DELETE CASCADE,
    PRIMARY KEY (event_id, category_id)
);

CREATE TABLE IF NOT EXISTS event_tags (
    event_id UUID NOT NULL CONSTRAINT fk_event_tags_event REFERENCES events (id) ON DELETE CASCADE,
    tag_id   UUID NOT NULL CONSTRAINT fk_event_tags_tag REFERENCES tags (id) ON DELETE CASCADE,
    PRIMARY KEY (event_id, tag_id)
);

CREATE TABLE IF NOT EXISTS event_audiences (
    event_id UUID        NOT NULL CONSTRAINT fk_event_aud_event REFERENCES events (id) ON DELETE CASCADE,
    audience VARCHAR(50) NOT NULL,
    PRIMARY KEY (event_id, audience)
);

-- Performers of an event (singer, comedian, speaker…), ordered by position.
CREATE TABLE IF NOT EXISTS event_performers (
    event_id    UUID          NOT NULL CONSTRAINT fk_event_performers_event REFERENCES events (id) ON DELETE CASCADE,
    position    INT           NOT NULL,
    name        VARCHAR(200)  NOT NULL,
    role        VARCHAR(100),
    description TEXT,
    image_url   VARCHAR(1000),
    PRIMARY KEY (event_id, position)
);

CREATE TABLE IF NOT EXISTS favorites (
    id         UUID PRIMARY KEY,
    user_id    UUID        NOT NULL CONSTRAINT fk_favorites_user REFERENCES users (id) ON DELETE CASCADE,
    event_id   UUID        NOT NULL CONSTRAINT fk_favorites_event REFERENCES events (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT uk_user_favorite_event UNIQUE (user_id, event_id)
);

CREATE TABLE IF NOT EXISTS moderation_history (
    id           UUID PRIMARY KEY,
    event_id     UUID        NOT NULL CONSTRAINT fk_mod_hist_event REFERENCES events (id) ON DELETE CASCADE,
    moderator_id UUID        NOT NULL CONSTRAINT fk_mod_hist_moderator REFERENCES users (id),
    action       VARCHAR(50) NOT NULL,
    reason       TEXT,
    created_at   TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_events_publication_status ON events (publication_status);
CREATE INDEX IF NOT EXISTS idx_events_city_id ON events (city_id);
CREATE INDEX IF NOT EXISTS idx_events_start_at ON events (start_at);
CREATE INDEX IF NOT EXISTS idx_events_is_free ON events (is_free);
CREATE INDEX IF NOT EXISTS idx_favorites_user_id ON favorites (user_id);

-- Reference data ------------------------------------------------------------------------

INSERT INTO cities (id, name, code, created_at) VALUES
    ('a1b2c3d4-0001-4000-8000-000000000001', 'Кызылорда', 'kyzylorda', '2026-01-01 00:00:00+00'),
    ('a1b2c3d4-0001-4000-8000-000000000002', 'Астана',    'astana',    '2026-01-01 00:00:00+00'),
    ('a1b2c3d4-0001-4000-8000-000000000003', 'Алматы',    'almaty',    '2026-01-01 00:00:00+00'),
    ('a1b2c3d4-0001-4000-8000-000000000004', 'Шымкент',   'shymkent',  '2026-01-01 00:00:00+00')
ON CONFLICT DO NOTHING;

INSERT INTO categories (id, name, code, description, created_at) VALUES
    ('b1b2c3d4-0002-4000-8000-000000000001', 'IT и Инновации',               'it-tech',   'Хакатоны, митапы, программирование, AI и IT-конференции', '2026-01-01 00:00:00+00'),
    ('b1b2c3d4-0002-4000-8000-000000000002', 'Образование и Наука',          'education', 'Курсы, лекции, воркшопы и научные гранты',                '2026-01-01 00:00:00+00'),
    ('b1b2c3d4-0002-4000-8000-000000000003', 'Бизнес и Предпринимательство', 'business',  'Стартап-инкубаторы, питчинги, бизнес-форумы и гранты',    '2026-01-01 00:00:00+00'),
    ('b1b2c3d4-0002-4000-8000-000000000004', 'Культура и Искусство',         'culture',   'Выставки, фестивали, концерты и творческие конкурсы',     '2026-01-01 00:00:00+00'),
    ('b1b2c3d4-0002-4000-8000-000000000005', 'Спорт и Здоровье',             'sports',    'Марафоны, спортивные турниры и мастер-классы',            '2026-01-01 00:00:00+00'),
    ('b1b2c3d4-0002-4000-8000-000000000006', 'Концерты и Музыка',            'concerts',  'Сольные концерты, музыкальные шоу и эстрада',             '2026-01-01 00:00:00+00')
ON CONFLICT DO NOTHING;

INSERT INTO tags (id, name, created_at) VALUES
    ('c1b2c3d4-0003-4000-8000-000000000001', 'хакатон',    '2026-01-01 00:00:00+00'),
    ('c1b2c3d4-0003-4000-8000-000000000002', 'бесплатно',  '2026-01-01 00:00:00+00'),
    ('c1b2c3d4-0003-4000-8000-000000000003', 'студентам',  '2026-01-01 00:00:00+00'),
    ('c1b2c3d4-0003-4000-8000-000000000004', 'гранты',     '2026-01-01 00:00:00+00'),
    ('c1b2c3d4-0003-4000-8000-000000000005', 'сертификат', '2026-01-01 00:00:00+00')
ON CONFLICT DO NOTHING;

-- Default administrator: admin@eventhub.kz / Admin123! — change the password after the first login.
INSERT INTO users (id, email, password_hash, full_name, city_id, preferred_language, status, created_at, updated_at) VALUES
    ('d1b2c3d4-0004-4000-8000-000000000001', 'admin@eventhub.kz',
     '$2a$10$1mIDinGaKk6xHUGknZ/mg.D.0Gz2ApgJljTHY8cEsuq75Yq7wvB9q',
     'System Administrator', 'a1b2c3d4-0001-4000-8000-000000000001', 'RU', 'ACTIVE',
     '2026-01-01 00:00:00+00', '2026-01-01 00:00:00+00')
ON CONFLICT DO NOTHING;

INSERT INTO user_roles (user_id, role) VALUES
    ('d1b2c3d4-0004-4000-8000-000000000001', 'ROLE_ADMIN'),
    ('d1b2c3d4-0004-4000-8000-000000000001', 'ROLE_MODERATOR'),
    ('d1b2c3d4-0004-4000-8000-000000000001', 'ROLE_USER')
ON CONFLICT DO NOTHING;

-- Liquibase changeset 004-fix-seed-admin, for databases that never got it:
-- roles without the ROLE_ prefix and the admin hash that did not match Admin123!.
DELETE FROM user_roles r
 WHERE r.role NOT LIKE 'ROLE\_%'
   AND EXISTS (SELECT 1 FROM user_roles p WHERE p.user_id = r.user_id AND p.role = 'ROLE_' || r.role);
UPDATE user_roles SET role = 'ROLE_' || role WHERE role NOT LIKE 'ROLE\_%';
UPDATE users
   SET password_hash = '$2a$10$1mIDinGaKk6xHUGknZ/mg.D.0Gz2ApgJljTHY8cEsuq75Yq7wvB9q'
 WHERE email = 'admin@eventhub.kz'
   AND password_hash = '$2a$10$eE62hX9P4l0FkPqGZ25y.O2d9F9R5uE1mYJk1b0Xq1V8u2q.b6mre';

-- Verified demo organizations owned by the administrator.
INSERT INTO organizations (id, name, description, contacts, verification_status, created_by, created_at, updated_at) VALUES
    ('f1b2c3d4-0006-4000-8000-000000000001', 'Kyzylorda Hub',
     'Региональный IT-хаб Кызылорды: поддерживает стартапы и молодых разработчиков, проводит хакатоны, митапы и образовательные программы, помогает командам найти менторов и инвесторов.',
     'г. Кызылорда', 'VERIFIED', 'd1b2c3d4-0004-4000-8000-000000000001', '2026-01-01 00:00:00+00', '2026-01-01 00:00:00+00'),
    ('f1b2c3d4-0006-4000-8000-000000000002', 'ФК «Кайсар»',
     'Футбольный клуб из Кызылорды. Домашние матчи проводит на стадионе «Кайсар Арена».',
     'г. Кызылорда, Кайсар Арена', 'VERIFIED', 'd1b2c3d4-0004-4000-8000-000000000001', '2026-01-01 00:00:00+00', '2026-01-01 00:00:00+00')
ON CONFLICT DO NOTHING;

INSERT INTO organization_members (id, organization_id, user_id, role, created_at) VALUES
    ('f1b2c3d4-0007-4000-8000-000000000001', 'f1b2c3d4-0006-4000-8000-000000000001', 'd1b2c3d4-0004-4000-8000-000000000001', 'OWNER', '2026-01-01 00:00:00+00'),
    ('f1b2c3d4-0007-4000-8000-000000000002', 'f1b2c3d4-0006-4000-8000-000000000002', 'd1b2c3d4-0004-4000-8000-000000000001', 'OWNER', '2026-01-01 00:00:00+00')
ON CONFLICT DO NOTHING;

-- Liquibase changeset 006-delete-past-events, for Liquibase databases that never got it.
-- (The October 2026 demo events it removed are not seeded here at all.)
DO $$
DECLARE
    already_cleaned BOOLEAN;
BEGIN
    IF to_regclass('databasechangelog') IS NOT NULL THEN
        EXECUTE 'SELECT EXISTS (SELECT 1 FROM databasechangelog WHERE id = ''006-delete-past-events'')'
           INTO already_cleaned;
        IF NOT already_cleaned THEN
            DELETE FROM events WHERE COALESCE(end_at, start_at) < CURRENT_TIMESTAMP;
        END IF;
    END IF;
END $$;
