package repository

import (
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/susimsek/todo-api/internal/entity"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func mockPostgres(t *testing.T) (*Postgres, sqlmock.Sqlmock) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		DisableAutomaticPing: true,
		Logger:               logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
	})
	return &Postgres{db: db, sqlDB: sqlDB}, mock
}

func TestListTodosQueriesCountOnlyForFullPage(t *testing.T) {
	repo, mock := mockPostgres(t)
	owner := uuid.New()
	completed := true
	row := sqlmock.NewRows([]string{"id", "user_id", "title", "completed", "created_at", "updated_at"}).
		AddRow(1, owner.String(), "First", true, time.Now(), time.Now())
	mock.ExpectQuery(`SELECT .* FROM "todo"`).WithArgs(owner.String(), true, 1).WillReturnRows(row)
	mock.ExpectQuery(`SELECT count\(\*\) FROM "todo"`).WithArgs(owner.String(), true).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))
	items, total, err := repo.ListTodos(t.Context(), owner, 0, 1, &completed)
	if err != nil || len(items) != 1 || total != 2 || items[0].Title != "First" {
		t.Fatalf("ListTodos() = %v, %d, %v", items, total, err)
	}
}

func TestTodoLookupAndDeletionPreserveNotFound(t *testing.T) {
	repo, mock := mockPostgres(t)
	owner := uuid.New()
	mock.ExpectQuery(`SELECT .* FROM "todo"`).
		WithArgs(int64(42), owner.String(), 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "title"}))
	if _, err := repo.TodoByID(t.Context(), owner, 42); !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("lookup error = %v, want not found", err)
	}
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM "todo"`).WithArgs(int64(42), owner.String()).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()
	if err := repo.DeleteTodo(t.Context(), owner, 42); !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("delete error = %v, want not found", err)
	}
}

func TestListTodosPropagatesQueryError(t *testing.T) {
	repo, mock := mockPostgres(t)
	databaseError := errors.New("database unavailable")
	owner := uuid.New()
	mock.ExpectQuery(`SELECT .* FROM "todo"`).WithArgs(owner.String(), 20).WillReturnError(databaseError)
	if _, _, err := repo.ListTodos(t.Context(), owner, 0, 20, nil); !errors.Is(err, databaseError) {
		t.Fatalf("error = %v, want database error", err)
	}
}

func TestListTodosPropagatesCountError(t *testing.T) {
	repo, mock := mockPostgres(t)
	owner := uuid.New()
	databaseError := errors.New("count failed")
	mock.ExpectQuery(`SELECT .* FROM "todo"`).WithArgs(owner.String(), 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "title"}).AddRow(42, owner.String(), "First"))
	mock.ExpectQuery(`SELECT count\(\*\) FROM "todo"`).WithArgs(owner.String()).WillReturnError(databaseError)
	if _, _, err := repo.ListTodos(t.Context(), owner, 0, 1, nil); !errors.Is(err, databaseError) {
		t.Fatalf("ListTodos() error = %v, want count error", err)
	}
}

func TestRefreshRotationRejectsMissingTokenAndRollsBack(t *testing.T) {
	repo, mock := mockPostgres(t)
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT .* FROM "refresh_token"`).
		WithArgs("old-hash", sqlmock.AnyArg(), 1).
		WillReturnRows(sqlmock.NewRows([]string{"token_hash", "user_id", "expires_at"}))
	mock.ExpectRollback()
	if _, err := repo.RotateRefreshToken(t.Context(), "old-hash", "new-hash", time.Hour); !errors.Is(err, entity.ErrInvalidRefreshToken) {
		t.Fatalf("rotation error = %v, want invalid refresh token", err)
	}
}

func TestCreateRefreshTokenStoresDigest(t *testing.T) {
	repo, mock := mockPostgres(t)
	token := entity.RefreshToken{TokenHash: "digest", UserID: uuid.New(), CreatedAt: time.Now(), ExpiresAt: time.Now().Add(time.Hour)}
	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO "refresh_token"`).
		WithArgs(token.TokenHash, token.UserID.String(), token.CreatedAt, token.ExpiresAt).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := repo.CreateRefreshToken(t.Context(), token); err != nil {
		t.Fatalf("CreateRefreshToken() = %v", err)
	}
}

func TestRefreshTokenRevocationAndCleanupPropagateErrors(t *testing.T) {
	repo, mock := mockPostgres(t)
	databaseError := errors.New("delete failed")
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM "refresh_token"`).WithArgs("digest").WillReturnError(databaseError)
	mock.ExpectRollback()
	if err := repo.RevokeRefreshToken(t.Context(), "digest"); !errors.Is(err, databaseError) {
		t.Fatalf("revoke error = %v, want database error", err)
	}
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM "refresh_token"`).WithArgs(sqlmock.AnyArg()).WillReturnError(databaseError)
	mock.ExpectRollback()
	if err := repo.CleanupRefreshTokens(t.Context()); !errors.Is(err, databaseError) {
		t.Fatalf("cleanup error = %v, want database error", err)
	}
}

func TestRefreshRotationReplacesHashAndReturnsUser(t *testing.T) {
	repo, mock := mockPostgres(t)
	userID := uuid.New()
	now := time.Now()
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT .* FROM "refresh_token"`).
		WithArgs("old-hash", sqlmock.AnyArg(), 1).
		WillReturnRows(sqlmock.NewRows([]string{"token_hash", "user_id", "created_at", "expires_at"}).
			AddRow("old-hash", userID.String(), now, now.Add(time.Hour)))
	mock.ExpectQuery(`SELECT .* FROM "app_user"`).WithArgs(userID.String(), 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username"}).AddRow(userID.String(), "alice"))
	mock.ExpectQuery(`SELECT .* FROM "app_user_authority"`).WithArgs(userID.String()).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "authority_name"}))
	mock.ExpectExec(`UPDATE "refresh_token" SET`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), "new-hash", "old-hash", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	user, err := repo.RotateRefreshToken(t.Context(), "old-hash", "new-hash", time.Hour)
	if err != nil || user.ID != userID || user.Username != "alice" {
		t.Fatalf("RotateRefreshToken() = %+v, %v", user, err)
	}
}

func TestRefreshRotationRejectsConcurrentReplacement(t *testing.T) {
	repo, mock := mockPostgres(t)
	userID := uuid.New()
	now := time.Now()
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT .* FROM "refresh_token"`).
		WithArgs("old-hash", sqlmock.AnyArg(), 1).
		WillReturnRows(sqlmock.NewRows([]string{"token_hash", "user_id", "created_at", "expires_at"}).
			AddRow("old-hash", userID.String(), now, now.Add(time.Hour)))
	mock.ExpectQuery(`SELECT .* FROM "app_user"`).WithArgs(userID.String(), 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username"}).AddRow(userID.String(), "alice"))
	mock.ExpectQuery(`SELECT .* FROM "app_user_authority"`).WithArgs(userID.String()).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "authority_name"}))
	mock.ExpectExec(`UPDATE "refresh_token" SET`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), "new-hash", "old-hash", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()
	if _, err := repo.RotateRefreshToken(t.Context(), "old-hash", "new-hash", time.Hour); !errors.Is(err, entity.ErrInvalidRefreshToken) {
		t.Fatalf("rotation error = %v, want invalid refresh token", err)
	}
}

func TestRefreshRotationPropagatesStorageFailure(t *testing.T) {
	repo, mock := mockPostgres(t)
	databaseError := errors.New("refresh lookup failed")
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT .* FROM "refresh_token"`).
		WithArgs("old-hash", sqlmock.AnyArg(), 1).WillReturnError(databaseError)
	mock.ExpectRollback()
	if _, err := repo.RotateRefreshToken(t.Context(), "old-hash", "new-hash", time.Hour); !errors.Is(err, databaseError) {
		t.Fatalf("rotation error = %v, want database error", err)
	}
}

func TestRefreshRotationRejectsTokenWithMissingUser(t *testing.T) {
	repo, mock := mockPostgres(t)
	userID := uuid.New()
	now := time.Now()
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT .* FROM "refresh_token"`).
		WithArgs("old-hash", sqlmock.AnyArg(), 1).
		WillReturnRows(sqlmock.NewRows([]string{"token_hash", "user_id", "created_at", "expires_at"}).
			AddRow("old-hash", userID.String(), now, now.Add(time.Hour)))
	mock.ExpectQuery(`SELECT .* FROM "app_user"`).WithArgs(userID.String(), 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username"}))
	mock.ExpectRollback()
	if _, err := repo.RotateRefreshToken(t.Context(), "old-hash", "new-hash", time.Hour); !errors.Is(err, entity.ErrInvalidRefreshToken) {
		t.Fatalf("rotation error = %v, want invalid refresh token", err)
	}
}

func TestRefreshRotationRollsBackWhenUserLookupFails(t *testing.T) {
	repo, mock := mockPostgres(t)
	userID := uuid.New()
	now := time.Now()
	databaseError := errors.New("user query failed")
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT .* FROM "refresh_token"`).
		WithArgs("old-hash", sqlmock.AnyArg(), 1).
		WillReturnRows(sqlmock.NewRows([]string{"token_hash", "user_id", "created_at", "expires_at"}).
			AddRow("old-hash", userID.String(), now, now.Add(time.Hour)))
	mock.ExpectQuery(`SELECT .* FROM "app_user"`).WithArgs(userID.String(), 1).WillReturnError(databaseError)
	mock.ExpectRollback()
	if _, err := repo.RotateRefreshToken(t.Context(), "old-hash", "new-hash", time.Hour); !errors.Is(err, databaseError) {
		t.Fatalf("rotation error = %v, want database error", err)
	}
}

func TestRefreshRotationRollsBackWhenUpdateFails(t *testing.T) {
	repo, mock := mockPostgres(t)
	userID := uuid.New()
	now := time.Now()
	databaseError := errors.New("token update failed")
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT .* FROM "refresh_token"`).
		WithArgs("old-hash", sqlmock.AnyArg(), 1).
		WillReturnRows(sqlmock.NewRows([]string{"token_hash", "user_id", "created_at", "expires_at"}).
			AddRow("old-hash", userID.String(), now, now.Add(time.Hour)))
	mock.ExpectQuery(`SELECT .* FROM "app_user"`).WithArgs(userID.String(), 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username"}).AddRow(userID.String(), "alice"))
	mock.ExpectQuery(`SELECT .* FROM "app_user_authority"`).WithArgs(userID.String()).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "authority_name"}))
	mock.ExpectExec(`UPDATE "refresh_token" SET`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), "new-hash", "old-hash", sqlmock.AnyArg()).
		WillReturnError(databaseError)
	mock.ExpectRollback()
	if _, err := repo.RotateRefreshToken(t.Context(), "old-hash", "new-hash", time.Hour); !errors.Is(err, databaseError) {
		t.Fatalf("rotation error = %v, want database error", err)
	}
}

func TestTodoDeletePropagatesDatabaseFailure(t *testing.T) {
	repo, mock := mockPostgres(t)
	owner := uuid.New()
	databaseError := errors.New("delete failed")
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM "todo"`).WithArgs(int64(42), owner.String()).WillReturnError(databaseError)
	mock.ExpectRollback()
	if err := repo.DeleteTodo(t.Context(), owner, 42); !errors.Is(err, databaseError) {
		t.Fatalf("delete error = %v, want database error", err)
	}
}

func TestCreateAndPatchOwnedTodo(t *testing.T) {
	repo, mock := mockPostgres(t)
	owner := uuid.New()
	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO "todo"`).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))
	mock.ExpectCommit()
	created, err := repo.CreateTodo(t.Context(), owner, "First", false)
	if err != nil || created.ID != 42 || created.UserID != owner {
		t.Fatalf("CreateTodo() = %+v, %v", created, err)
	}
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT .* FROM "todo"`).WithArgs(int64(42), owner.String(), 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "title", "completed"}).
			AddRow(42, owner.String(), "First", false))
	mock.ExpectExec(`UPDATE "todo" SET`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	title := "Updated"
	updated, err := repo.PatchTodo(t.Context(), owner, 42, &title, nil)
	if err != nil || updated.ID != 42 || updated.Title != title {
		t.Fatalf("PatchTodo() = %+v, %v", updated, err)
	}
}

func TestCreateTodoRollsBackOnDatabaseFailure(t *testing.T) {
	repo, mock := mockPostgres(t)
	databaseError := errors.New("insert failed")
	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO "todo"`).WillReturnError(databaseError)
	mock.ExpectRollback()
	if _, err := repo.CreateTodo(t.Context(), uuid.New(), "First", false); !errors.Is(err, databaseError) {
		t.Fatalf("CreateTodo() error = %v, want database error", err)
	}
}

func TestPatchTodoRejectsMissingUpdatedRow(t *testing.T) {
	repo, mock := mockPostgres(t)
	owner := uuid.New()
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT .* FROM "todo"`).WithArgs(int64(42), owner.String(), 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "title"}).AddRow(42, owner.String(), "Before"))
	mock.ExpectExec(`UPDATE "todo" SET`).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()
	title := "After"
	if _, err := repo.PatchTodo(t.Context(), owner, 42, &title, nil); !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("PatchTodo() error = %v, want not found", err)
	}
}

func TestPatchTodoUpdatesCompletionAndPropagatesWriteFailure(t *testing.T) {
	repo, mock := mockPostgres(t)
	owner := uuid.New()
	databaseError := errors.New("update failed")
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT .* FROM "todo"`).WithArgs(int64(42), owner.String(), 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "title", "completed"}).AddRow(42, owner.String(), "Before", false))
	mock.ExpectExec(`UPDATE "todo" SET`).WillReturnError(databaseError)
	mock.ExpectRollback()
	completed := true
	if _, err := repo.PatchTodo(t.Context(), owner, 42, nil, &completed); !errors.Is(err, databaseError) {
		t.Fatalf("PatchTodo() error = %v, want database error", err)
	}
}

func TestDeleteTodoSucceedsForOwnedRow(t *testing.T) {
	repo, mock := mockPostgres(t)
	owner := uuid.New()
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM "todo"`).WithArgs(int64(42), owner.String()).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := repo.DeleteTodo(t.Context(), owner, 42); err != nil {
		t.Fatalf("DeleteTodo() error = %v", err)
	}
}

func TestPatchMissingTodoRollsBack(t *testing.T) {
	repo, mock := mockPostgres(t)
	owner := uuid.New()
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT .* FROM "todo"`).WithArgs(int64(42), owner.String(), 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "title"}))
	mock.ExpectRollback()
	title := "Updated"
	if _, err := repo.PatchTodo(t.Context(), owner, 42, &title, nil); !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("patch error = %v, want not found", err)
	}
}

func TestUserLookupRejectsUnknownUser(t *testing.T) {
	repo, mock := mockPostgres(t)
	mock.ExpectQuery(`SELECT .* FROM "app_user"`).WithArgs("missing", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "password_hash"}))
	if _, err := repo.UserByUsername(t.Context(), "missing"); !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("lookup error = %v, want not found", err)
	}
}

func TestUserLookupReturnsAuthorities(t *testing.T) {
	repo, mock := mockPostgres(t)
	userID := uuid.New()
	mock.ExpectQuery(`SELECT .* FROM "app_user"`).WithArgs("alice", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "password_hash"}).AddRow(userID.String(), "hash"))
	mock.ExpectQuery(`SELECT .* FROM "app_user_authority"`).WithArgs(userID.String()).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "authority_name"}).AddRow(userID.String(), "ROLE_USER"))
	mock.ExpectQuery(`SELECT .* FROM "authority"`).WithArgs("ROLE_USER").
		WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("ROLE_USER"))
	user, err := repo.UserByUsername(t.Context(), "alice")
	if err != nil || user.ID != userID || user.PasswordHash != "hash" || len(user.Authorities) != 1 || user.Authorities[0].Name != "ROLE_USER" {
		t.Fatalf("UserByUsername() = %+v, %v", user, err)
	}
}

func TestListUsersCountsFullPages(t *testing.T) {
	repo, mock := mockPostgres(t)
	userID := uuid.New()
	mock.ExpectQuery(`SELECT .* FROM "app_user"`).WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username"}).AddRow(userID.String(), "alice"))
	mock.ExpectQuery(`SELECT count\(\*\) FROM "app_user"`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))
	users, total, err := repo.ListUsers(t.Context(), 0, 1)
	if err != nil || len(users) != 1 || users[0].ID != userID || total != 2 {
		t.Fatalf("ListUsers() = %+v, %d, %v", users, total, err)
	}
}

func TestListUsersPropagatesCountError(t *testing.T) {
	repo, mock := mockPostgres(t)
	databaseError := errors.New("count failed")
	mock.ExpectQuery(`SELECT .* FROM "app_user"`).WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username"}).AddRow(uuid.New().String(), "alice"))
	mock.ExpectQuery(`SELECT count\(\*\) FROM "app_user"`).WillReturnError(databaseError)
	if _, _, err := repo.ListUsers(t.Context(), 0, 1); !errors.Is(err, databaseError) {
		t.Fatalf("ListUsers() error = %v, want count error", err)
	}
}

func TestListUsersHandlesShortPageAndQueryFailure(t *testing.T) {
	repo, mock := mockPostgres(t)
	mock.ExpectQuery(`SELECT .* FROM "app_user"`).WithArgs(20).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username"}))
	users, total, err := repo.ListUsers(t.Context(), 0, 20)
	if err != nil || len(users) != 0 || total != 0 {
		t.Fatalf("ListUsers() = %v, %d, %v", users, total, err)
	}
	databaseError := errors.New("query failed")
	mock.ExpectQuery(`SELECT .* FROM "app_user"`).WithArgs(20).WillReturnError(databaseError)
	if _, _, err := repo.ListUsers(t.Context(), 0, 20); !errors.Is(err, databaseError) {
		t.Fatalf("ListUsers() error = %v, want query error", err)
	}
}
