-- =============================================================================
-- AI-Driven Ticket Management Platform — Database Schema + Seed Data
-- Tech Spec: Multi-tenant ticket visibility, analytics, RBAC
-- =============================================================================

-- 1. EXTENSIONS
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- 2. TENANTS TABLE (partner banks)
CREATE TABLE IF NOT EXISTS tenants (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(255) NOT NULL,
    slug        VARCHAR(50)  UNIQUE NOT NULL,
    logo_url    TEXT,
    created_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 3. MERCHANTS TABLE
CREATE TABLE IF NOT EXISTS merchants (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID REFERENCES tenants(id) ON DELETE CASCADE,
    name        VARCHAR(255) NOT NULL,
    email       VARCHAR(255),
    external_id VARCHAR(100),
    created_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 4. TICKETS TABLE (core entity)
CREATE TABLE IF NOT EXISTS tickets (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    freshdesk_id         VARCHAR(50) UNIQUE NOT NULL,
    tenant_id            UUID REFERENCES tenants(id) ON DELETE CASCADE,
    merchant_id          UUID REFERENCES merchants(id) ON DELETE CASCADE,
    merchant_name        VARCHAR(255),
    bank_id              VARCHAR(50) NOT NULL,
    subject              TEXT NOT NULL,
    description          TEXT,
    issue_type           VARCHAR(50),
    status               VARCHAR(50)  NOT NULL DEFAULT 'open',
    priority             VARCHAR(50)  NOT NULL DEFAULT 'medium',
    owner                VARCHAR(50),
    assigned_to          VARCHAR(255),
    created_at           TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    resolved_at          TIMESTAMP WITH TIME ZONE,
    sla_due_at           TIMESTAMP WITH TIME ZONE,
    sla_is_breached      BOOLEAN DEFAULT FALSE
);

-- 5. TICKET COMMENTS TABLE
CREATE TABLE IF NOT EXISTS ticket_comments (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id   UUID NOT NULL REFERENCES tickets(id) ON DELETE CASCADE,
    sender      VARCHAR(255),
    sender_type VARCHAR(50),  -- 'bank', 'razorpay', 'merchant'
    content     TEXT,
    is_public   BOOLEAN DEFAULT TRUE,
    created_at  TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- 6. TICKET ATTACHMENTS TABLE
CREATE TABLE IF NOT EXISTS ticket_attachments (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    comment_id      UUID NOT NULL REFERENCES ticket_comments(id) ON DELETE CASCADE,
    filename        VARCHAR(255),
    file_size_bytes INT,
    file_url        TEXT,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 7. TICKET METRICS TABLE (aggregated analytics, refreshed hourly by Airflow)
CREATE TABLE IF NOT EXISTS ticket_metrics (
    id                          VARCHAR(255) PRIMARY KEY,
    bank_id                     VARCHAR(50),
    issue_type                  VARCHAR(50),
    date                        DATE NOT NULL,
    total_tickets               INT DEFAULT 0,
    resolved_tickets            INT DEFAULT 0,
    avg_resolution_time_hours   FLOAT,
    sla_compliance_rate         FLOAT,
    breached_tickets            INT DEFAULT 0,
    updated_at                  TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- 8. USER SESSIONS TABLE
CREATE TABLE IF NOT EXISTS user_sessions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         VARCHAR(50) NOT NULL,
    email           VARCHAR(255),
    name            VARCHAR(255),
    role            VARCHAR(50),
    bank_ids        JSONB,       -- Array of bank IDs user has access to
    merchant_ids    JSONB,       -- Array of merchant IDs (for RMs)
    access_token    TEXT,
    refresh_token   TEXT,
    created_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    expires_at      TIMESTAMP WITH TIME ZONE NOT NULL
);

-- 9. EXPORT JOBS TABLE
CREATE TABLE IF NOT EXISTS export_jobs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         VARCHAR(50) NOT NULL,
    filters         JSONB,
    status          VARCHAR(50) DEFAULT 'pending',  -- pending, processing, completed, failed
    file_url        TEXT,
    total_rows      INT,
    created_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    completed_at    TIMESTAMP WITH TIME ZONE,
    expires_at      TIMESTAMP WITH TIME ZONE
);

-- 10. INDEXES
CREATE INDEX IF NOT EXISTS idx_tickets_merchant_bank    ON tickets (merchant_id, bank_id);
CREATE INDEX IF NOT EXISTS idx_tickets_status           ON tickets (status);
CREATE INDEX IF NOT EXISTS idx_tickets_created_at       ON tickets (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_tickets_bank_id          ON tickets (bank_id);
CREATE INDEX IF NOT EXISTS idx_tickets_tenant_id        ON tickets (tenant_id);
CREATE INDEX IF NOT EXISTS idx_tickets_freshdesk_id     ON tickets (freshdesk_id);
CREATE INDEX IF NOT EXISTS idx_ticket_comments_ticket   ON ticket_comments (ticket_id);
CREATE INDEX IF NOT EXISTS idx_ticket_metrics_bank_date ON ticket_metrics (bank_id, date);
CREATE INDEX IF NOT EXISTS idx_ticket_metrics_issue     ON ticket_metrics (issue_type);
CREATE INDEX IF NOT EXISTS idx_user_sessions_user_id    ON user_sessions (user_id);
CREATE INDEX IF NOT EXISTS idx_user_sessions_expires    ON user_sessions (expires_at);
CREATE INDEX IF NOT EXISTS idx_merchant_name_trgm       ON merchants USING gin (name gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_merchants_tenant         ON merchants (tenant_id);

-- =============================================================================
-- SEED DATA
-- =============================================================================

-- Banks as tenants
INSERT INTO tenants (id, name, slug)
VALUES
    ('6765045f-acc8-49e1-a9eb-4696890c8400', 'HDFC Bank', 'hdfc'),
    ('7876156a-bbd9-5af2-bafe-5707901d9511', 'Axis Bank', 'axis'),
    ('8987267b-ccda-6b03-cbff-6818a12ea622', 'ICICI Bank', 'icici')
ON CONFLICT (id) DO NOTHING;

-- Merchants under HDFC
INSERT INTO merchants (id, tenant_id, name, email, external_id)
VALUES
    ('aaaa0001-0000-0000-0000-000000000001', '6765045f-acc8-49e1-a9eb-4696890c8400', 'ABC Corp',        'support@abccorp.in',    'MERCH_ABC'),
    ('aaaa0002-0000-0000-0000-000000000002', '6765045f-acc8-49e1-a9eb-4696890c8400', 'XYZ Retail',      'help@xyzretail.com',    'MERCH_XYZ'),
    ('aaaa0003-0000-0000-0000-000000000003', '6765045f-acc8-49e1-a9eb-4696890c8400', 'QuickMart Online', 'ops@quickmart.io',      'MERCH_QM')
ON CONFLICT (id) DO NOTHING;

-- Merchants under Axis
INSERT INTO merchants (id, tenant_id, name, email, external_id)
VALUES
    ('bbbb0001-0000-0000-0000-000000000001', '7876156a-bbd9-5af2-bafe-5707901d9511', 'Delta Foods',     'ops@deltafoods.in',     'MERCH_DF'),
    ('bbbb0002-0000-0000-0000-000000000002', '7876156a-bbd9-5af2-bafe-5707901d9511', 'Metro Mart',      'help@metromart.com',    'MERCH_MM')
ON CONFLICT (id) DO NOTHING;

-- Sample tickets (HDFC)
INSERT INTO tickets (tenant_id, merchant_id, freshdesk_id, merchant_name, bank_id, subject, description, issue_type, status, priority, owner, assigned_to, created_at, sla_due_at, sla_is_breached)
VALUES
    ('6765045f-acc8-49e1-a9eb-4696890c8400', 'aaaa0001-0000-0000-0000-000000000001', 'FD_1001', 'ABC Corp', 'HDFC',
     'Payment of Rs 50,000 not credited to merchant account',
     'Merchant reports payment of Rs 50,000 not credited to their settlement account after 48 hours.',
     'payment_settlement', 'open', 'high', 'tech_team', 'Priya S',
     NOW() - INTERVAL '2 hours', NOW() + INTERVAL '6 hours', FALSE),

    ('6765045f-acc8-49e1-a9eb-4696890c8400', 'aaaa0002-0000-0000-0000-000000000002', 'FD_1002', 'XYZ Retail', 'HDFC',
     'Refund not processed after 7 days',
     'Customer refund of Rs 12,500 still pending after 7 business days.',
     'payment_settlement', 'in_progress', 'medium', 'payments_team', 'Amit K',
     NOW() - INTERVAL '1 day', NOW() + INTERVAL '2 hours', FALSE),

    ('6765045f-acc8-49e1-a9eb-4696890c8400', 'aaaa0003-0000-0000-0000-000000000003', 'FD_1003', 'QuickMart Online', 'HDFC',
     'Settlement payout stuck in pending state',
     'Daily settlement payout of Rs 2,30,000 stuck in pending for 3 days.',
     'payment_settlement', 'open', 'urgent', 'payments_team', NULL,
     NOW() - INTERVAL '3 hours', NOW() - INTERVAL '1 hour', TRUE),

    ('6765045f-acc8-49e1-a9eb-4696890c8400', 'aaaa0001-0000-0000-0000-000000000001', 'FD_1004', 'ABC Corp', 'HDFC',
     'Suspicious transaction flagged — possible fraud on account',
     'Multiple transactions flagged as suspicious from IP addresses in different countries.',
     'fraud_risk', 'open', 'urgent', 'risk_team', 'Rahul M',
     NOW() - INTERVAL '30 minutes', NOW() + INTERVAL '2 hours', FALSE),

    ('6765045f-acc8-49e1-a9eb-4696890c8400', 'aaaa0002-0000-0000-0000-000000000002', 'FD_1005', 'XYZ Retail', 'HDFC',
     'Chargeback dispute raised by customer for order #8821',
     'Customer initiated chargeback for Rs 8,500 claiming goods not received.',
     'fraud_risk', 'in_progress', 'high', 'risk_team', 'Sneha R',
     NOW() - INTERVAL '5 hours', NOW() + INTERVAL '18 hours', FALSE),

    ('6765045f-acc8-49e1-a9eb-4696890c8400', 'aaaa0003-0000-0000-0000-000000000003', 'FD_1006', 'QuickMart Online', 'HDFC',
     'KYC document verification pending for 3 weeks',
     'Merchant KYC documents uploaded 3 weeks ago, still showing pending status.',
     'compliance_kyc', 'open', 'medium', 'banking_ops', NULL,
     NOW() - INTERVAL '12 hours', NOW() + INTERVAL '24 hours', FALSE),

    ('6765045f-acc8-49e1-a9eb-4696890c8400', 'aaaa0001-0000-0000-0000-000000000001', 'FD_1007', 'ABC Corp', 'HDFC',
     'GSTIN compliance certificate not accepted during onboarding',
     'System rejecting valid GSTIN certificate during merchant onboarding flow.',
     'compliance_kyc', 'open', 'low', 'banking_ops', 'Vikram D',
     NOW() - INTERVAL '2 days', NOW() + INTERVAL '48 hours', FALSE),

    ('6765045f-acc8-49e1-a9eb-4696890c8400', 'aaaa0002-0000-0000-0000-000000000002', 'FD_1008', 'XYZ Retail', 'HDFC',
     'Webhook not firing after successful payment — 500 error in logs',
     'Payment webhook endpoint returning 500 errors for all transactions since yesterday.',
     'technical', 'open', 'high', 'tech_team', 'Arjun P',
     NOW() - INTERVAL '1 hour', NOW() + INTERVAL '4 hours', FALSE),

    ('6765045f-acc8-49e1-a9eb-4696890c8400', 'aaaa0003-0000-0000-0000-000000000003', 'FD_1009', 'QuickMart Online', 'HDFC',
     'API integration returning timeout on /orders endpoint',
     'Orders API returning timeouts for requests > 30 seconds, affecting checkout flow.',
     'technical', 'in_progress', 'high', 'tech_team', 'Kiran L',
     NOW() - INTERVAL '6 hours', NOW() + INTERVAL '12 hours', FALSE),

    ('6765045f-acc8-49e1-a9eb-4696890c8400', 'aaaa0001-0000-0000-0000-000000000001', 'FD_1010', 'ABC Corp', 'HDFC',
     'New merchant onboarding stalled — need relationship manager help',
     'Merchant onboarding stuck at bank verification step for 2 weeks.',
     'account_management', 'open', 'medium', 'alliance_team', NULL,
     NOW() - INTERVAL '4 hours', NOW() + INTERVAL '24 hours', FALSE),

    ('6765045f-acc8-49e1-a9eb-4696890c8400', 'aaaa0002-0000-0000-0000-000000000002', 'FD_1011', 'XYZ Retail', 'HDFC',
     'Payment gateway down — transaction failed for all customers',
     'Complete payment gateway outage affecting all merchants on HDFC rails.',
     'technical', 'resolved', 'urgent', 'tech_team', 'Arjun P',
     NOW() - INTERVAL '3 days', NOW() - INTERVAL '2 days', FALSE),

    ('6765045f-acc8-49e1-a9eb-4696890c8400', 'aaaa0003-0000-0000-0000-000000000003', 'FD_1012', 'QuickMart Online', 'HDFC',
     'Unauthorized debit from merchant wallet — account frozen',
     'Merchant reports unauthorized debit of Rs 1,50,000. Account frozen pending investigation.',
     'fraud_risk', 'resolved', 'urgent', 'risk_team', 'Rahul M',
     NOW() - INTERVAL '4 days', NOW() - INTERVAL '3 days', FALSE)
ON CONFLICT (freshdesk_id) DO NOTHING;

-- Sample tickets (Axis Bank)
INSERT INTO tickets (tenant_id, merchant_id, freshdesk_id, merchant_name, bank_id, subject, description, issue_type, status, priority, owner, assigned_to, created_at, sla_due_at, sla_is_breached)
VALUES
    ('7876156a-bbd9-5af2-bafe-5707901d9511', 'bbbb0001-0000-0000-0000-000000000001', 'FD_2001', 'Delta Foods', 'AXIS',
     'Daily settlement delayed by 48 hours',
     'Delta Foods reports settlement payout delayed. Expected amount: Rs 4,50,000.',
     'payment_settlement', 'open', 'high', 'payments_team', NULL,
     NOW() - INTERVAL '5 hours', NOW() + INTERVAL '8 hours', FALSE),

    ('7876156a-bbd9-5af2-bafe-5707901d9511', 'bbbb0002-0000-0000-0000-000000000002', 'FD_2002', 'Metro Mart', 'AXIS',
     'SDK integration failing on Android devices',
     'Razorpay SDK crashing on Android 13+ devices during payment flow.',
     'technical', 'in_progress', 'high', 'tech_team', 'Deepa N',
     NOW() - INTERVAL '8 hours', NOW() + INTERVAL '16 hours', FALSE),

    ('7876156a-bbd9-5af2-bafe-5707901d9511', 'bbbb0001-0000-0000-0000-000000000001', 'FD_2003', 'Delta Foods', 'AXIS',
     'Merchant activation blocked — compliance documents expired',
     'Merchant cannot process payments as compliance documents expired last week.',
     'compliance_kyc', 'open', 'medium', 'banking_ops', 'Vikram D',
     NOW() - INTERVAL '1 day', NOW() + INTERVAL '24 hours', FALSE)
ON CONFLICT (freshdesk_id) DO NOTHING;

-- Sample ticket comments
INSERT INTO ticket_comments (ticket_id, sender, sender_type, content, is_public, created_at)
SELECT t.id, 'rm@hdfcbank.com', 'bank',
       'Merchant ABC Corp reports payment settlement issue. Please investigate urgently.',
       TRUE, t.created_at
FROM tickets t WHERE t.freshdesk_id = 'FD_1001'
ON CONFLICT DO NOTHING;

INSERT INTO ticket_comments (ticket_id, sender, sender_type, content, is_public, created_at)
SELECT t.id, 'tech_team', 'razorpay',
       'Investigating the settlement. Transaction found in processing queue. Escalating to payments infrastructure team.',
       TRUE, t.created_at + INTERVAL '4 hours'
FROM tickets t WHERE t.freshdesk_id = 'FD_1001'
ON CONFLICT DO NOTHING;

INSERT INTO ticket_comments (ticket_id, sender, sender_type, content, is_public, created_at)
SELECT t.id, 'tech_team', 'razorpay',
       'Internal note: Settlement batch ID #8821 stuck due to bank gateway timeout. Not sharing with merchant.',
       FALSE, t.created_at + INTERVAL '5 hours'
FROM tickets t WHERE t.freshdesk_id = 'FD_1001'
ON CONFLICT DO NOTHING;

-- Sample ticket metrics (analytics)
INSERT INTO ticket_metrics (id, bank_id, issue_type, date, total_tickets, resolved_tickets, avg_resolution_time_hours, sla_compliance_rate, breached_tickets)
VALUES
    ('HDFC_payment_settlement_2026-03-08', 'HDFC', 'payment_settlement', '2026-03-08', 45, 38, 22.3, 0.89, 5),
    ('HDFC_technical_2026-03-08',          'HDFC', 'technical',          '2026-03-08', 38, 34, 16.2, 0.94, 2),
    ('HDFC_fraud_risk_2026-03-08',         'HDFC', 'fraud_risk',         '2026-03-08', 22, 18, 28.5, 0.82, 4),
    ('HDFC_compliance_kyc_2026-03-08',     'HDFC', 'compliance_kyc',     '2026-03-08', 30, 25, 36.0, 0.78, 7),
    ('HDFC_account_management_2026-03-08', 'HDFC', 'account_management', '2026-03-08', 21, 17, 44.0, 0.72, 6),
    ('AXIS_payment_settlement_2026-03-08', 'AXIS', 'payment_settlement', '2026-03-08', 28, 24, 20.1, 0.91, 3),
    ('AXIS_technical_2026-03-08',          'AXIS', 'technical',          '2026-03-08', 15, 13, 14.5, 0.95, 1),
    ('HDFC_payment_settlement_2026-03-07', 'HDFC', 'payment_settlement', '2026-03-07', 42, 36, 21.0, 0.90, 4),
    ('HDFC_technical_2026-03-07',          'HDFC', 'technical',          '2026-03-07', 35, 30, 15.8, 0.93, 3),
    ('HDFC_payment_settlement_2026-03-06', 'HDFC', 'payment_settlement', '2026-03-06', 50, 42, 24.1, 0.86, 7),
    ('HDFC_technical_2026-03-06',          'HDFC', 'technical',          '2026-03-06', 40, 37, 17.0, 0.92, 3)
ON CONFLICT (id) DO NOTHING;
