-- Migration 254: User daily check-in (blind-box rewards & 7-day streak bonus)
CREATE TABLE IF NOT EXISTS user_daily_checkins (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    checkin_date DATE NOT NULL,
    reward_amount NUMERIC(20, 8) NOT NULL DEFAULT 0,
    bonus_amount NUMERIC(20, 8) NOT NULL DEFAULT 0,
    streak_days INT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, checkin_date)
);

CREATE INDEX IF NOT EXISTS idx_user_daily_checkins_user_date
    ON user_daily_checkins (user_id, checkin_date DESC);
