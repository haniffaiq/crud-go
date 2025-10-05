package user

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	sqlc "github.com/haniffaiq/go-crud-starter/internal/db/sqlc"
	"github.com/jackc/pgx/v5/pgtype"
)

type Service struct {
	q          *sqlc.Queries
	jwtSecret  []byte
	jwtExpires time.Duration
}

func NewService(q *sqlc.Queries, secret []byte, exp time.Duration) *Service {
	return &Service{q: q, jwtSecret: secret, jwtExpires: exp}
}

func hashPassword(pw string) (string, error) {
	bs, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	return string(bs), err
}
func checkPassword(hash, pw string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw))
}

func (s *Service) Register(ctx context.Context, email, password, name, role string) (sqlc.User, error) {
	h, err := hashPassword(password)
	if err != nil {
		return sqlc.User{}, err
	}

	// Default role kalau kosong / whitespace
	role = strings.TrimSpace(role)
	if role == "" {
		role = "user"
	}

	return s.q.CreateUser(ctx, sqlc.CreateUserParams{
		Email:    email,
		Password: h,
		Name:     name,
		Role:     role,
	})
}

func (s *Service) Login(ctx context.Context, email, password string) (string, sqlc.User, error) {
	u, err := s.q.GetUserByEmail(ctx, email)
	if err != nil {
		return "", sqlc.User{}, err
	}
	if !u.IsActive {
		return "", sqlc.User{}, errors.New("user inactive")
	}
	if err := checkPassword(u.Password, password); err != nil {
		return "", sqlc.User{}, errors.New("invalid credentials")
	}
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":   u.ID.Bytes,
		"email": u.Email,
		"role":  u.Role,
		"iat":   now.Unix(),
		"exp":   now.Add(s.jwtExpires).Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	ss, err := tok.SignedString(s.jwtSecret)
	return ss, u, err
}

func (s *Service) Get(ctx context.Context, id pgtype.UUID) (sqlc.User, error) {
	return s.q.GetUser(ctx, id)
}

func (s *Service) List(ctx context.Context, role string, isActive *bool, limit, offset int32) ([]sqlc.User, error) {
	// Tanpa filter -> query simple
	if strings.TrimSpace(role) == "" && isActive == nil {
		return s.q.ListUsersAll(ctx, sqlc.ListUsersAllParams{
			Limit:  limit,
			Offset: offset,
		})
	}

	// Dengan filter -> pakai pointer sesuai narg()
	var rolePtr *string
	if r := strings.ToLower(strings.TrimSpace(role)); r != "" {
		rolePtr = &r
	}
	return s.q.ListUsersFiltered(ctx, sqlc.ListUsersFilteredParams{
		Role:     rolePtr,
		IsActive: isActive, // *bool (nullable)
		Limit:    limit,
		Offset:   offset,
	})
}

func (s *Service) Update(ctx context.Context, id pgtype.UUID, email, name, role string, isActive *bool) (sqlc.User, error) {
	return s.q.UpdateUser(ctx, sqlc.UpdateUserParams{
		ID:       id,
		Email:    email,
		Name:     name,
		Role:     role,
		IsActive: isActive, // *bool (nullable)
	})
}

func (s *Service) Delete(ctx context.Context, id pgtype.UUID) (sqlc.User, error) {
	return s.q.DeleteUser(ctx, id)
}
