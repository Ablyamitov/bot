package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Ablyamitov/bot/config"
	"github.com/Ablyamitov/bot/database"
	"github.com/Ablyamitov/bot/internal"
	"github.com/Ablyamitov/bot/internal/repository"
	"github.com/Ablyamitov/bot/internal/server"
	"github.com/Ablyamitov/bot/internal/service"
	epb "github.com/Ablyamitov/protobuf-event/proto"
	npb "github.com/Ablyamitov/protobuf-notification/proto"
	"github.com/jmoiron/sqlx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	addr             = "localhost:50052"
	notificationAddr = "localhost:50053"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}
	err = applyMigrations(cfg)
	if err != nil {
		log.Fatal(err)
	}

	botDb, err := mustSetupDatabase(cfg.DB.BotapiURL, cfg.DB.MaxOpenConns, cfg.DB.MaxIdleConns, cfg.DB.ConnMaxLifetime)
	if err != nil {
		log.Fatal(err)
	}
	defer botDb.Close()
	userRepo := repository.NewUserRepository(botDb)
	chatRepo := repository.NewChatRepository(botDb)

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("error to create grpc client: %v", err)
	}

	eventServiceClient := epb.NewEventServiceClient(conn)

	conn, err = grpc.NewClient(notificationAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("error to create grpc client: %v", err)
	}
	notificationClient := npb.NewNotificationServiceClient(conn)
	fiberServer := server.NewServer(notificationClient)
	svc := service.NewBotService(userRepo, chatRepo, eventServiceClient)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		err := fiberServer.Run(ctx, cfg.HTTPServer.Host, cfg.HTTPServer.Port)
		if err != nil {
			panic(err)
		}
	}()
	go handleShutdown(cancel)
	go internal.Run(ctx, svc, cfg.Bot.Token, cfg.Bot.Update.Offset, cfg.Bot.Update.Timeout, notificationClient)
	<-ctx.Done()
	log.Println("Program finish")

}

// mustSetupDatabase — connection to database
func mustSetupDatabase(dsn string, maxOpenConns, maxIdleConns, connMaxLifetime int) (*sqlx.DB, error) {
	db, err := database.SetupConnection(dsn, maxOpenConns, maxIdleConns, connMaxLifetime)
	if err != nil {
		return nil, fmt.Errorf("error to connect db: %v", err)
	}
	return db, nil
}

// applyMigrations — applying migration
func applyMigrations(config *config.Configuration) error {
	err := database.ApplyMigrations(config.Migration.BotapiPath, config.DB.BotapiURL)
	if err != nil {
		return err
	}
	return nil
}

// handleShutdown — handling shutdown signal
func handleShutdown(cancel context.CancelFunc) {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	<-signals
	log.Println("Shutdown signal")
	cancel()
}
