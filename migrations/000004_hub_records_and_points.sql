-- ============================================================================
-- ClickCore Platform — Migration 000004: Hub Rankings, Records, Limits & News
-- ============================================================================

CREATE TABLE IF NOT EXISTS point_base_times (
    id           BIGSERIAL PRIMARY KEY,
    event_key    VARCHAR(80) NOT NULL, -- e.g. 50M_FREESTYLE
    pool_length  VARCHAR(10) NOT NULL CHECK (pool_length IN ('25M', '50M')),
    gender       VARCHAR(20) NOT NULL CHECK (gender IN ('PUTRA', 'PUTRI')),
    base_time_ms INT         NOT NULL,
    season_year  INT         NOT NULL,
    source       VARCHAR(50) NOT NULL DEFAULT 'WORLD_AQUATICS',
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (event_key, pool_length, gender, season_year)
);

CREATE TABLE IF NOT EXISTS qualifying_standards (
    id            BIGSERIAL PRIMARY KEY,
    name          VARCHAR(120) NOT NULL, -- e.g. Limit PON 2028, Limit Kejurnas KU
    event_key     VARCHAR(80)  NOT NULL,
    pool_length   VARCHAR(10)  NOT NULL CHECK (pool_length IN ('25M', '50M')),
    gender        VARCHAR(20)  NOT NULL CHECK (gender IN ('PUTRA', 'PUTRI')),
    age_group     VARCHAR(50)  NOT NULL,
    limit_time_ms INT          NOT NULL,
    valid_from    DATE,
    valid_until   DATE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS swim_records (
    id          BIGSERIAL PRIMARY KEY,
    scope       VARCHAR(20) NOT NULL CHECK (scope IN ('platform', 'meet', 'club')),
    scope_id    BIGINT      NOT NULL DEFAULT 0,
    event_key   VARCHAR(80) NOT NULL,
    pool_length VARCHAR(10) NOT NULL CHECK (pool_length IN ('25M', '50M')),
    gender      VARCHAR(20) NOT NULL CHECK (gender IN ('PUTRA', 'PUTRI')),
    age_group   VARCHAR(50) NOT NULL,
    athlete_id  BIGINT      NOT NULL REFERENCES athletes(id) ON DELETE CASCADE,
    time_ms     INT         NOT NULL,
    result_id   BIGINT      REFERENCES swim_results(id) ON DELETE SET NULL,
    achieved_at DATE        NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (scope, scope_id, event_key, pool_length, gender, age_group)
);

CREATE TABLE IF NOT EXISTS hub_posts (
    id           BIGSERIAL PRIMARY KEY,
    slug         VARCHAR(160) NOT NULL UNIQUE,
    title        VARCHAR(255) NOT NULL,
    category     VARCHAR(60)  NOT NULL DEFAULT 'Berita',
    summary      TEXT,
    body         TEXT         NOT NULL,
    cover_url    TEXT,
    is_published BOOLEAN      NOT NULL DEFAULT TRUE,
    published_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
