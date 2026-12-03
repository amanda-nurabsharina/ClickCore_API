-- ============================================================================
-- ClickCore Platform — Migration 000003: CMS, Club & Tournament Tables + RLS
-- ============================================================================

-- 1. SHARED CMS ENGINE (owner_type: 'tenant' | 'tournament' | 'platform')
CREATE TABLE IF NOT EXISTS cms_sites (
    id                 BIGSERIAL PRIMARY KEY,
    owner_type         VARCHAR(20)  NOT NULL CHECK (owner_type IN ('tenant', 'tournament', 'platform')),
    owner_id           BIGINT       NOT NULL,
    app_name           VARCHAR(255) NOT NULL DEFAULT '',
    app_tagline        VARCHAR(255) NOT NULL DEFAULT '',
    logo_url           TEXT,
    wa_number          VARCHAR(50),
    default_wa_template TEXT,
    footer_description TEXT,
    footer_text        TEXT,
    email              VARCHAR(150),
    address            TEXT,
    social_json        JSONB        NOT NULL DEFAULT '{}'::jsonb,
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (owner_type, owner_id)
);

CREATE TABLE IF NOT EXISTS cms_menus (
    id         BIGSERIAL PRIMARY KEY,
    owner_type VARCHAR(20)  NOT NULL CHECK (owner_type IN ('tenant', 'tournament', 'platform')),
    owner_id   BIGINT       NOT NULL,
    parent_id  BIGINT       REFERENCES cms_menus(id) ON DELETE CASCADE,
    name       VARCHAR(100) NOT NULL,
    slug       VARCHAR(150) NOT NULL,
    url        VARCHAR(255) NOT NULL,
    sort_order INT          NOT NULL DEFAULT 0,
    icon       VARCHAR(50),
    is_visible BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (owner_type, owner_id, slug)
);

CREATE TABLE IF NOT EXISTS cms_banners (
    id                 BIGSERIAL PRIMARY KEY,
    owner_type         VARCHAR(20)  NOT NULL CHECK (owner_type IN ('tenant', 'tournament', 'platform')),
    owner_id           BIGINT       NOT NULL,
    title              VARCHAR(255) NOT NULL,
    badge_text         VARCHAR(150),
    description        TEXT,
    image_url          TEXT         NOT NULL,
    cta_primary_text   VARCHAR(100),
    cta_primary_url    VARCHAR(255),
    cta_secondary_text VARCHAR(100),
    cta_secondary_url  VARCHAR(255),
    sort_order         INT          NOT NULL DEFAULT 0,
    status             VARCHAR(20)  NOT NULL DEFAULT 'published',
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS cms_sections (
    id              BIGSERIAL PRIMARY KEY,
    owner_type      VARCHAR(20)  NOT NULL CHECK (owner_type IN ('tenant', 'tournament', 'platform')),
    owner_id        BIGINT       NOT NULL,
    page_slug       VARCHAR(100) NOT NULL DEFAULT 'homepage',
    section_code    VARCHAR(100) NOT NULL,
    section_type    VARCHAR(50)  NOT NULL DEFAULT 'custom',
    badge_text      VARCHAR(150),
    title           VARCHAR(255) NOT NULL,
    description     TEXT,
    content_payload JSONB        NOT NULL DEFAULT '{}'::jsonb,
    sort_order      INT          NOT NULL DEFAULT 0,
    is_published    BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (owner_type, owner_id, page_slug, section_code)
);

-- 2. CLUB MODULE TABLES
CREATE TABLE IF NOT EXISTS club_members (
    id            BIGSERIAL PRIMARY KEY,
    tenant_id     BIGINT       NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    athlete_id    BIGINT       REFERENCES athletes(id) ON DELETE SET NULL,
    user_id       BIGINT       REFERENCES users(id) ON DELETE SET NULL,
    member_number VARCHAR(100) NOT NULL,
    full_name     VARCHAR(255) NOT NULL,
    nickname      VARCHAR(100),
    gender        VARCHAR(20)  NOT NULL CHECK (gender IN ('PUTRA', 'PUTRI')),
    birth_place   VARCHAR(150),
    birth_date    DATE,
    phone         VARCHAR(50),
    parent_name   VARCHAR(150),
    parent_phone  VARCHAR(50),
    email         VARCHAR(150),
    address       TEXT,
    school        VARCHAR(200),
    join_date     DATE,
    status        VARCHAR(30)  NOT NULL DEFAULT 'active',
    photo_url     TEXT,
    document_url  TEXT,
    notes         TEXT,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (tenant_id, member_number)
);

CREATE TABLE IF NOT EXISTS club_coaches (
    id                    BIGSERIAL PRIMARY KEY,
    tenant_id             BIGINT           NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id               BIGINT           REFERENCES users(id) ON DELETE SET NULL,
    name                  VARCHAR(255)     NOT NULL,
    email                 VARCHAR(150),
    phone                 VARCHAR(50),
    role_title            VARCHAR(255)     NOT NULL,
    license_badge         VARCHAR(255),
    experience            VARCHAR(255),
    description           TEXT,
    verification_text     VARCHAR(255),
    photo_url             TEXT,
    hourly_rate           DOUBLE PRECISION NOT NULL DEFAULT 100000,
    availability_schedule TEXT,
    sort_order            INT              NOT NULL DEFAULT 0,
    is_active             BOOLEAN          NOT NULL DEFAULT TRUE,
    created_at            TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ      NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS club_training_programs (
    id            BIGSERIAL PRIMARY KEY,
    tenant_id     BIGINT       NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    category      VARCHAR(100) NOT NULL,
    title         VARCHAR(255) NOT NULL,
    subtitle      VARCHAR(255),
    age_badge     VARCHAR(100),
    popular_badge VARCHAR(100),
    description   TEXT,
    features      TEXT,
    price         VARCHAR(100),
    image_url     TEXT,
    wa_template   TEXT,
    sort_order    INT          NOT NULL DEFAULT 0,
    is_active     BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS club_facilities (
    id          BIGSERIAL PRIMARY KEY,
    tenant_id   BIGINT       NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    title       VARCHAR(255) NOT NULL,
    tag_text    VARCHAR(100),
    description TEXT,
    specs_text  VARCHAR(255),
    image_url   TEXT,
    sort_order  INT          NOT NULL DEFAULT 0,
    is_active   BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS club_achievements (
    id          BIGSERIAL PRIMARY KEY,
    tenant_id   BIGINT       NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    title       VARCHAR(255) NOT NULL,
    year        VARCHAR(20)  NOT NULL,
    medal_type  VARCHAR(30)  NOT NULL DEFAULT 'gold',
    event_name  VARCHAR(255),
    winner_name VARCHAR(255),
    sort_order  INT          NOT NULL DEFAULT 0,
    is_active   BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS club_testimonials (
    id         BIGSERIAL PRIMARY KEY,
    tenant_id  BIGINT       NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name       VARCHAR(255) NOT NULL,
    role_title VARCHAR(255) NOT NULL,
    content    TEXT         NOT NULL,
    rating     INT          NOT NULL DEFAULT 5,
    avatar_url TEXT,
    sort_order INT          NOT NULL DEFAULT 0,
    is_active  BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS club_coach_payrolls (
    id             BIGSERIAL PRIMARY KEY,
    tenant_id      BIGINT           NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    coach_id       BIGINT           NOT NULL REFERENCES club_coaches(id) ON DELETE CASCADE,
    period_title   VARCHAR(100)     NOT NULL,
    start_date     VARCHAR(20),
    end_date       VARCHAR(20),
    total_hours    DOUBLE PRECISION NOT NULL DEFAULT 0,
    hourly_rate    DOUBLE PRECISION NOT NULL DEFAULT 0,
    base_salary    DOUBLE PRECISION NOT NULL DEFAULT 0,
    bonus          DOUBLE PRECISION NOT NULL DEFAULT 0,
    deduction      DOUBLE PRECISION NOT NULL DEFAULT 0,
    total_amount   DOUBLE PRECISION NOT NULL,
    status         VARCHAR(30)      NOT NULL DEFAULT 'DRAFT',
    paid_at        TIMESTAMPTZ,
    payment_method VARCHAR(50)      NOT NULL DEFAULT 'TRANSFER',
    notes          TEXT,
    finance_tx_id  BIGINT,
    created_at     TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ      NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS club_finance_transactions (
    id               BIGSERIAL PRIMARY KEY,
    tenant_id        BIGINT           NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    transaction_type VARCHAR(10)      NOT NULL CHECK (transaction_type IN ('IN', 'OUT')),
    category         VARCHAR(100)     NOT NULL,
    amount           DOUBLE PRECISION NOT NULL,
    transaction_date DATE             NOT NULL,
    title            VARCHAR(255)     NOT NULL,
    description      TEXT,
    payment_method   VARCHAR(50)      NOT NULL DEFAULT 'TRANSFER',
    reference_number VARCHAR(100),
    attachment_url   TEXT,
    coach_payroll_id BIGINT,
    recorded_by      VARCHAR(100),
    created_at       TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ      NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS club_athlete_reports (
    id                         BIGSERIAL PRIMARY KEY,
    tenant_id                  BIGINT       NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    member_id                  BIGINT       NOT NULL REFERENCES club_members(id) ON DELETE CASCADE,
    report_period              VARCHAR(100) NOT NULL,
    report_date                DATE         NOT NULL,
    performance_grade          VARCHAR(50)  NOT NULL DEFAULT 'A (Sangat Baik)',
    consistency_score          INT          NOT NULL DEFAULT 90,
    attendance_rate            INT          NOT NULL DEFAULT 95,
    physical_fitness_score     INT          NOT NULL DEFAULT 88,
    technical_discipline_score INT          NOT NULL DEFAULT 90,
    coach_notes                TEXT,
    evaluation_details         JSONB        NOT NULL DEFAULT '[]'::jsonb,
    evaluator_name             VARCHAR(150),
    status                     VARCHAR(20)  NOT NULL DEFAULT 'published',
    created_at                 TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at                 TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS time_trial_strokes (
    id            BIGSERIAL PRIMARY KEY,
    tenant_id     BIGINT       NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    event_code    VARCHAR(50)  NOT NULL,
    name          VARCHAR(255) NOT NULL,
    distance      VARCHAR(50)  NOT NULL,
    stroke        VARCHAR(50)  NOT NULL,
    schedule_date VARCHAR(50),
    schedule_time VARCHAR(50)  DEFAULT '08:00 WIB',
    sort_order    INT          NOT NULL DEFAULT 0,
    is_active     BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS time_trial_sessions (
    id          BIGSERIAL PRIMARY KEY,
    tenant_id   BIGINT       NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    title       VARCHAR(255) NOT NULL,
    date        DATE         NOT NULL,
    location    VARCHAR(255),
    pool_length VARCHAR(20)  NOT NULL DEFAULT '25M',
    max_lanes   INT          NOT NULL DEFAULT 6,
    status      VARCHAR(30)  NOT NULL DEFAULT 'draft',
    notes       TEXT,
    is_public   BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS time_trial_entries (
    id           BIGSERIAL PRIMARY KEY,
    tenant_id    BIGINT      NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    session_id   BIGINT      NOT NULL REFERENCES time_trial_sessions(id) ON DELETE CASCADE,
    member_id    BIGINT      NOT NULL REFERENCES club_members(id) ON DELETE CASCADE,
    stroke_id    BIGINT      NOT NULL REFERENCES time_trial_strokes(id) ON DELETE CASCADE,
    seed_time    VARCHAR(50) NOT NULL DEFAULT 'NT',
    seed_time_ms INT         NOT NULL DEFAULT 0,
    status       VARCHAR(30) NOT NULL DEFAULT 'registered',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS time_trial_heats (
    id          BIGSERIAL PRIMARY KEY,
    tenant_id   BIGINT       NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    session_id  BIGINT       NOT NULL REFERENCES time_trial_sessions(id) ON DELETE CASCADE,
    stroke_id   BIGINT       NOT NULL REFERENCES time_trial_strokes(id) ON DELETE CASCADE,
    heat_number INT          NOT NULL,
    date        VARCHAR(50),
    start_time  VARCHAR(50),
    notes       VARCHAR(255),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS time_trial_lanes (
    id             BIGSERIAL PRIMARY KEY,
    tenant_id      BIGINT      NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    heat_id        BIGINT      NOT NULL REFERENCES time_trial_heats(id) ON DELETE CASCADE,
    lane_number    INT         NOT NULL,
    entry_id       BIGINT      REFERENCES time_trial_entries(id) ON DELETE SET NULL,
    member_id      BIGINT      REFERENCES club_members(id) ON DELETE SET NULL,
    result_time    VARCHAR(50),
    result_time_ms INT         NOT NULL DEFAULT 0,
    status         VARCHAR(20) NOT NULL DEFAULT 'OK',
    rank           INT         NOT NULL DEFAULT 0,
    coach_notes    TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 3. TOURNAMENT MODULE TABLES
CREATE TABLE IF NOT EXISTS tournaments (
    id                      BIGSERIAL PRIMARY KEY,
    tenant_id               BIGINT       NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    slug                    VARCHAR(160) NOT NULL UNIQUE,
    name                    VARCHAR(255) NOT NULL,
    description             TEXT,
    location                VARCHAR(255),
    pool_length             VARCHAR(20)  NOT NULL DEFAULT '50M',
    max_lanes               INT          NOT NULL DEFAULT 8,
    registration_start_date DATE,
    registration_end_date   DATE,
    event_start_date        DATE,
    event_end_date          DATE,
    approval_status         VARCHAR(30)  NOT NULL DEFAULT 'draft' CHECK (approval_status IN ('draft','submitted','approved','rejected','published','archived')),
    approval_notes          TEXT,
    approved_by             BIGINT       REFERENCES users(id) ON DELETE SET NULL,
    approved_at             TIMESTAMPTZ,
    is_active               BOOLEAN      NOT NULL DEFAULT TRUE,
    is_buku_acara_locked    BOOLEAN      NOT NULL DEFAULT FALSE,
    is_buku_acara_published BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at              TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS swimming_events (
    id            BIGSERIAL PRIMARY KEY,
    tenant_id     BIGINT           NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    tournament_id BIGINT           NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    event_code    INT              NOT NULL,
    event_name    VARCHAR(255)     NOT NULL,
    distance      VARCHAR(50)      NOT NULL,
    stroke        VARCHAR(50)      NOT NULL,
    gender        VARCHAR(20)      NOT NULL CHECK (gender IN ('PUTRA', 'PUTRI')),
    age_group     VARCHAR(50)      NOT NULL DEFAULT 'OPEN',
    fee           DOUBLE PRECISION NOT NULL DEFAULT 150000,
    schedule_date VARCHAR(50),
    schedule_time VARCHAR(100)     DEFAULT '08:00 WIB',
    heat_category VARCHAR(30)      NOT NULL DEFAULT 'HEAT',
    is_active     BOOLEAN          NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ      NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS participants (
    id                    BIGSERIAL PRIMARY KEY,
    tenant_id             BIGINT       NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    athlete_id            BIGINT       REFERENCES athletes(id) ON DELETE SET NULL,
    club_tenant_id        BIGINT       REFERENCES tenants(id) ON DELETE SET NULL,
    name                  VARCHAR(255) NOT NULL,
    gender                VARCHAR(20)  NOT NULL CHECK (gender IN ('PUTRA', 'PUTRI')),
    club                  VARCHAR(255) NOT NULL,
    pic                   VARCHAR(150),
    contact               VARCHAR(50),
    email                 VARCHAR(150),
    birth_date            DATE,
    age_group             VARCHAR(50),
    verification_doc_type VARCHAR(100) DEFAULT 'Akte Kelahiran',
    verification_doc_url  TEXT,
    is_active             BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at            TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS registrations (
    id                BIGSERIAL PRIMARY KEY,
    tenant_id         BIGINT       NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    tournament_id     BIGINT       NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
    registration_code VARCHAR(50)  NOT NULL,
    participant_id    BIGINT       NOT NULL REFERENCES participants(id) ON DELETE CASCADE,
    swimming_event_id BIGINT       NOT NULL REFERENCES swimming_events(id) ON DELETE CASCADE,
    time_seed         VARCHAR(50)  NOT NULL DEFAULT 'NT',
    time_seed_ms      INT          NOT NULL DEFAULT 0,
    heat_number       INT          NOT NULL DEFAULT 0,
    line_number       INT          NOT NULL DEFAULT 0,
    payment_status    VARCHAR(30)  NOT NULL DEFAULT 'pending',
    payment_method    VARCHAR(100) NOT NULL DEFAULT 'Transfer Bank',
    sender_bank_owner VARCHAR(255),
    payment_proof_url TEXT,
    race_result_time  VARCHAR(50),
    race_result_ms    INT          NOT NULL DEFAULT 0,
    rank              INT          NOT NULL DEFAULT 0,
    final_heat_number INT          NOT NULL DEFAULT 0,
    final_line_number INT          NOT NULL DEFAULT 0,
    final_result_time VARCHAR(50),
    final_result_ms   INT          NOT NULL DEFAULT 0,
    final_rank        INT          NOT NULL DEFAULT 0,
    is_finalist       BOOLEAN      NOT NULL DEFAULT FALSE,
    is_additional     BOOLEAN      NOT NULL DEFAULT FALSE,
    is_active         BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_registrations_code ON registrations(registration_code);

CREATE TABLE IF NOT EXISTS race_result_logs (
    id              BIGSERIAL PRIMARY KEY,
    tenant_id       BIGINT       NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    tournament_id   BIGINT       NOT NULL,
    registration_id BIGINT       NOT NULL,
    swimmer_name    VARCHAR(255),
    club_name       VARCHAR(255),
    event_code      INT,
    event_name      VARCHAR(255),
    round           VARCHAR(30),
    heat_number     INT,
    line_number     INT,
    action          VARCHAR(50)  NOT NULL,
    old_value       TEXT,
    new_value       TEXT,
    operator_name   VARCHAR(150),
    notes           TEXT,
    ip_address      VARCHAR(50),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- 4. ENABLE RLS ON ALL TENANT-OWNED TABLES
DO $$
DECLARE
    tbl TEXT;
    tables TEXT[] := ARRAY[
        'club_members','club_coaches','club_training_programs','club_facilities',
        'club_achievements','club_testimonials','club_coach_payrolls','club_finance_transactions',
        'club_athlete_reports','time_trial_strokes','time_trial_sessions','time_trial_entries',
        'time_trial_heats','time_trial_lanes','tournaments','swimming_events',
        'participants','registrations','race_result_logs'
    ];
BEGIN
    FOREACH tbl IN ARRAY tables LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', tbl);
        EXECUTE format('DROP POLICY IF EXISTS tenant_isolation ON %I', tbl);
        EXECUTE format(
            'CREATE POLICY tenant_isolation ON %I USING (current_setting(''app.bypass_rls'', true) = ''on'' OR tenant_id = NULLIF(current_setting(''app.tenant_id'', true), '''')::bigint)',
            tbl
        );
    END LOOP;
END $$;
