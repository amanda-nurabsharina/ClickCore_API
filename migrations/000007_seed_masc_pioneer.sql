-- ============================================================================
-- ClickCore Platform — Migration 000007: Seed MASC Pioneer Lifetime Tenant
-- ============================================================================

-- Allow 'lifetime' billing cycle for pioneer/VIP tenants
ALTER TABLE plans DROP CONSTRAINT IF EXISTS plans_billing_cycle_check;
ALTER TABLE plans ADD CONSTRAINT plans_billing_cycle_check
    CHECK (billing_cycle IN ('monthly', 'yearly', 'per_event', 'lifetime'));

-- Hidden (is_active = false) lifetime pioneer plans so they don't appear on public /pricing
INSERT INTO plans (code, name, product, price_idr, billing_cycle, limits_json, is_active)
VALUES
    ('pioneer_club_lifetime',       'Pioneer Club (Lifetime Free)',       'club',       0, 'lifetime', '{"max_members": 0, "wa_quota": 0, "is_lifetime": true}'::jsonb, FALSE),
    ('pioneer_tournament_lifetime', 'Pioneer Tournament (Lifetime Free)', 'tournament', 0, 'lifetime', '{"max_events": 0, "max_participants": 0, "is_lifetime": true}'::jsonb, FALSE)
ON CONFLICT (code) DO NOTHING;

-- Seed MASC Swim Club as Pioneer Tenant #1 (idempotent)
INSERT INTO tenants (type, slug, name, theme_json, province, city, status)
VALUES ('club', 'masc', 'MASC Swim Club', '{"primary":"#0284c7"}'::jsonb, 'Banten', 'Tangerang', 'active')
ON CONFLICT (slug) DO NOTHING;

DO $$
DECLARE
    masc_id BIGINT;
    club_plan_id BIGINT;
    tour_plan_id BIGINT;
    base_dom TEXT;
BEGIN
    SELECT id INTO masc_id FROM tenants WHERE slug = 'masc' LIMIT 1;
    SELECT value INTO base_dom FROM platform_settings WHERE key = 'club_base_domain' LIMIT 1;
    IF base_dom IS NULL OR base_dom = '' THEN
        base_dom := 'clickcore.id';
    END IF;

    -- Primary subdomain: masc.{base_dom}
    INSERT INTO tenant_domains (tenant_id, host, is_primary, verified_at)
    VALUES (masc_id, 'masc.' || base_dom, TRUE, NOW())
    ON CONFLICT (host) DO NOTHING;

    -- Lifetime entitlements (expires_at = NULL) for BOTH Club and Tournament
    INSERT INTO tenant_entitlements (tenant_id, product, features_json, expires_at)
    VALUES
        (masc_id, 'club',       '{"pioneer_lifetime": true}'::jsonb, NULL),
        (masc_id, 'tournament', '{"pioneer_lifetime": true}'::jsonb, NULL)
    ON CONFLICT (tenant_id, product) DO UPDATE SET expires_at = NULL, features_json = EXCLUDED.features_json;

    -- Default Tenant Admin role for MASC
    INSERT INTO roles (tenant_id, name, description, permissions, is_system)
    VALUES (masc_id, 'Tenant Admin', 'Full access within MASC', '["*"]'::jsonb, TRUE)
    ON CONFLICT (tenant_id, name) DO NOTHING;

    -- Lifetime subscriptions (only insert if MASC has no subscriptions yet)
    SELECT id INTO club_plan_id FROM plans WHERE code = 'pioneer_club_lifetime' LIMIT 1;
    SELECT id INTO tour_plan_id FROM plans WHERE code = 'pioneer_tournament_lifetime' LIMIT 1;

    IF NOT EXISTS (SELECT 1 FROM subscriptions WHERE tenant_id = masc_id) THEN
        INSERT INTO subscriptions (tenant_id, plan_id, status, current_period_start, current_period_end)
        VALUES
            (masc_id, club_plan_id, 'active', NOW(), NULL),
            (masc_id, tour_plan_id, 'active', NOW(), NULL);
    END IF;
END $$;
