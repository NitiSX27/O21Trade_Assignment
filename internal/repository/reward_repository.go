package repository

import (
	"database/sql"
	"errors"

	"github.com/nitishbhosle/stocky-assignment/internal/models"
)

var ErrUserNotFound = errors.New("user not found")
var ErrStockNotFound = errors.New("stock not found")

type RewardRepository struct {
	DB *sql.DB
}

func NewRewardRepository(db *sql.DB) *RewardRepository {
	return &RewardRepository{
		DB: db,
	}
}

func (r *RewardRepository) CheckUser(userID string) error {

	query := `
	SELECT id
	FROM users
	WHERE id=$1
	`

	var id string

	err := r.DB.QueryRow(query, userID).Scan(&id)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrUserNotFound
	}

	return err
}

func (r *RewardRepository) GetStockID(symbol string) (string, error) {

	query := `
	SELECT id
	FROM stocks
	WHERE symbol=$1
	`

	var stockID string

	err := r.DB.QueryRow(query, symbol).Scan(&stockID)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrStockNotFound
		}

		return "", err
	}

	return stockID, nil
}

func (r *RewardRepository) CreateReward(req models.RewardRequest) error {

	tx, err := r.DB.Begin()

	if err != nil {
		return err
	}

	defer tx.Rollback()

	stockID, err := r.GetStockID(req.Stock)

	if err != nil {
		return err
	}

	var rewardID string

	insertReward := `
	INSERT INTO reward_events
	(user_id,stock_id,quantity,rewarded_at)

	VALUES($1,$2,$3,$4)

	RETURNING id
	`

	err = tx.QueryRow(
		insertReward,
		req.UserID,
		stockID,
		req.Quantity,
		req.RewardedAt,
	).Scan(&rewardID)

	if err != nil {
		return err
	}

	insertLedger := `
	INSERT INTO ledger_entries
	(reward_id,account,amount,entry_type)

	VALUES($1,$2,$3,$4)
	`

	_, err = tx.Exec(
		insertLedger,
		rewardID,
		"STOCK_ASSET",
		1000,
		"DEBIT",
	)

	if err != nil {
		return err
	}

	_, err = tx.Exec(
		insertLedger,
		rewardID,
		"CASH",
		1000,
		"CREDIT",
	)

	if err != nil {
		return err
	}

	_, err = tx.Exec(
		insertLedger,
		rewardID,
		"BROKERAGE",
		20,
		"DEBIT",
	)

	if err != nil {
		return err
	}

	err = tx.Commit()

	if err != nil {
		return err
	}

	return nil
}

func (r *RewardRepository) GetTodayRewards(userID string) ([]models.TodayReward, error) {

	query := `
	SELECT
		r.id,
		r.user_id,
		s.symbol,
		r.quantity,
		r.rewarded_at
	FROM reward_events r
	JOIN stocks s ON r.stock_id = s.id
	WHERE r.user_id = $1
	AND DATE(r.rewarded_at) = CURRENT_DATE
	ORDER BY r.rewarded_at DESC
	`

	rows, err := r.DB.Query(query, userID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var rewards []models.TodayReward

	for rows.Next() {

		var reward models.TodayReward

		err := rows.Scan(
			&reward.ID,
			&reward.UserID,
			&reward.Stock,
			&reward.Quantity,
			&reward.RewardedAt,
		)

		if err != nil {
			return nil, err
		}

		rewards = append(rewards, reward)
	}

	return rewards, nil
}

func (r *RewardRepository) GetTodayStats(userID string) (map[string]string, error) {

	query := `
	SELECT
		s.symbol,
		SUM(r.quantity) as total_quantity
	FROM reward_events r
	JOIN stocks s ON r.stock_id = s.id
	WHERE r.user_id = $1
	AND DATE(r.rewarded_at) = CURRENT_DATE
	GROUP BY s.symbol
	`

	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := make(map[string]string)
	for rows.Next() {
		var symbol string
		var quantity string
		err := rows.Scan(&symbol, &quantity)
		if err != nil {
			return nil, err
		}
		stats[symbol] = quantity
	}

	return stats, nil
}

func (r *RewardRepository) GetPortfolio(userID string) ([]models.StockHolding, error) {

	query := `
	SELECT
		s.symbol,
		SUM(r.quantity) as total_quantity
	FROM reward_events r
	JOIN stocks s ON r.stock_id = s.id
	WHERE r.user_id = $1
	GROUP BY s.symbol
	`

	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var holdings []models.StockHolding
	for rows.Next() {
		var holding models.StockHolding
		err := rows.Scan(&holding.Symbol, &holding.Quantity)
		if err != nil {
			return nil, err
		}
		holdings = append(holdings, holding)
	}

	return holdings, nil
}

func (r *RewardRepository) GetHistoricalPortfolio(userID string) ([]models.StockHolding, error) {

	query := `
	SELECT
		s.symbol,
		SUM(r.quantity) as total_quantity
	FROM reward_events r
	JOIN stocks s ON r.stock_id = s.id
	WHERE r.user_id = $1
	AND DATE(r.rewarded_at) < CURRENT_DATE
	GROUP BY s.symbol
	`

	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var holdings []models.StockHolding
	for rows.Next() {
		var holding models.StockHolding
		err := rows.Scan(&holding.Symbol, &holding.Quantity)
		if err != nil {
			return nil, err
		}
		holdings = append(holdings, holding)
	}

	return holdings, nil
}
