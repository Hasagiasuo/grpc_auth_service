package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/Hasagiasuo/sso/internal/config"
	"github.com/Hasagiasuo/sso/internal/delivery"
	"github.com/Hasagiasuo/sso/pkg/logger"
)

func main() {
	cfg := config.MustLoadConfig()
	logger := logger.SetupLogger(cfg.Env)
	logger.Info("starting application")
	application := delivery.NewApplication(logger, cfg.GrpcConfig.Port, cfg.StoragePath, cfg.TokenTTL)
	go application.GrpcApplication.MustRun()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	<-stop
	application.GrpcApplication.Stop()
	logger.Info("application stoped")
}
