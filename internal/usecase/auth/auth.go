package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/Hasagiasuo/sso/internal/domain/models"
	"github.com/Hasagiasuo/sso/internal/infrastructure"
	"github.com/Hasagiasuo/sso/pkg/errform"
	"github.com/Hasagiasuo/sso/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrAppNotFound        = errors.New("application not found")
	ErrUserExists         = errors.New("user already exists")
)

type UserSaver interface {
	SaveUser(ctx context.Context, email string, passwordHash []byte) (int64, error)
}

type UserProvider interface {
	User(ctx context.Context, email string) (models.User, error)
	IsAdmin(ctx context.Context, userId int64) (bool, error)
}

type ApplicationProvider interface {
	Application(ctx context.Context, appId int) (models.Application, error)
}

type Auth struct {
	log                 *slog.Logger
	userSaver           UserSaver
	userProvider        UserProvider
	applicationProvider ApplicationProvider
	tokenTtl            time.Duration
}

func NewAuth(log *slog.Logger, userSaver UserSaver, userProvider UserProvider, applicationProvider ApplicationProvider, tokenTtl time.Duration) *Auth {
	return &Auth{
		log:                 log,
		userSaver:           userSaver,
		userProvider:        userProvider,
		applicationProvider: applicationProvider,
		tokenTtl:            tokenTtl,
	}
}

func (a *Auth) Login(ctx context.Context, email, password string, appId int) (string, error) {
	const op = "auth.Login"
	log := a.log.With(slog.String("op", op))
	user, err := a.userProvider.User(ctx, email)
	if err != nil {
		if errors.Is(err, infrastructure.ErrUserNotFound) {
			a.log.Warn("user not found", slog.String("err", err.Error()))
			return "", errform.ErrBase(op, ErrInvalidCredentials)
		}
		a.log.Error("cannot get user", slog.String("err", err.Error()))
		return "", errform.ErrBase(op, err) 
	}
	if err := bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(password)); err != nil {
		a.log.Error("invalid credentials", slog.String("err", err.Error()))
		return "", errform.ErrBase(op, err) 
	}
	log.Info("user logged")
	app, err := a.applicationProvider.Application(ctx, appId)
	if err != nil {
		if errors.Is(err, infrastructure.ErrAppNotFound) {
			a.log.Error("application not found", slog.String("err", err.Error()))
			return "", fmt.Errorf("%s : %w", op, ErrAppNotFound)
		}
		a.log.Error("cannot get application", slog.String("err", err.Error()))
		return "", errform.ErrBase(op, err) 
	}
	token, err := jwt.NewToken(user, app, a.tokenTtl)
	if err != nil {
		a.log.Error("cannot generate jwt token", slog.String("err", err.Error()))
		return "", errform.ErrBase(op, err) 
	}
	return token, nil
}

func (a *Auth) Register(ctx context.Context, email, password string) (int64, error) {
	const op = "auth.Register"
	log := a.log.With(slog.String("op", op))
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		log.Error("cannot generate password hash")
		return 0, errform.ErrBase(op, err) 
	}
	userId, err := a.userSaver.SaveUser(ctx, email, passwordHash)
	if err != nil {
		if errors.Is(err, infrastructure.ErrUserExists) {
			a.log.Error("user already exists", slog.String("err", err.Error()))
			return 0, errform.ErrBase(op, ErrUserExists)
		}
		log.Error("cannot save user in storage")
		return 0, errform.ErrBase(op, err) 
	}
	log.Info("user registered")
	return userId, nil
}

func (a *Auth) IsAdmin(ctx context.Context, userId int64) (bool, error) {
	const op = "auth.Register"
	log := a.log.With(slog.String("op", op))
	isAdmin, err := a.userProvider.IsAdmin(ctx, userId)
	if err != nil {
		if errors.Is(err, infrastructure.ErrUserNotFound) {
			a.log.Error("user not found", slog.String("err", err.Error()))
			return false, errform.ErrBase(op, err) 
		}
		a.log.Error("cannot get is_admin", slog.String("err", err.Error()))
		return false, errform.ErrBase(op, err) 
	}
	if isAdmin {
		log.Info("user is admin")
	} else {
		log.Info("user not admin")
	}
	return isAdmin, nil
}
