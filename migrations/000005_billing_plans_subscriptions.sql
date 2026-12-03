-- ============================================================================
-- ClickCore Platform — Migration 000005: Plans, Subscriptions & Manual Invoices
-- ============================================================================

CREATE TABLE IF NOT EXISTS plans (
    id            BIGSERIAL PRIMARY KEY,
    code          VARCHAR(50)  NOT NULL UNIQUE,
    name          VARCHAR(120) NOT NULL,
    product       VARCHAR(30)  NOT NULL CHECK (product IN ('club', 'tournament')),
    price_idr     BIGINT       NOT NULL DEFAULT 0,
    billing_cycle VARCHAR(20)  NOT NULL DEFAULT 'monthly' CHECK (billing_cycle IN ('monthly', 'yearly', 'per_event')),
    limits_json   JSONB        NOT NULL DEFAULT '{}'::jsonb,
    is_active     BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS subscriptions (
    id                   BIGSERIAL PRIMARY KEY,
    tenant_id            BIGINT      NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    plan_id              BIGINT      NOT NULL REFERENCES plans(id),
    status               VARCHAR(20) NOT NULL DEFAULT 'trial' CHECK (status IN ('trial', 'active', 'past_due', 'cancelled')),
    trial_ends_at        TIMESTAMPTZ,
    current_period_start TIMESTAMPTZ,
    current_period_end   TIMESTAMPTZ,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_subscriptions_tenant_id ON subscriptions(tenant_id);

CREATE TABLE IF NOT EXISTS invoices (
    id                BIGSERIAL PRIMARY KEY,
    invoice_number    VARCHAR(60)  NOT NULL UNIQUE,
    tenant_id         BIGINT       NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    subscription_id   BIGINT       REFERENCES subscriptions(id) ON DELETE SET NULL,
    plan_id           BIGINT       NOT NULL REFERENCES plans(id),
    amount_idr        BIGINT       NOT NULL,
    status            VARCHAR(30)  NOT NULL DEFAULT 'unpaid' CHECK (status IN ('unpaid', 'pending_verification', 'paid', 'rejected')),
    payment_provider  VARCHAR(40)  NOT NULL DEFAULT 'manual_transfer',
    sender_bank_owner VARCHAR(255),
    payment_proof_url TEXT,
    paid_at           TIMESTAMPTZ,
    verified_by       BIGINT       REFERENCES users(id) ON DELETE SET NULL,
    notes             TEXT,
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_invoices_tenant_status ON invoices(tenant_id, status);

-- Seed default SaaS plans (idempotent)
INSERT INTO plans (code, name, product, price_idr, billing_cycle, limits_json)
VALUES
    ('club_starter',  'Club Starter',   'club',       199000, 'monthly',   '{"max_members": 50, "wa_quota": 500}'::jsonb),
    ('club_pro',      'Club Pro',       'club',       499000, 'monthly',   '{"max_members": 0,  "wa_quota": 5000}'::jsonb),
    ('meet_single',   'Meet Per-Event', 'tournament', 750000, 'per_event', '{"max_events": 1,  "max_participants": 500}'::jsonb),
    ('organizer_pro', 'Organizer Pro',  'tournament', 999000, 'monthly',   '{"max_events": 0,  "max_participants": 0}'::jsonb)
ON CONFLICT (code) DO NOTHING;
