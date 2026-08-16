CREATE INDEX IF NOT EXISTS idx_visits_enterprise_status ON visits(enterprise_id,status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_visits_creator ON visits(creator_id,created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_visits_tags ON visits USING gin(tags);
CREATE INDEX IF NOT EXISTS idx_comments_visit_time ON comments(visit_id,created_at);
CREATE INDEX IF NOT EXISTS idx_audit_enterprise_time ON audit_events(enterprise_id,created_at DESC);
CREATE INDEX IF NOT EXISTS idx_refresh_family ON refresh_tokens(family_id) WHERE revoked_at IS NULL;
