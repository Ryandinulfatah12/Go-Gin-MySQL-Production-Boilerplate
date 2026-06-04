package user

import (
	"context"
	stderrors "errors"
	"testing"

	appErrors "boilerplate-gin-mysql/pkg/errors"
	"boilerplate-gin-mysql/pkg/pagination"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type fakeRepository struct {
	users       map[uint64]*User
	usersByMail map[string]*User
	createErr   error
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{
		users:       make(map[uint64]*User),
		usersByMail: make(map[string]*User),
	}
}

func (r *fakeRepository) Create(_ context.Context, user *User) error {
	if r.createErr != nil {
		return r.createErr
	}
	user.ID = uint64(len(r.users) + 1)
	r.users[user.ID] = user
	r.usersByMail[user.Email] = user
	return nil
}

func (r *fakeRepository) FindByID(_ context.Context, id uint64) (*User, error) {
	user, ok := r.users[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return user, nil
}

func (r *fakeRepository) FindByEmail(_ context.Context, email string) (*User, error) {
	user, ok := r.usersByMail[email]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return user, nil
}

func (r *fakeRepository) List(_ context.Context, params pagination.Params) ([]User, int64, error) {
	users := make([]User, 0, len(r.users))
	for _, user := range r.users {
		users = append(users, *user)
	}
	return users, int64(len(users)), nil
}

func (r *fakeRepository) Update(_ context.Context, user *User, fields map[string]any) error {
	if name, ok := fields["name"].(string); ok {
		user.Name = name
	}
	if status, ok := fields["status"].(string); ok {
		user.Status = status
	}
	return nil
}

func (r *fakeRepository) Delete(_ context.Context, id uint64) error {
	delete(r.users, id)
	return nil
}

func TestServiceCreateHashesPassword(t *testing.T) {
	repo := newFakeRepository()
	service := NewService(repo, ServiceConfig{JWTSecret: "test-secret", JWTExpiresMinutes: 60})

	result, err := service.Create(context.Background(), CreateUserRequest{
		Name:     "Admin",
		Email:    "admin@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	if result.ID == 0 {
		t.Fatal("expected created user id")
	}

	record := repo.users[result.ID]
	if record.PasswordHash == "password123" {
		t.Fatal("expected password hash, got plaintext password")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(record.PasswordHash), []byte("password123")); err != nil {
		t.Fatalf("expected valid bcrypt hash: %v", err)
	}
}

func TestServiceLoginRejectsInvalidCredentials(t *testing.T) {
	repo := newFakeRepository()
	hash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	repo.users[1] = &User{
		ID:           1,
		UUID:         "00000000-0000-0000-0000-000000000001",
		Name:         "Admin",
		Email:        "admin@example.com",
		PasswordHash: string(hash),
		Status:       StatusActive,
	}
	repo.usersByMail["admin@example.com"] = repo.users[1]

	service := NewService(repo, ServiceConfig{JWTSecret: "test-secret", JWTExpiresMinutes: 60})
	_, err = service.Login(context.Background(), LoginRequest{
		Email:    "admin@example.com",
		Password: "wrong-password",
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !appErrors.Is(err, appErrors.Unauthorized) {
		t.Fatalf("expected unauthorized error, got %v", err)
	}
}

func TestServiceGetMapsNotFound(t *testing.T) {
	repo := newFakeRepository()
	service := NewService(repo, ServiceConfig{JWTSecret: "test-secret", JWTExpiresMinutes: 60})

	_, err := service.Get(context.Background(), 100)
	if err == nil {
		t.Fatal("expected error")
	}
	if !appErrors.Is(err, appErrors.NotFound) {
		t.Fatalf("expected not found error, got %v", err)
	}
}

func TestServiceUpdateNoFieldsReturnsExistingUser(t *testing.T) {
	repo := newFakeRepository()
	repo.users[1] = &User{
		ID:     1,
		UUID:   "00000000-0000-0000-0000-000000000001",
		Name:   "Admin",
		Email:  "admin@example.com",
		Status: StatusActive,
	}
	service := NewService(repo, ServiceConfig{JWTSecret: "test-secret", JWTExpiresMinutes: 60})

	result, err := service.Update(context.Background(), 1, UpdateUserRequest{})
	if err != nil {
		t.Fatalf("update user: %v", err)
	}
	if result.Name != "Admin" {
		t.Fatalf("expected existing user name, got %q", result.Name)
	}
}

func TestServiceCreateMapsRepositoryError(t *testing.T) {
	repo := newFakeRepository()
	repo.createErr = stderrors.New("database down")
	service := NewService(repo, ServiceConfig{JWTSecret: "test-secret", JWTExpiresMinutes: 60})

	_, err := service.Create(context.Background(), CreateUserRequest{
		Name:     "Admin",
		Email:    "admin@example.com",
		Password: "password123",
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !appErrors.Is(err, appErrors.InternalError) {
		t.Fatalf("expected internal error, got %v", err)
	}
}
