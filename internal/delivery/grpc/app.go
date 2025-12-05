package mgrpc

import (
	"fmt"
	"log/slog"
	"net"

	auth_grpc "github.com/Hasagiasuo/sso/internal/grps/auth"
	"google.golang.org/grpc"
)

type Application struct {
	log        *slog.Logger
	gRPCServer *grpc.Server
	port       int
}

func NewGRPCApplication(log *slog.Logger, auth auth_grpc.Auth, port int) *Application {
	grpc_server := grpc.NewServer()
	auth_grpc.RegisterServerAPI(grpc_server, auth)
	return &Application{
		log:        log,
		gRPCServer: grpc_server,
		port:       port,
	}
}

func (a *Application) MustRun() {
	if err := a.Run(); err != nil {
		panic(err)
	}
}

func (a *Application) Run() error {
	const op = "mgrpc.Run"
	log := a.log.With(slog.String("op", op), slog.Int("port", a.port))
	l, err := net.Listen("tcp", fmt.Sprintf(":%d", a.port))
	if err != nil {
		return fmt.Errorf("%s : %w", op, err)
	}
	log.Info("starting gRPC application", slog.String("address", l.Addr().String()))
	if err := a.gRPCServer.Serve(l); err != nil {
		return fmt.Errorf("%s : %w", op, err)
	}
	return nil
}

func (a *Application) Stop() {
	const op = "mgrpc.Stop"
	a.log.With(slog.String("op", op)).Info("stopping gRPC server")
	a.gRPCServer.GracefulStop()
}
