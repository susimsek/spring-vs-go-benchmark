package entity

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/susimsek/todo-api/internal/audit"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestAuditingHooks(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=localhost user=unused dbname=unused sslmode=disable"}),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true, SkipDefaultTransaction: true})
	if err != nil {
		t.Fatal(err)
	}
	user := User{Username: "test", PasswordHash: "hash"}
	if result := db.Create(&user); result.Error != nil {
		t.Fatal(result.Error)
	}
	if user.CreatedBy != "system" || user.UpdatedBy != "system" {
		t.Fatalf("background creation actor = %+v", user.Auditable)
	}
	ctx := audit.WithActor(context.Background(), "42")
	todo := Todo{ID: 1, UserID: uuid.MustParse("22222222-2222-4222-8222-222222222222"), Title: "title",
		CreatedBy: "8", UpdatedBy: "8", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	result := db.WithContext(ctx).Model(&todo).Where(&Todo{UserID: uuid.MustParse("22222222-2222-4222-8222-222222222222")}).
		Select("title", "updated_by").Updates(&todo)
	if result.Error != nil {
		t.Fatal(result.Error)
	}
	if todo.CreatedBy != "8" || todo.UpdatedBy != "42" {
		t.Fatalf("update actor = %+v", todo.Auditable)
	}
}
