package service

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/nitishbhosle/stocky-assignment/internal/models"
	"github.com/nitishbhosle/stocky-assignment/internal/repository"
)

var ErrInvalidUserID = errors.New("userId should be a valid uuid")
var ErrUserNotFound = errors.New("user not found")
var ErrStockNotFound = errors.New("stock not found")
var ErrInvalidQuantity = errors.New("quantity must be greater than zero")
var ErrInvalidRewardTime = errors.New("rewardedAt should look like 2026-07-02T12:00:00Z")

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type RewardService struct {
	Repo         *repository.RewardRepository
	PriceService *PriceService
}

func NewRewardService(repo *repository.RewardRepository, priceService *PriceService) *RewardService {
	return &RewardService{
		Repo:         repo,
		PriceService: priceService,
	}
}

func (s *RewardService) CreateReward(req models.RewardRequest) error {

	req.UserID = strings.TrimSpace(req.UserID)
	req.Stock = strings.ToUpper(strings.TrimSpace(req.Stock))
	req.Quantity = strings.TrimSpace(req.Quantity)
	req.RewardedAt = strings.TrimSpace(req.RewardedAt)

	err := s.checkUser(req.UserID)

	if err != nil {
		return err
	}

	qty, err := strconv.ParseFloat(req.Quantity, 64)
	if err != nil || qty <= 0 {
		return ErrInvalidQuantity
	}

	_, err = time.Parse(time.RFC3339, req.RewardedAt)
	if err != nil {
		return ErrInvalidRewardTime
	}

	err = s.Repo.CreateReward(req)
	if errors.Is(err, repository.ErrStockNotFound) {
		return ErrStockNotFound
	}

	return err
}

func (s *RewardService) GetTodayRewards(userID string) ([]models.TodayReward, error) {

	userID = strings.TrimSpace(userID)

	err := s.checkUser(userID)

	if err != nil {
		return nil, err
	}

	return s.Repo.GetTodayRewards(userID)
}

func (s *RewardService) GetHistoricalINR(userID string) (models.HistoricalINRResponse, error) {

	userID = strings.TrimSpace(userID)

	err := s.checkUser(userID)
	if err != nil {
		return models.HistoricalINRResponse{}, err
	}

	holdings, err := s.Repo.GetHistoricalPortfolio(userID)
	if err != nil {
		return models.HistoricalINRResponse{}, err
	}

	var totalINR float64 = 0

	for _, holding := range holdings {
		qty, _ := strconv.ParseFloat(holding.Quantity, 64)
		price, _ := s.PriceService.GetCurrentPrice(holding.Symbol)
		totalINR += qty * price
	}

	res := models.HistoricalINRResponse{
		Date:          time.Now().AddDate(0, 0, -1).Format("2006-01-02"),
		TotalINRValue: fmt.Sprintf("%.4f", totalINR),
	}

	return res, nil
}

func (s *RewardService) GetStats(userID string) (models.StatsResponse, error) {

	userID = strings.TrimSpace(userID)

	err := s.checkUser(userID)
	if err != nil {
		return models.StatsResponse{}, err
	}

	todayStats, err := s.Repo.GetTodayStats(userID)
	if err != nil {
		return models.StatsResponse{}, err
	}

	holdings, err := s.Repo.GetPortfolio(userID)
	if err != nil {
		return models.StatsResponse{}, err
	}

	var portfolioVal float64 = 0

	for _, holding := range holdings {
		qty, _ := strconv.ParseFloat(holding.Quantity, 64)
		price, _ := s.PriceService.GetCurrentPrice(holding.Symbol)
		portfolioVal += qty * price
	}

	res := models.StatsResponse{
		TotalSharesToday: todayStats,
		PortfolioValue:   fmt.Sprintf("%.4f", portfolioVal),
	}

	return res, nil
}

func (s *RewardService) GetPortfolio(userID string) ([]models.StockHolding, error) {

	userID = strings.TrimSpace(userID)

	err := s.checkUser(userID)
	if err != nil {
		return nil, err
	}

	holdings, err := s.Repo.GetPortfolio(userID)
	if err != nil {
		return nil, err
	}

	for i, holding := range holdings {
		qty, _ := strconv.ParseFloat(holding.Quantity, 64)
		price, _ := s.PriceService.GetCurrentPrice(holding.Symbol)
		holdings[i].INRValue = fmt.Sprintf("%.4f", qty*price)
	}

	return holdings, nil
}

func (s *RewardService) checkUser(userID string) error {

	if !uuidPattern.MatchString(userID) {
		return ErrInvalidUserID
	}

	err := s.Repo.CheckUser(userID)
	if errors.Is(err, repository.ErrUserNotFound) {
		return ErrUserNotFound
	}

	return err
}
