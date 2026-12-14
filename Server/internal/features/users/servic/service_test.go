package users_service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ilez0660/Golangclicker/Server/internal/core/domain"
)

type usersRepositoryMock struct {
	user       domain.User
	createErr  error
	getIDErr   error
	getEmailErr error
	createCalls int
	getIDCalls int
	getEmailCalls int
	gotUser domain.User
	gotUserID int
	gotEmail string
}

func (m *usersRepositoryMock) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	m.createCalls++
	m.gotUser = user
	return m.user, m.createErr
}

func (m *usersRepositoryMock) GetUserByID(ctx context.Context, userID int) (domain.User, error) {
	m.getIDCalls++
	m.gotUserID = userID
	return m.user, m.getIDErr
}

func (m *usersRepositoryMock) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	m.getEmailCalls++
	m.gotEmail = email
	return m.user, m.getEmailErr
}

type sessionRepositoryMock struct {
	userID int
	getErr error
	setErr error
	deleteErr error
	setResults []bool
	getCalls int
	setCalls int
	deleteCalls int
	gotSession string
	gotUserID int
	gotTTL time.Duration
}

func (m *sessionRepositoryMock) GetUserBySession(ctx context.Context, session string) (int, error) {
	m.getCalls++
	m.gotSession = session
	return m.userID, m.getErr
}

func (m *sessionRepositoryMock) SetUserSession(ctx context.Context, session string, userID int, ttl time.Duration) (bool, error) {
	m.setCalls++
	m.gotSession = session
	m.gotUserID = userID
	m.gotTTL = ttl
	if m.setErr != nil {
		return false, m.setErr
	}
	index := m.setCalls - 1
	if index < len(m.setResults) {
		return m.setResults[index], nil
	}
	return true, nil
}

func (m *sessionRepositoryMock) DeleteUserSession(ctx context.Context, session string) error {
	m.deleteCalls++
	m.gotSession = session
	return m.deleteErr
}

func validUser() domain.User {
	email := "test@example.com"
	return domain.User{
		FullName: "Test User",
		Email: &email,
	}
}

func TestUsersService_CreateUser(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		wantUser := domain.User{ID: 7, FullName: "Test User"}
		usersRepository := &usersRepositoryMock{user: wantUser}
		sessionRepository := &sessionRepositoryMock{setResults: []bool{true}}
		ttl := 12 * time.Hour
		service := NewUsersService(usersRepository, sessionRepository, ttl)

		user, session, err := service.CreateUser(context.Background(), validUser())
		if err != nil {
			t.Fatalf("CreateUser() error = %v", err)
		}
		if user.ID != wantUser.ID {
			t.Errorf("user.ID = %d, want %d", user.ID, wantUser.ID)
		}
		if session == "" {
			t.Error("CreateUser() session is empty")
		}
		if usersRepository.createCalls != 1 {
			t.Errorf("CreateUser() repository calls = %d, want 1", usersRepository.createCalls)
		}
		if sessionRepository.setCalls != 1 {
			t.Errorf("SetUserSession() calls = %d, want 1", sessionRepository.setCalls)
		}
		if sessionRepository.gotUserID != wantUser.ID {
			t.Errorf("session userID = %d, want %d", sessionRepository.gotUserID, wantUser.ID)
		}
		if sessionRepository.gotTTL != ttl {
			t.Errorf("session TTL = %v, want %v", sessionRepository.gotTTL, ttl)
		}
	})

	t.Run("invalid user", func(t *testing.T) {
		usersRepository := &usersRepositoryMock{}
		sessionRepository := &sessionRepositoryMock{}
		service := NewUsersService(usersRepository, sessionRepository, time.Hour)

		_, _, err := service.CreateUser(context.Background(), domain.User{})
		if err == nil {
			t.Fatal("CreateUser() error = nil, want validation error")
		}
		if usersRepository.createCalls != 0 {
			t.Errorf("CreateUser() repository calls = %d, want 0", usersRepository.createCalls)
		}
		if sessionRepository.setCalls != 0 {
			t.Errorf("SetUserSession() calls = %d, want 0", sessionRepository.setCalls)
		}
	})

	t.Run("repository error", func(t *testing.T) {
		repositoryErr := errors.New("database unavailable")
		usersRepository := &usersRepositoryMock{createErr: repositoryErr}
		sessionRepository := &sessionRepositoryMock{}
		service := NewUsersService(usersRepository, sessionRepository, time.Hour)

		_, _, err := service.CreateUser(context.Background(), validUser())
		if !errors.Is(err, repositoryErr) {
			t.Errorf("CreateUser() error = %v, want wrapped error %v", err, repositoryErr)
		}
		if sessionRepository.setCalls != 0 {
			t.Errorf("SetUserSession() calls = %d, want 0", sessionRepository.setCalls)
		}
	})

	t.Run("session collision then success", func(t *testing.T) {
		usersRepository := &usersRepositoryMock{user: domain.User{ID: 9}}
		sessionRepository := &sessionRepositoryMock{setResults: []bool{false, true}}
		service := NewUsersService(usersRepository, sessionRepository, time.Hour)

		_, session, err := service.CreateUser(context.Background(), validUser())
		if err != nil {
			t.Fatalf("CreateUser() error = %v", err)
		}
		if session == "" {
			t.Error("CreateUser() session is empty")
		}
		if sessionRepository.setCalls != 2 {
			t.Errorf("SetUserSession() calls = %d, want 2", sessionRepository.setCalls)
		}
	})

	t.Run("session repository error", func(t *testing.T) {
		sessionErr := errors.New("redis unavailable")
		usersRepository := &usersRepositoryMock{user: domain.User{ID: 9}}
		sessionRepository := &sessionRepositoryMock{setErr: sessionErr}
		service := NewUsersService(usersRepository, sessionRepository, time.Hour)

		_, _, err := service.CreateUser(context.Background(), validUser())
		if !errors.Is(err, sessionErr) {
			t.Errorf("CreateUser() error = %v, want wrapped error %v", err, sessionErr)
		}
	})
}

func TestUsersService_Login(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		wantUser := domain.User{ID: 15}
		usersRepository := &usersRepositoryMock{user: wantUser}
		sessionRepository := &sessionRepositoryMock{}
		ttl := 30 * time.Minute
		service := NewUsersService(usersRepository, sessionRepository, ttl)

		user, session, err := service.Login(context.Background(), "test@example.com")
		if err != nil {
			t.Fatalf("Login() error = %v", err)
		}
		if user.ID != wantUser.ID {
			t.Errorf("user.ID = %d, want %d", user.ID, wantUser.ID)
		}
		if session == "" {
			t.Error("Login() session is empty")
		}
		if usersRepository.gotEmail != "test@example.com" {
			t.Errorf("GetUserByEmail() email = %q, want %q", usersRepository.gotEmail, "test@example.com")
		}
		if sessionRepository.setCalls != 1 {
			t.Errorf("SetUserSession() calls = %d, want 1", sessionRepository.setCalls)
		}
		if sessionRepository.gotTTL != ttl {
			t.Errorf("session TTL = %v, want %v", sessionRepository.gotTTL, ttl)
		}
	})

	t.Run("user repository error", func(t *testing.T) {
		repositoryErr := errors.New("user not found")
		usersRepository := &usersRepositoryMock{getEmailErr: repositoryErr}
		sessionRepository := &sessionRepositoryMock{}
		service := NewUsersService(usersRepository, sessionRepository, time.Hour)

		_, _, err := service.Login(context.Background(), "test@example.com")
		if !errors.Is(err, repositoryErr) {
			t.Errorf("Login() error = %v, want wrapped error %v", err, repositoryErr)
		}
		if sessionRepository.setCalls != 0 {
			t.Errorf("SetUserSession() calls = %d, want 0", sessionRepository.setCalls)
		}
	})

	t.Run("session repository error", func(t *testing.T) {
		sessionErr := errors.New("redis unavailable")
		usersRepository := &usersRepositoryMock{user: domain.User{ID: 15}}
		sessionRepository := &sessionRepositoryMock{setErr: sessionErr}
		service := NewUsersService(usersRepository, sessionRepository, time.Hour)

		_, _, err := service.Login(context.Background(), "test@example.com")
		if !errors.Is(err, sessionErr) {
			t.Errorf("Login() error = %v, want wrapped error %v", err, sessionErr)
		}
	})
}
