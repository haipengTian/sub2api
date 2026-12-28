-- User-to-account affinity policy per group & durable user->account bindings
-- Keeps each user pinned to a stable primary account (assigned by least bound users)
-- to avoid cross-account drifting and reduce upstream risk-control triggers.

CREATE TABLE IF NOT EXISTS group_affinity_policies (
    group_id BIGINT PRIMARY KEY,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    max_users_per_account INT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_group_account_affinities (
    user_id BIGINT NOT NULL,
    group_id BIGINT NOT NULL,
    account_id BIGINT NOT NULL,
    assigned_by VARCHAR(16) NOT NULL DEFAULT 'auto',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, group_id)
);

CREATE INDEX IF NOT EXISTS idx_ugaa_group_account
    ON user_group_account_affinities (group_id, account_id);
