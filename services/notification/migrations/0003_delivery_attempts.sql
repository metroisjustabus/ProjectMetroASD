-- Spec 014 (NFR2, MI-06), decision 2 (Sofia, 2026-12-06): columns added to table 17 of
-- docs/planning/Dados_Seed.md to retry failed deliveries. The status enum is unchanged: a
-- notification that is still PENDING with delivery_attempts at the maximum has been given up.
ALTER TABLE notifications ADD COLUMN delivery_attempts INTEGER NOT NULL DEFAULT 0 CHECK (delivery_attempts >= 0);
ALTER TABLE notifications ADD COLUMN last_delivery_error TEXT;
-- UTC; the earliest time the resender may (re)deliver it. Also a lease: whoever claims it pushes
-- this forward, so no other worker delivers it at the same time (FT-09).
ALTER TABLE notifications ADD COLUMN next_attempt_at TEXT;

CREATE INDEX notifications_due ON notifications (status, next_attempt_at);
