package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Hasagiasuo/sso/internal/domain/models"
	"github.com/Hasagiasuo/sso/pkg/errform"
	_ "github.com/mattn/go-sqlite3"
)

type Storage struct {
	db *sql.DB
}

// NewStorage init new sqlite3 storage
func NewStorage(storagePath string) (*Storage, error) {
	const op = "infrastructure.sqlite.NewStorage"
	db, err := sql.Open("sqlite3", storagePath)
	if err != nil {
		return nil, fmt.Errorf("%s : %w", op, err)
	}
	return &Storage{db: db}, nil
}

func (s *Storage) SaveUser(ctx context.Context, email string, passwordHash []byte) (int64, error) {
	const op = "infrastructure.sqlite.SaveUser"
	stmt, err := s.db.Prepare("INSERT INTO users(email, pass_hash) VALUES(?, ?)")
	if err != nil {
		return 0, errform.ErrBase(op, err)
	}
	res, err := stmt.ExecContext(ctx, email, passwordHash)
	if err != nil {
		return 0, errform.ErrBase(op, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, errform.ErrBase(op, err)
	}
	return id, nil
}

func (s *Storage) User(ctx context.Context, email string) (models.User, error) {
	const op = "infrastructure.sqlite.User"
	stmt, err := s.db.Prepare("SELECT id, email, pass_hash FROM users WHERE email = ?")
	if err != nil {
		return models.User{}, errform.ErrBase(op, err)
	}
	row := stmt.QueryRowContext(ctx, email)
	var user models.User
	if err = row.Scan(&user.Id, &user.Email, &user.PasswordHash); err != nil {
		return models.User{}, errform.ErrBase(op, err)
	}
	return user, nil
}

func (s *Storage) IsAdmin(ctx context.Context, userId int64) (bool, error) {
	const op = "infrastructure.sqlite.IsAdmin"
	stmt, err := s.db.Prepare("SELECT is_admin FROM users WHERE email = ?")
	if err != nil {
		return false, errform.ErrBase(op, err)
	}
	row := stmt.QueryRowContext(ctx, userId)
	var isAdmin bool
	if err = row.Scan(&isAdmin); err != nil {
		return false, errform.ErrBase(op, err)
	}
	return isAdmin, nil
}

func (s *Storage) Application(ctx context.Context, appId int) (models.Application, error) {
	const op = "infrastructure.sqlite.App"
	stmt, err := s.db.Prepare("SELECT id, name, secret FROM apps WHERE id = ?")
	if err != nil {
		return models.Application{}, errform.ErrBase(op, err)
	}
	row := stmt.QueryRowContext(ctx, appId)
	var app models.Application
	if err = row.Scan(&app.Id, &app.Name, &app.Secret); err != nil {
		return models.Application{}, errform.ErrBase(op, err)
	}
	return app, nil
}
