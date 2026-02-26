package service

import (
	"math"
	"sort"

	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/domain"
	"github.com/luxarts/challenge-dispute-intelligence-engine/internal/repository"
)

type ReasonCodeStat struct {
	ReasonCode  domain.ReasonCode `json:"reason_code"`
	Count       int               `json:"count"`
	Percentage  float64           `json:"percentage"`
	TotalAmount float64           `json:"total_amount_usd"`
}

type CategoryStat struct {
	Category    domain.Category `json:"category"`
	Count       int             `json:"count"`
	TotalAmount float64         `json:"total_amount_usd"`
}

type CountryStat struct {
	Country     domain.Country `json:"country"`
	Count       int            `json:"count"`
	Rate        float64        `json:"dispute_rate_percent"`
	TotalAmount float64        `json:"total_amount_usd"`
}

type TimePatternBucket struct {
	DaysAfterPurchase int     `json:"days_after_purchase"`
	Count             int     `json:"count"`
	Percentage        float64 `json:"percentage"`
}

type AnalysisResult struct {
	TotalChargebacks      int                  `json:"total_chargebacks"`
	TotalAmountAtRisk     float64              `json:"total_amount_at_risk_usd"`
	AverageWinnability    float64              `json:"average_winnability_score"`
	ReasonCodeStats       []ReasonCodeStat     `json:"reason_code_distribution"`
	CategoryStats         []CategoryStat       `json:"top_categories"`
	CountryStats          []CountryStat        `json:"country_stats"`
	TimePatterns          []TimePatternBucket  `json:"time_patterns"`
}

type AnalysisService interface {
	GetAnalysis() (*AnalysisResult, error)
}

type analysisService struct {
	chargebackRepo  repository.ChargebackRepository
	transactionRepo repository.TransactionRepository
	scoring         ScoringService
}

func NewAnalysisService(
	cbRepo repository.ChargebackRepository,
	txRepo repository.TransactionRepository,
	scoring ScoringService,
) AnalysisService {
	return &analysisService{
		chargebackRepo:  cbRepo,
		transactionRepo: txRepo,
		scoring:         scoring,
	}
}

func (s *analysisService) GetAnalysis() (*AnalysisResult, error) {
	chargebacks, err := s.chargebackRepo.GetAll()
	if err != nil {
		return nil, err
	}

	transactions, err := s.transactionRepo.GetAll()
	if err != nil {
		return nil, err
	}

	// Index transactions by country for dispute rate calculation
	txByCountry := make(map[domain.Country]int)
	for _, tx := range transactions {
		txByCountry[tx.Country]++
	}

	total := len(chargebacks)
	if total == 0 {
		return &AnalysisResult{}, nil
	}

	rcCounts := make(map[domain.ReasonCode]int)
	rcAmounts := make(map[domain.ReasonCode]float64)
	catCounts := make(map[domain.Category]int)
	catAmounts := make(map[domain.Category]float64)
	countryCounts := make(map[domain.Country]int)
	countryAmounts := make(map[domain.Country]float64)
	timeBuckets := make(map[int]int) // key = days bucket (0-10, 11-20, 21-30, 31-45, 46-60, 60+)

	var totalAmount, totalWinnability float64

	for _, cb := range chargebacks {
		tx, _ := s.transactionRepo.GetByID(cb.TransactionID)
		cb.Transaction = tx

		winnability := s.scoring.CalculateWinnability(cb)
		totalWinnability += winnability

		rcCounts[cb.ReasonCode]++

		var amount float64
		if tx != nil {
			amount = tx.Amount
			catCounts[tx.Category]++
			catAmounts[tx.Category] += amount
			countryCounts[tx.Country]++
			countryAmounts[tx.Country] += amount

			// Days between purchase and dispute
			days := int(cb.DisputeDate.Sub(tx.Timestamp).Hours() / 24)
			bucket := daysBucket(days)
			timeBuckets[bucket]++
		}
		rcAmounts[cb.ReasonCode] += amount
		totalAmount += amount
	}

	// Build reason code stats
	rcStats := make([]ReasonCodeStat, 0, len(rcCounts))
	for rc, count := range rcCounts {
		rcStats = append(rcStats, ReasonCodeStat{
			ReasonCode:  rc,
			Count:       count,
			Percentage:  math.Round(float64(count)/float64(total)*100*100) / 100,
			TotalAmount: math.Round(rcAmounts[rc]*100) / 100,
		})
	}
	sort.Slice(rcStats, func(i, j int) bool { return rcStats[i].Count > rcStats[j].Count })

	// Build category stats
	catStats := make([]CategoryStat, 0, len(catCounts))
	for cat, count := range catCounts {
		catStats = append(catStats, CategoryStat{
			Category:    cat,
			Count:       count,
			TotalAmount: math.Round(catAmounts[cat]*100) / 100,
		})
	}
	sort.Slice(catStats, func(i, j int) bool { return catStats[i].Count > catStats[j].Count })

	// Build country stats
	countryStats := make([]CountryStat, 0, len(countryCounts))
	for country, count := range countryCounts {
		rate := 0.0
		if txByCountry[country] > 0 {
			rate = math.Round(float64(count)/float64(txByCountry[country])*100*100) / 100
		}
		countryStats = append(countryStats, CountryStat{
			Country:     country,
			Count:       count,
			Rate:        rate,
			TotalAmount: math.Round(countryAmounts[country]*100) / 100,
		})
	}
	sort.Slice(countryStats, func(i, j int) bool { return countryStats[i].Count > countryStats[j].Count })

	// Build time pattern buckets
	bucketLabels := []int{10, 20, 30, 45, 60, 90}
	timePatterns := make([]TimePatternBucket, 0, len(bucketLabels))
	for _, b := range bucketLabels {
		count := timeBuckets[b]
		timePatterns = append(timePatterns, TimePatternBucket{
			DaysAfterPurchase: b,
			Count:             count,
			Percentage:        math.Round(float64(count)/float64(total)*100*100) / 100,
		})
	}

	return &AnalysisResult{
		TotalChargebacks:   total,
		TotalAmountAtRisk:  math.Round(totalAmount*100) / 100,
		AverageWinnability: math.Round(totalWinnability/float64(total)*100) / 100,
		ReasonCodeStats:    rcStats,
		CategoryStats:      catStats,
		CountryStats:       countryStats,
		TimePatterns:       timePatterns,
	}, nil
}

// daysBucket groups days-after-purchase into labeled buckets: 0-10, 11-20, 21-30, 31-45, 46-60, 60+
func daysBucket(days int) int {
	switch {
	case days <= 10:
		return 10
	case days <= 20:
		return 20
	case days <= 30:
		return 30
	case days <= 45:
		return 45
	case days <= 60:
		return 60
	default:
		return 90
	}
}

