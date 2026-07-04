package repositories_test

import (
	"fmt"
	"os"
	"testing"
	"time"

	"gin-quickstart/src/domain"
	"gin-quickstart/src/infra/orm/gorm/entities"
	url_repository "gin-quickstart/src/infra/orm/gorm/repositories/url"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	godotenv.Load("../../.env")

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set, skipping integration test")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("could not connect to database: %v", err)
	}
	if err := db.AutoMigrate(&entities.UrlEntity{}); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}
	return db
}

func ptr(s string) *string { return &s }

func TestUrlGormRepository_Create_PopulatesGeneratedFields(t *testing.T) {
	db := openTestDB(t)
	repo := url_repository.NewUrlGormRepository(db)

	shortUrl := fmt.Sprintf("https://integration-test.com.br/short-%d", time.Now().UnixNano())
	input := &domain.Url{
		LongUrl:  "https://integration-test.com.br/path",
		ShortUrl: ptr(shortUrl),
	}

	t.Cleanup(func() {
		db.Exec("DELETE FROM urls WHERE short_url = ?", shortUrl)
	})

	before := time.Now()
	created, err := repo.Create(input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if created.ID == "" {
		t.Fatal("expected generated ID, got empty string")
	}
	if created.CreatedAt.IsZero() {
		t.Fatal("expected CreatedAt to be populated, got zero value")
	}
	if created.UpdatedAt.IsZero() {
		t.Fatal("expected UpdatedAt to be populated, got zero value")
	}
	if created.CreatedAt.Before(before.Add(-time.Second)) {
		t.Fatalf("expected CreatedAt close to now (%v), got %v", before, created.CreatedAt)
	}
}
