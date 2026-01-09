package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/raffo8924/shipping-tracking-service/internal/adapters/db/gorm/cargo"
	"github.com/raffo8924/shipping-tracking-service/internal/adapters/db/gorm/tracking"
	"github.com/raffo8924/shipping-tracking-service/internal/adapters/rabbitmq"
	apptracking "github.com/raffo8924/shipping-tracking-service/internal/app/tracking"
	"github.com/raffo8924/shipping-tracking-service/internal/config"
	"github.com/raffo8924/shipping-tracking-service/internal/logging"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// ---- Config ----
	mqConfig := config.LoadMQTTConfig()
	dbConfig := config.LoadDBConfig()

	env := os.Getenv("GO_ENV")
	logger := logging.New(logging.Config{Env: env})

	// ---- DB ----
	gormDB, err := gorm.Open(gormpostgres.Open(dbConfig.DSN()), &gorm.Config{})
	if err != nil {
		logger.Fatal().Err(err).Msg("db connection failed")
	}

	// ---- Repositories ----
	cargoRepository := cargo.NewCargoRepository(gormDB)
	trackingRepository := tracking.NewTrackingRepository(gormDB)
	// ---- Services ----
	trackingEventService := apptracking.NewTrackingEventService(trackingRepository, cargoRepository)

	// ---- Shutdown ctx ----
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// ---- RabbitMQ ----
	rabbitURL := "amqp://" + mqConfig.Host + ":" + mqConfig.Port + "/"

	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		logger.Fatal().
			Err(err).
			Str("host", mqConfig.Host).
			Str("port", mqConfig.Port).
			Msg("rabbitmq connection failed")
	}
	defer func() {
		if err := conn.Close(); err != nil {
			logger.Error().Err(err).Msg("failed to close rabbitmq connection")
		}
	}()

	consumer, err := rabbitmq.NewTrackingConsumer(conn, mqConfig, logger, trackingEventService)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to initialize tracking consumer")
	}
	defer func() {
		if err := consumer.Close(); err != nil {
			logger.Error().Err(err).Msg("failed to close consumer")
		}
	}()

	logger.Info().
		Str("exchange", mqConfig.Exchange).
		Str("routingKey", mqConfig.RoutingKey).
		Str("queue", mqConfig.Queue).
		Str("prefetch", mqConfig.Prefetch).
		Msg("starting tracking consumer")

	if err := consumer.Start(ctx); err != nil {
		logger.Fatal().Err(err).Msg("consumer stopped with error")
	}

	logger.Info().Msg("consumer stopped")
}
