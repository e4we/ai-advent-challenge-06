package stats

import (
	"fmt"
	"time"

	"ai-advent-challenge-06/internal/pricing"
)

// RequestStats содержит статистику одного запроса к API.
type RequestStats struct {
	Duration     time.Duration
	InputTokens  int64
	OutputTokens int64
	Cost         float64
	CostKnown    bool
}

// SessionStats аккумулирует статистику всей сессии.
type SessionStats struct {
	Requests      int
	TotalDuration time.Duration
	TotalInput    int64
	TotalOutput   int64
	TotalCost     float64
	CostKnown     bool
}

// NewRequestStats создаёт RequestStats с автоматическим расчётом стоимости.
func NewRequestStats(model string, duration time.Duration, inputTokens, outputTokens int64) *RequestStats {
	cost, known := pricing.CalculateCost(model, inputTokens, outputTokens)
	return &RequestStats{
		Duration:     duration,
		InputTokens:  inputTokens,
		OutputTokens: outputTokens,
		Cost:         cost,
		CostKnown:    known,
	}
}

// FormatRequest возвращает строку в формате:
// [ 1.23s | in 150 | out 420 | total 570 | $0.0082 ]
func (r *RequestStats) FormatRequest() string {
	total := r.InputTokens + r.OutputTokens
	if r.CostKnown {
		return fmt.Sprintf("[ %.2fs | in %d | out %d | total %d | $%.4f ]",
			r.Duration.Seconds(), r.InputTokens, r.OutputTokens, total, r.Cost)
	}
	return fmt.Sprintf("[ %.2fs | in %d | out %d | total %d | $? ]",
		r.Duration.Seconds(), r.InputTokens, r.OutputTokens, total)
}

// Add добавляет статистику запроса в сессионный аккумулятор.
func (s *SessionStats) Add(r *RequestStats) {
	s.Requests++
	s.TotalDuration += r.Duration
	s.TotalInput += r.InputTokens
	s.TotalOutput += r.OutputTokens
	if r.CostKnown {
		s.TotalCost += r.Cost
		s.CostKnown = true
	}
}

// FormatSession возвращает итоговую строку статистики сессии.
func (s *SessionStats) FormatSession() string {
	total := s.TotalInput + s.TotalOutput
	if s.CostKnown {
		return fmt.Sprintf(
			"Сессия: %d запросов | %.2fs | in %d | out %d | total %d | $%.4f",
			s.Requests, s.TotalDuration.Seconds(),
			s.TotalInput, s.TotalOutput, total, s.TotalCost,
		)
	}
	return fmt.Sprintf(
		"Сессия: %d запросов | %.2fs | in %d | out %d | total %d | $?",
		s.Requests, s.TotalDuration.Seconds(),
		s.TotalInput, s.TotalOutput, total,
	)
}
