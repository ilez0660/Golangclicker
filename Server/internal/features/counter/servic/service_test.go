package counter_servic

import (
	"context"
	"errors"
	"testing"

	"github.com/ilez0660/Golangclicker/Server/internal/core/domain"
)

type counterRepositoryMock struct {
	counter   domain.Counter
	getErr    error
	setErr    error
	getCalls  int
	setCalls  int
	gotUserID int
	gotClick  int64
}

func (m *counterRepositoryMock) GetCounterByUserID(
	ctx context.Context,
	userID int,
) (domain.Counter, error) {
	m.getCalls++
	m.gotUserID = userID

	return m.counter, m.getErr
}

func (m *counterRepositoryMock) SetCounter(
	ctx context.Context,
	userID int,
	click int64,
) error {
	m.setCalls++
	m.gotUserID = userID
	m.gotClick = click

	return m.setErr
}

func TestCounterService_GetCounterByUserID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repository := &counterRepositoryMock{
			counter: domain.Counter{
				UserID: 10,
				Click:  25,
			},
		}
		service := NewCounterService(repository)

		counter, err := service.GetCounterByUserID(context.Background(), 10)
		if err != nil {
			t.Fatalf("GetCounterByUserID() error = %v", err)
		}

		if counter.UserID != 10 {
			t.Errorf("counter.UserID = %d, want %d", counter.UserID, 10)
		}
		if counter.Click != 25 {
			t.Errorf("counter.Click = %d, want %d", counter.Click, 25)
		}
		if repository.getCalls != 1 {
			t.Errorf("GetCounterByUserID() calls = %d, want %d", repository.getCalls, 1)
		}
		if repository.gotUserID != 10 {
			t.Errorf("repository userID = %d, want %d", repository.gotUserID, 10)
		}
	})

	t.Run("repository error", func(t *testing.T) {
		repositoryErr := errors.New("database is unavailable")
		repository := &counterRepositoryMock{
			getErr: repositoryErr,
		}
		service := NewCounterService(repository)

		_, err := service.GetCounterByUserID(context.Background(), 10)
		if err == nil {
			t.Fatal("GetCounterByUserID() error = nil, want error")
		}
		if !errors.Is(err, repositoryErr) {
			t.Errorf("GetCounterByUserID() error = %v, want wrapped error %v", err, repositoryErr)
		}
	})
}

func TestCounterService_SetCounter(t *testing.T) {
	tests := []struct {
		name       string
		userID     int
		click      int64
		repository *counterRepositoryMock
		wantErr    bool
		wantCalls  int
	}{
		{
			name:       "success",
			userID:     10,
			click:      25,
			repository: &counterRepositoryMock{},
			wantCalls:  1,
		},
		{
			name:       "negative click count",
			userID:     10,
			click:      -1,
			repository: &counterRepositoryMock{},
			wantErr:    true,
			wantCalls:  0,
		},
		{
			name:   "repository error",
			userID: 10,
			click:  25,
			repository: &counterRepositoryMock{
				setErr: errors.New("database is unavailable"),
			},
			wantErr:   true,
			wantCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewCounterService(tt.repository)

			err := service.SetCounter(context.Background(), tt.userID, tt.click)
			if (err != nil) != tt.wantErr {
				t.Fatalf("SetCounter() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.repository.setCalls != tt.wantCalls {
				t.Errorf("SetCounter() repository calls = %d, want %d", tt.repository.setCalls, tt.wantCalls)
			}

			if tt.wantCalls > 0 {
				if tt.repository.gotUserID != tt.userID {
					t.Errorf("repository userID = %d, want %d", tt.repository.gotUserID, tt.userID)
				}
				if tt.repository.gotClick != tt.click {
					t.Errorf("repository click = %d, want %d", tt.repository.gotClick, tt.click)
				}
			}
		})
	}
}
