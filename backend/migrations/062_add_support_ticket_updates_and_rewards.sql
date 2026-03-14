CREATE TABLE IF NOT EXISTS support_ticket_updates (
    id BIGSERIAL PRIMARY KEY,
    ticket_id BIGINT NOT NULL REFERENCES support_tickets(id) ON DELETE CASCADE,
    kind VARCHAR(20) NOT NULL,
    visibility VARCHAR(20) NOT NULL DEFAULT 'public',
    content TEXT NOT NULL DEFAULT '',
    status_from VARCHAR(20) NULL,
    status_to VARCHAR(20) NULL,
    created_by BIGINT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_support_ticket_updates_ticket_created_at
    ON support_ticket_updates(ticket_id, created_at ASC, id ASC);

CREATE INDEX IF NOT EXISTS idx_support_ticket_updates_visibility
    ON support_ticket_updates(visibility);

CREATE TABLE IF NOT EXISTS support_ticket_reward_issues (
    id BIGSERIAL PRIMARY KEY,
    ticket_id BIGINT NOT NULL REFERENCES support_tickets(id) ON DELETE CASCADE,
    redeem_code_id BIGINT NOT NULL REFERENCES redeem_codes(id) ON DELETE RESTRICT,
    group_id BIGINT NOT NULL REFERENCES groups(id) ON DELETE RESTRICT,
    validity_days INT NOT NULL DEFAULT 1,
    issued_by BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    recipient_user_id BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    recipient_email VARCHAR(255) NOT NULL,
    note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_support_ticket_reward_issues_ticket
    ON support_ticket_reward_issues(ticket_id, created_at DESC, id DESC);
