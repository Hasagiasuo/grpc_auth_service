package delivery

import (
	"log/slog"
	"time"

	mgrpc "github.com/Hasagiasuo/sso/internal/delivery/grpc"
	"github.com/Hasagiasuo/sso/internal/infrastructure/sqlite"
	"github.com/Hasagiasuo/sso/internal/usecase/auth"
)

type Application struct {
	GrpcApplication *mgrpc.Application
}

func NewApplication(logger *slog.Logger, grpcPort int, storagePath string, tokenTTL time.Duration) *Application {
	storage, err := sqlite.NewStorage(storagePath)
	if err != nil {
		panic(err)
	}
	authService := auth.NewAuth(logger, storage, storage, storage, tokenTTL)
	grpcApplication := mgrpc.NewGRPCApplication(logger, authService, grpcPort)
	return &Application{
		GrpcApplication: grpcApplication,
	}
}