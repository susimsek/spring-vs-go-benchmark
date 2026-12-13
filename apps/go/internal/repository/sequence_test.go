package repository

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/susimsek/todo-api/internal/audit"
	"github.com/susimsek/todo-api/internal/entity"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestCreateIDsAndAuditing(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=localhost user=unused dbname=unused sslmode=disable", PreferSimpleProtocol: true}),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true, SkipDefaultTransaction: true})
	if err != nil {
		t.Fatal(err)
	}
	actor := "11111111-1111-4111-8111-111111111111"
	user := entity.User{Username: "user", PasswordHash: strings.Repeat("x", 60)}
	result := db.WithContext(audit.WithActor(context.Background(), actor)).Create(&user)
	if result.Error != nil {
		t.Fatal(result.Error)
	}
	if user.ID == uuid.Nil || user.ID.Version() != 4 {
		t.Fatalf("generated user ID is not UUID v4: %s", user.ID)
	}
	if user.CreatedBy != actor || user.UpdatedBy != actor {
		t.Fatalf("unexpected audit: %+v", user.Auditable)
	}
	assigned := uuid.MustParse("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	existing := entity.User{ID: assigned, Username: "assigned", PasswordHash: strings.Repeat("x", 60)}
	if result := db.Create(&existing); result.Error != nil || existing.ID != assigned {
		t.Fatalf("assigned user UUID changed: %s, error %v", existing.ID, result.Error)
	}
	if !strings.Contains(strings.SplitN(result.Statement.SQL.String(), " VALUES ", 2)[0], `"id"`) {
		t.Fatalf("user insert did not provide UUID: %s", result.Statement.SQL.String())
	}
	todo := entity.Todo{UserID: user.ID, Title: "sequence test"}
	result = db.Create(&todo)
	if result.Error != nil {
		t.Fatal(result.Error)
	}
	query := result.Statement.SQL.String()
	if !strings.Contains(query, `RETURNING "id"`) || strings.Contains(strings.SplitN(query, " VALUES ", 2)[0], `"id"`) {
		t.Fatalf("todo should use the shared sequence: %s", query)
	}
	field := result.Statement.Schema.LookUpField("ID")
	if field == nil || !field.HasDefaultValue || field.DefaultValue != "nextval('public.todo_id_seq'::regclass)" {
		t.Fatalf("unexpected todo sequence metadata: %#v", field)
	}
}
