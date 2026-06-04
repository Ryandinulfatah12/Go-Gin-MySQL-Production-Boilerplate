package user

import (
	"context"
	stderrors "errors"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	appErrors "boilerplate-gin-mysql/pkg/errors"
	"boilerplate-gin-mysql/pkg/pagination"
)

type ServiceConfig struct {
	JWTSecret         string
	JWTExpiresMinutes int
}

type Service struct {
	repo Repository
	cfg  ServiceConfig
}

func NewService(repo Repository, cfg ServiceConfig) *Service {
	return &Service{repo: repo, cfg: cfg}
}

func (s *Service) Create(ctx context.Context, req CreateUserRequest) (UserResponse, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return UserResponse{}, appErrors.NewInternal("failed to hash password", err)
	}

	record := User{
		UUID:         uuid.NewString(),
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(hash),
		Status:       StatusActive,
	}
	if err := s.repo.Create(ctx, &record); err != nil {
		if isDuplicateKey(err) {
			return UserResponse{}, appErrors.NewConflict("email already exists", err)
		}
		return UserResponse{}, appErrors.NewInternal("failed to create user", err)
	}

	return toResponse(record), nil
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (LoginResponse, error) {
	record, err := s.repo.FindByEmail(ctx, req.Email)
	if err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return LoginResponse{}, appErrors.NewUnauthorized("invalid credentials")
		}
		return LoginResponse{}, appErrors.NewInternal("failed to authenticate user", err)
	}

	if record.Status != StatusActive {
		return LoginResponse{}, appErrors.NewForbidden("user is inactive")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(record.PasswordHash), []byte(req.Password)); err != nil {
		return LoginResponse{}, appErrors.NewUnauthorized("invalid credentials")
	}

	expiresAt := time.Now().UTC().Add(time.Duration(s.cfg.JWTExpiresMinutes) * time.Minute)
	token, err := s.signToken(*record, expiresAt)
	if err != nil {
		return LoginResponse{}, appErrors.NewInternal("failed to sign token", err)
	}

	return LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      toResponse(*record),
	}, nil
}

func (s *Service) Get(ctx context.Context, id uint64) (UserResponse, error) {
	record, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return UserResponse{}, appErrors.NewNotFound("user not found")
		}
		return UserResponse{}, appErrors.NewInternal("failed to get user", err)
	}

	return toResponse(*record), nil
}

func (s *Service) List(ctx context.Context, params pagination.Params) ([]UserResponse, pagination.Meta, error) {
	records, total, err := s.repo.List(ctx, params)
	if err != nil {
		return nil, pagination.Meta{}, appErrors.NewInternal("failed to list users", err)
	}

	users := make([]UserResponse, 0, len(records))
	for _, record := range records {
		users = append(users, toResponse(record))
	}

	return users, pagination.NewMeta(params, total), nil
}

func (s *Service) Update(ctx context.Context, id uint64, req UpdateUserRequest) (UserResponse, error) {
	record, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return UserResponse{}, appErrors.NewNotFound("user not found")
		}
		return UserResponse{}, appErrors.NewInternal("failed to get user", err)
	}

	fields := make(map[string]any)
	if req.Name != nil {
		fields["name"] = *req.Name
		record.Name = *req.Name
	}
	if req.Status != nil {
		fields["status"] = *req.Status
		record.Status = *req.Status
	}
	if len(fields) == 0 {
		return toResponse(*record), nil
	}

	if err := s.repo.Update(ctx, record, fields); err != nil {
		return UserResponse{}, appErrors.NewInternal("failed to update user", err)
	}

	return toResponse(*record), nil
}

func (s *Service) Delete(ctx context.Context, id uint64) error {
	if _, err := s.repo.FindByID(ctx, id); err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return appErrors.NewNotFound("user not found")
		}
		return appErrors.NewInternal("failed to get user", err)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return appErrors.NewInternal("failed to delete user", err)
	}
	return nil
}

func (s *Service) signToken(record User, expiresAt time.Time) (string, error) {
	claims := jwt.MapClaims{
		"sub":   record.UUID,
		"uid":   record.ID,
		"email": record.Email,
		"iat":   time.Now().UTC().Unix(),
		"exp":   expiresAt.Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.JWTSecret))
}

func isDuplicateKey(err error) bool {
	var mysqlErr *mysqlDriver.MySQLError
	return stderrors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
