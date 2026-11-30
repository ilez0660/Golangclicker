package counter_servic

import (
	"context"
	"fmt"

	"github.com/ilez0660/Golangclicker/Server/internal/core/domain"
)

type CounterService struct {
	counterRepository CounterRepository
}

func NewCounterService(counterRepository CounterRepository) *CounterService {
	return &CounterService{
		counterRepository: counterRepository,
	}
}

func (s *CounterService) GetCounterByUserID(
	ctx context.Context,
	userID int,
) (domain.Counter, error) {
	counter, err := s.counterRepository.GetCounterByUserID(ctx, userID)
	if err != nil {
		return domain.Counter{}, fmt.Errorf("get counter: %w", err)
	}

	return counter, nil
}

func (s *CounterService) SetCounter(ctx context.Context, userID int, click int64) error {
	if click < 0 {
		return fmt.Errorf("click count cannot be negative")
	}

	if err := s.counterRepository.SetCounter(ctx, userID, click); err != nil {
		return fmt.Errorf("set counter: %w", err)
	}

	return nil
}