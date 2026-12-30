package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func (r *userRepository) GetUserDailyCheckinSummary(ctx context.Context, userID int64, limit int) ([]service.DailyCheckinRecord, int, float64, error) {
	if r == nil || r.sql == nil || userID <= 0 {
		return nil, 0, 0, nil
	}
	if limit <= 0 || limit > 60 {
		limit = 14
	}

	var totalCount int
	var totalEarned float64
	if err := scanSingleRow(ctx, r.sql, `
		SELECT COUNT(*), COALESCE(SUM(reward_amount + bonus_amount), 0)
		FROM user_daily_checkins
		WHERE user_id = $1
	`, []any{userID}, &totalCount, &totalEarned); err != nil {
		if isMissingRelationErr(err) {
			return nil, 0, 0, nil
		}
		return nil, 0, 0, fmt.Errorf("query daily checkin totals: %w", err)
	}

	rows, err := r.sql.QueryContext(ctx, `
		SELECT TO_CHAR(checkin_date, 'YYYY-MM-DD'), reward_amount, bonus_amount, streak_days, created_at
		FROM user_daily_checkins
		WHERE user_id = $1
		ORDER BY checkin_date DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		if isMissingRelationErr(err) {
			return nil, 0, 0, nil
		}
		return nil, 0, 0, fmt.Errorf("query recent daily checkins: %w", err)
	}
	var records []service.DailyCheckinRecord
	for rows.Next() {
		var rec service.DailyCheckinRecord
		var createdAt time.Time
		if scanErr := rows.Scan(&rec.Date, &rec.RewardAmount, &rec.BonusAmount, &rec.StreakDays, &createdAt); scanErr != nil {
			_ = rows.Close()
			return nil, 0, 0, scanErr
		}
		rec.TotalAmount = rec.RewardAmount + rec.BonusAmount
		rec.CreatedAt = createdAt
		records = append(records, rec)
	}
	_ = rows.Close()
	return records, totalCount, totalEarned, nil
}

func (r *userRepository) InsertUserDailyCheckin(
	ctx context.Context,
	userID int64,
	checkinDate string,
	rewardAmount, bonusAmount float64,
	streakDays int,
) (bool, error) {
	if r == nil || r.sql == nil {
		return false, fmt.Errorf("database executor unavailable")
	}
	res, err := r.sql.ExecContext(ctx, `
		INSERT INTO user_daily_checkins (user_id, checkin_date, reward_amount, bonus_amount, streak_days, created_at)
		VALUES ($1, $2::date, $3, $4, $5, NOW())
		ON CONFLICT (user_id, checkin_date) DO NOTHING
	`, userID, checkinDate, rewardAmount, bonusAmount, streakDays)
	if err != nil {
		return false, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}
