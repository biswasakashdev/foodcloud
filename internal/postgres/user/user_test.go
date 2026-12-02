package user

import (
	"context"
	"errors"
	"testing"

	"github.com/biswasakashdev/foodcloud/internal/domain/model"
	"github.com/biswasakashdev/foodcloud/internal/domain/repository"
	"github.com/jackc/pgx/v5/pgxpool"

	cnfg "github.com/biswasakashdev/foodcloud/internal/config"
)

// testDBConfig holds the test database configuration
var testDBConfig = struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}{
	Host:     cnfg.GetEnvOrDefault("TEST_DB_HOST", "localhost"),
	Port:     cnfg.GetEnvOrDefault("TEST_DB_PORT", "5432"),
	User:     cnfg.GetEnvOrDefault("TEST_DB_USER", "test"),
	Password: cnfg.GetEnvOrDefault("TEST_DB_PASSWORD", "testpassword"),
	DBName:   cnfg.GetEnvOrDefault("TEST_DB_NAME", "swiftmart_accounts_test"),
}

func getTestDBConnString() string {
	return "postgres://" + testDBConfig.User + ":" + testDBConfig.Password + "@" +
		testDBConfig.Host + ":" + testDBConfig.Port + "/" + testDBConfig.DBName + "?sslmode=disable"
}

func setupTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	ctx := context.Background()
	db, err := pgxpool.New(ctx, getTestDBConnString())
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// Verify connection
	if err := db.Ping(ctx); err != nil {
		db.Close()
		t.Fatalf("Failed to ping test database: %v", err)
	}

	// Clean up users table before each test
	_, err = db.Exec(ctx, "DELETE FROM users")
	if err != nil {
		db.Close()
		t.Fatalf("Failed to clean up users table: %v", err)
	}

	return db
}

func TestPostgresUserRepository_CreateUser(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	t.Run("successful creation", func(t *testing.T) {
		user := &model.User{
			Email:          "test@example.com",
			FirstName:      "John",
			LastName:       "Doe",
			HashedPassword: "hashedpassword123",
			AccountLocked:  true,
			Avatar:         "avatar.png",
		}

		createdUser, err := repo.CreateUser(ctx, user)
		if err != nil {
			t.Fatalf("CreateUser returned error: %v", err)
		}

		if createdUser == nil {
			t.Fatal("CreateUser returned nil user")
		}

		if createdUser.ID == "" {
			t.Error("Created user should have an ID")
		}

		if createdUser.Email != user.Email {
			t.Errorf("Expected email %s, got %s", user.Email, createdUser.Email)
		}

		if createdUser.FirstName != user.FirstName {
			t.Errorf("Expected first name %s, got %s", user.FirstName, createdUser.FirstName)
		}

		if createdUser.LastName != user.LastName {
			t.Errorf("Expected last name %s, got %s", user.LastName, createdUser.LastName)
		}

		if createdUser.HashedPassword != user.HashedPassword {
			t.Errorf("Expected hashed password %s, got %s", user.HashedPassword, createdUser.HashedPassword)
		}

		if createdUser.AccountLocked != user.AccountLocked {
			t.Errorf("Expected account enabled %v, got %v", user.AccountLocked, createdUser.AccountLocked)
		}

		if createdUser.Avatar != user.Avatar {
			t.Errorf("Expected avatar %s, got %s", user.Avatar, createdUser.Avatar)
		}

		if createdUser.CreatedAt == "" {
			t.Error("Created user should have a CreatedAt timestamp")
		}
	})

	t.Run("creation with minimal fields", func(t *testing.T) {
		user := &model.User{
			Email:          "minimal@example.com",
			FirstName:      "Jane",
			LastName:       "Smith",
			HashedPassword: "hashedpassword456",
			AccountLocked:  false,
			Avatar:         "",
		}

		createdUser, err := repo.CreateUser(ctx, user)
		if err != nil {
			t.Fatalf("CreateUser returned error: %v", err)
		}

		if createdUser == nil {
			t.Fatal("CreateUser returned nil user")
		}

		if createdUser.Email != user.Email {
			t.Errorf("Expected email %s, got %s", user.Email, createdUser.Email)
		}

		if createdUser.AccountLocked != user.AccountLocked {
			t.Errorf("Expected account enabled %v, got %v", user.AccountLocked, createdUser.AccountLocked)
		}

		if createdUser.Avatar != "" {
			t.Errorf("Expected empty avatar, got %s", createdUser.Avatar)
		}
	})

	t.Run("duplicate email returns error", func(t *testing.T) {
		user := &model.User{
			Email:          "duplicate@example.com",
			FirstName:      "First",
			LastName:       "User",
			HashedPassword: "hashedpassword789",
			AccountLocked:  true,
			Avatar:         "",
		}

		// Create first user
		_, err := repo.CreateUser(ctx, user)
		if err != nil {
			t.Fatalf("First CreateUser returned error: %v", err)
		}

		// Try to create user with same email
		user2 := &model.User{
			Email:          "duplicate@example.com",
			FirstName:      "Second",
			LastName:       "User",
			HashedPassword: "differentpassword",
			AccountLocked:  true,
			Avatar:         "",
		}

		_, err = repo.CreateUser(ctx, user2)
		if err == nil {
			t.Error("Expected error for duplicate email, got nil")
		}
	})
}

func TestPostgresUserRepository_FindUserByEmail(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	t.Run("find existing user by email", func(t *testing.T) {
		// First create a user
		originalUser := &model.User{
			Email:          "findbyemail@example.com",
			FirstName:      "Alice",
			LastName:       "Johnson",
			HashedPassword: "hashedpassword111",
			AccountLocked:  true,
			Avatar:         "alice.png",
		}

		createdUser, err := repo.CreateUser(ctx, originalUser)
		if err != nil {
			t.Fatalf("CreateUser returned error: %v", err)
		}

		// Now find by email
		foundUser, err := repo.FindUserByEmail(ctx, originalUser.Email)
		if err != nil {
			t.Fatalf("FindUserByEmail returned error: %v", err)
		}

		if foundUser == nil {
			t.Fatal("FindUserByEmail returned nil user")
		}

		if foundUser.ID != createdUser.ID {
			t.Errorf("Expected ID %s, got %s", createdUser.ID, foundUser.ID)
		}

		if foundUser.Email != originalUser.Email {
			t.Errorf("Expected email %s, got %s", originalUser.Email, foundUser.Email)
		}

		if foundUser.FirstName != originalUser.FirstName {
			t.Errorf("Expected first name %s, got %s", originalUser.FirstName, foundUser.FirstName)
		}

		if foundUser.LastName != originalUser.LastName {
			t.Errorf("Expected last name %s, got %s", originalUser.LastName, foundUser.LastName)
		}

		if foundUser.HashedPassword != originalUser.HashedPassword {
			t.Errorf("Expected hashed password %s, got %s", originalUser.HashedPassword, foundUser.HashedPassword)
		}

		// Note: FindUserByEmail doesn't fetch account_enabled and avatar from DB
		// These will be zero values in the returned model
	})

	t.Run("find non-existent user returns ErrUserNotFound", func(t *testing.T) {
		_, err := repo.FindUserByEmail(ctx, "nonexistent@example.com")
		if err == nil {
			t.Error("Expected error for non-existent user, got nil")
		}

		if !errors.Is(err, repository.ErrUserNotFound) {
			t.Errorf("Expected ErrUserNotFound, got: %v", err)
		}
	})
}

func TestPostgresUserRepository_FindUserByID(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	t.Run("find existing user by ID", func(t *testing.T) {
		// First create a user
		originalUser := &model.User{
			Email:          "findbyid@example.com",
			FirstName:      "Charlie",
			LastName:       "Brown",
			HashedPassword: "hashedpassword333",
			AccountLocked:  true,
			Avatar:         "charlie.png",
		}

		createdUser, err := repo.CreateUser(ctx, originalUser)
		if err != nil {
			t.Fatalf("CreateUser returned error: %v", err)
		}

		// Now find by ID
		foundUser, err := repo.FindUserByID(ctx, model.UserID(createdUser.ID))
		if err != nil {
			t.Fatalf("FindUserByID returned error: %v", err)
		}

		if foundUser == nil {
			t.Fatal("FindUserByID returned nil user")
		}

		if foundUser.ID != createdUser.ID {
			t.Errorf("Expected ID %s, got %s", createdUser.ID, foundUser.ID)
		}

		if foundUser.Email != originalUser.Email {
			t.Errorf("Expected email %s, got %s", originalUser.Email, foundUser.Email)
		}

		if foundUser.FirstName != originalUser.FirstName {
			t.Errorf("Expected first name %s, got %s", originalUser.FirstName, foundUser.FirstName)
		}

		if foundUser.LastName != originalUser.LastName {
			t.Errorf("Expected last name %s, got %s", originalUser.LastName, foundUser.LastName)
		}

		if foundUser.HashedPassword != originalUser.HashedPassword {
			t.Errorf("Expected hashed password %s, got %s", originalUser.HashedPassword, foundUser.HashedPassword)
		}

		// Note: FindUserByID doesn't fetch account_enabled and avatar from DB
		// These will be zero values in the returned model
	})

	t.Run("find non-existent user by ID returns ErrUserNotFound", func(t *testing.T) {
		_, err := repo.FindUserByID(ctx, model.UserID("non-existent-id"))
		if err == nil {
			t.Error("Expected error for non-existent user ID, got nil")
		}

		if !errors.Is(err, repository.ErrUserNotFound) {
			t.Errorf("Expected ErrUserNotFound, got: %v", err)
		}
	})

	t.Run("find with empty ID returns ErrUserNotFound", func(t *testing.T) {
		_, err := repo.FindUserByID(ctx, model.UserID(""))
		if err == nil {
			t.Error("Expected error for empty user ID, got nil")
		}

		if !errors.Is(err, repository.ErrUserNotFound) {
			t.Errorf("Expected ErrUserNotFound for empty ID, got: %v", err)
		}
	})
}

func TestPostgresUserRepository_IsEmailExist(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	t.Run("email exists", func(t *testing.T) {
		// First create a user
		originalUser := &model.User{
			Email:          "exist@example.com",
			FirstName:      "Test",
			LastName:       "User",
			HashedPassword: "hashedpassword111",
			AccountLocked:  true,
			Avatar:         "test.png",
		}

		_, err := repo.CreateUser(ctx, originalUser)
		if err != nil {
			t.Fatalf("CreateUser returned error: %v", err)
		}

		// Check if email exists
		exists, err := repo.IsEmailExist(ctx, originalUser.Email)
		if err != nil {
			t.Fatalf("IsEmailExist returned error: %v", err)
		}

		if !exists {
			t.Error("Expected email to exist, got false")
		}
	})

	t.Run("email does not exist", func(t *testing.T) {
		exists, err := repo.IsEmailExist(ctx, "nonexistent@example.com")
		if err != nil {
			t.Fatalf("IsEmailExist returned error: %v", err)
		}

		if exists {
			t.Error("Expected email to not exist, got true")
		}
	})

	t.Run("case-insensitive check", func(t *testing.T) {
		// Create user with specific case
		originalUser := &model.User{
			Email:          "CaseSensitive@Example.COM",
			FirstName:      "Bob",
			LastName:       "Wilson",
			HashedPassword: "hashedpassword222",
			AccountLocked:  true,
			Avatar:         "bob.png",
		}

		_, err := repo.CreateUser(ctx, originalUser)
		if err != nil {
			t.Fatalf("CreateUser returned error: %v", err)
		}

		// Check with exact case
		exists, err := repo.IsEmailExist(ctx, "CaseSensitive@Example.COM")
		if err != nil {
			t.Fatalf("IsEmailExist returned error: %v", err)
		}

		if !exists {
			t.Errorf("Expected email with exact case to exist")
		}

		// Check with different case (should also exist due to ILIKE)
		exists, err = repo.IsEmailExist(ctx, "casesensitive@example.com")
		if err != nil {
			t.Fatalf("IsEmailExist returned error: %v", err)
		}

		if !exists {
			t.Errorf("Expected email with different case to exist")
		}
	})

	t.Run("empty email returns false", func(t *testing.T) {
		exists, err := repo.IsEmailExist(ctx, "")
		if err != nil {
			t.Fatalf("IsEmailExist returned error: %v", err)
		}

		if exists {
			t.Error("Expected empty email to not exist, got true")
		}
	})
}
