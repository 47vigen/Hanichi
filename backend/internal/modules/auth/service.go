// Package auth handles accounts and cookie sessions.
package auth

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
)

var (
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidEmail       = errors.New("invalid email")
	ErrNoSession          = errors.New("no session")
)

type User struct {
	ID        uuid.UUID
	Email     string
	Name      string
	CreatedAt time.Time
	// OnboardedAt is nil until the learner profile is first saved.
	OnboardedAt *time.Time
	AvatarKey   *string
}

type Service struct {
	q   *sqlc.Queries
	ttl time.Duration
	// dummyHash keeps login timing similar for unknown emails.
	dummyHash string
}

func NewService(q *sqlc.Queries, ttl time.Duration) (*Service, error) {
	h, err := hashPassword("timing-equaliser")
	if err != nil {
		return nil, err
	}
	return &Service{q: q, ttl: ttl, dummyHash: h}, nil
}

func normalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return "", ErrInvalidEmail
	}
	return email, nil
}

// Register creates the account and returns a new session token.
func (s *Service) Register(ctx context.Context, email, name, password string) (User, string, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return User{}, "", err
	}
	hash, err := hashPassword(password)
	if err != nil {
		return User{}, "", err
	}
	row, err := s.q.CreateUser(ctx, sqlc.CreateUserParams{
		Email:        email,
		Name:         strings.TrimSpace(name),
		PasswordHash: hash,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return User{}, "", ErrEmailTaken
		}
		return User{}, "", err
	}
	u := User{ID: row.ID, Email: row.Email, Name: row.Name, CreatedAt: row.CreatedAt, OnboardedAt: row.OnboardedAt}
	token, err := s.startSession(ctx, u.ID)
	return u, token, err
}

// Login verifies credentials and returns a new session token.
func (s *Service) Login(ctx context.Context, email, password string) (User, string, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return User{}, "", ErrInvalidCredentials
	}
	row, err := s.q.GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		_, _ = verifyPassword(password, s.dummyHash)
		return User{}, "", ErrInvalidCredentials
	}
	if err != nil {
		return User{}, "", err
	}
	ok, err := verifyPassword(password, row.PasswordHash)
	if err != nil {
		return User{}, "", err
	}
	if !ok {
		return User{}, "", ErrInvalidCredentials
	}
	u := User{ID: row.ID, Email: row.Email, Name: row.Name, CreatedAt: row.CreatedAt, OnboardedAt: row.OnboardedAt, AvatarKey: nullableAvatar(row.AvatarKey)}
	token, err := s.startSession(ctx, u.ID)
	return u, token, err
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.q.DeleteSession(ctx, hashToken(token))
}

func (s *Service) UserByToken(ctx context.Context, token string) (User, error) {
	row, err := s.q.GetSessionUser(ctx, hashToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNoSession
	}
	if err != nil {
		return User{}, err
	}
	return User{ID: row.ID, Email: row.Email, Name: row.Name, CreatedAt: row.CreatedAt, OnboardedAt: row.OnboardedAt, AvatarKey: nullableAvatar(row.AvatarKey)}, nil
}

func (s *Service) DeleteExpiredSessions(ctx context.Context) error {
	return s.q.DeleteExpiredSessions(ctx)
}

func (s *Service) startSession(ctx context.Context, userID uuid.UUID) (string, error) {
	raw, hash, err := newToken()
	if err != nil {
		return "", err
	}
	err = s.q.CreateSession(ctx, sqlc.CreateSessionParams{
		TokenHash: hash,
		UserID:    userID,
		ExpiresAt: time.Now().Add(s.ttl),
	})
	return raw, err
}

func nullableAvatar(key pgtype.Text) *string {
	if !key.Valid {
		return nil
	}
	return &key.String
}
