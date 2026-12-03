-- ============================================================================
-- ClickCore Platform — Migration 000001: Core Multi-Tenant & Global Registries
-- ============================================================================

CREATE TABLE IF NOT EXISTS tenants (
    id          BIGSERIAL PRIMARY KEY,
    type        VARCHAR(20)  NOT NULL CHECK (type IN ('club', 'organizer')),
    slug        VARCHAR(100) NOT NULL UNIQUE,
    name        VARCHAR(255) NOT NULL,
    logo_url    TEXT,
    theme_json  JSONB        NOT NULL DEFAULT '{}'::jsonb,
    province    VARCHAR(100),
    city        VARCHAR(100),
    status      VARCHAR(20)  NOT NULL DEFAULT 'active' CHECK (status IN ('trial', 'active', 'suspended', 'archived')),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS tenant_domains (
    id          BIGSERIAL PRIMARY KEY,
    tenant_id   BIGINT       NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    host        VARCHAR(255) NOT NULL UNIQUE,
    is_primary  BOOLEAN      NOT NULL DEFAULT FALSE,
    verified_at TIMESTAMPTZ,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tenant_domains_tenant_id ON tenant_domains(tenant_id);

CREATE TABLE IF NOT EXISTS users (
    id               BIGSERIAL PRIMARY KEY,
    email            VARCHAR(150) NOT NULL UNIQUE,
    username         VARCHAR(100) UNIQUE,
    password_hash    VARCHAR(255) NOT NULL,
    full_name        VARCHAR(255) NOT NULL,
    phone            VARCHAR(50),
    photo_url        TEXT,
    is_platform_admin BOOLEAN     NOT NULL DEFAULT FALSE,
    status           VARCHAR(20)  NOT NULL DEFAULT 'active',
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS roles (
    id          BIGSERIAL PRIMARY KEY,
    tenant_id   BIGINT       NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name        VARCHAR(100) NOT NULL,
    description VARCHAR(255),
    permissions JSONB        NOT NULL DEFAULT '[]'::jsonb,
    is_system   BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, name)
);

CREATE TABLE IF NOT EXISTS tenant_memberships (
    id          BIGSERIAL PRIMARY KEY,
    tenant_id   BIGINT      NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id     BIGINT      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id     BIGINT      NOT NULL REFERENCES roles(id),
    status      VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, user_id)
);

CREATE TABLE IF NOT EXISTS tenant_entitlements (
    id            BIGSERIAL PRIMARY KEY,
    tenant_id     BIGINT      NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    product       VARCHAR(30) NOT NULL CHECK (product IN ('club', 'tournament')),
    features_json JSONB       NOT NULL DEFAULT '{}'::jsonb,
    expires_at    TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, product)
);

-- Global Athlete Registry (platform-level, linked by ClubMember & Tournament Participant)
CREATE TABLE IF NOT EXISTS athletes (
    id                     BIGSERIAL PRIMARY KEY,
    public_slug            VARCHAR(160) NOT NULL UNIQUE,
    full_name              VARCHAR(255) NOT NULL,
    normalized_name        VARCHAR(255) NOT NULL,
    gender                 VARCHAR(20)  NOT NULL CHECK (gender IN ('PUTRA', 'PUTRI')),
    birth_date             DATE,
    birth_year             INT,
    nationality            VARCHAR(10)  NOT NULL DEFAULT 'IDN',
    province               VARCHAR(100),
    photo_url              TEXT,
    current_club_tenant_id BIGINT       REFERENCES tenants(id) ON DELETE SET NULL,
    privacy_level          VARCHAR(20)  NOT NULL DEFAULT 'public' CHECK (privacy_level IN ('public', 'limited', 'hidden')),
    claimed_by_user_id     BIGINT       REFERENCES users(id) ON DELETE SET NULL,
    merged_into_id         BIGINT       REFERENCES athletes(id) ON DELETE SET NULL,
    created_at             TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at             TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_athletes_matching ON athletes(normalized_name, gender, birth_date);

-- Unified Swim Results (from Official Tournaments & Club Time Trials)
CREATE TABLE IF NOT EXISTS swim_results (
    id           BIGSERIAL PRIMARY KEY,
    athlete_id   BIGINT      NOT NULL REFERENCES athletes(id) ON DELETE CASCADE,
    source       VARCHAR(20) NOT NULL CHECK (source IN ('tournament', 'time_trial')),
    source_id    BIGINT      NOT NULL,
    tenant_id    BIGINT      NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    event_key    VARCHAR(80) NOT NULL, -- e.g. 50M_FREESTYLE
    distance_m   INT         NOT NULL,
    stroke       VARCHAR(40) NOT NULL,
    pool_length  VARCHAR(10) NOT NULL CHECK (pool_length IN ('25M', '50M')),
    gender       VARCHAR(20) NOT NULL CHECK (gender IN ('PUTRA', 'PUTRI')),
    age_group    VARCHAR(50) NOT NULL,
    time_ms      INT         NOT NULL,
    round        VARCHAR(20) NOT NULL DEFAULT 'preliminary',
    rank         INT         NOT NULL DEFAULT 0,
    wa_points    INT         NOT NULL DEFAULT 0,
    status       VARCHAR(10) NOT NULL DEFAULT 'OK' CHECK (status IN ('OK', 'DQ', 'DNS', 'DNF')),
    swum_at      DATE        NOT NULL,
    is_official  BOOLEAN     NOT NULL DEFAULT FALSE,
    is_public    BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_swim_results_ranking
    ON swim_results(event_key, pool_length, gender, age_group, is_official, status, time_ms);
CREATE INDEX IF NOT EXISTS idx_swim_results_athlete ON swim_results(athlete_id, swum_at DESC);
