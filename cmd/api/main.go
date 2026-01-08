package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/raffo8924/shipping-tracking-service/internal/adapters/db/gorm/cargo"
	"github.com/raffo8924/shipping-tracking-service/internal/adapters/db/gorm/tracking"
	"github.com/raffo8924/shipping-tracking-service/internal/adapters/db/gorm/vessel"
	httpadapter "github.com/raffo8924/shipping-tracking-service/internal/adapters/http"
	httpcargo "github.com/raffo8924/shipping-tracking-service/internal/adapters/http/cargo"
	httpmw "github.com/raffo8924/shipping-tracking-service/internal/adapters/http/common/middleware"
	httptracking "github.com/raffo8924/shipping-tracking-service/internal/adapters/http/tracking"
	httpvessel "github.com/raffo8924/shipping-tracking-service/internal/adapters/http/vessel"
	"github.com/raffo8924/shipping-tracking-service/internal/adapters/rabbitmq"
	appcargo "github.com/raffo8924/shipping-tracking-service/internal/app/cargo"
	apptracking "github.com/raffo8924/shipping-tracking-service/internal/app/tracking"
	appvessel "github.com/raffo8924/shipping-tracking-service/internal/app/vessel"
	"github.com/raffo8924/shipping-tracking-service/internal/config"
	"github.com/raffo8924/shipping-tracking-service/internal/generated/api"
	"github.com/raffo8924/shipping-tracking-service/internal/logging"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// ---- Config ----
	dbConfig := config.LoadDBConfig()
	httpConfig := config.LoadHttpConfig()
	mqConfig := config.LoadMQTTConfig()

	env := os.Getenv("GO_ENV")
	logger := logging.New(logging.Config{Env: env})

	// ---- DB ----
	gormDB, err := gorm.Open(gormpostgres.Open(dbConfig.DSN()), &gorm.Config{})
	if err != nil {
		logger.Fatal().Err(err).Msg("db connection failed")
	}

	// ---- RabbitMQ ----
	rabbitURL := "amqp://" +
		mqConfig.Host + ":" +
		mqConfig.Port + "/"

	amqpConn, err := amqp.Dial(rabbitURL)
	if err != nil {
		logger.Fatal().
			Err(err).
			Str("host", mqConfig.Host).
			Str("port", mqConfig.Port).
			Msg("rabbitmq connection failed")
	}
	defer func() {
		if err := amqpConn.Close(); err != nil {
			logger.Error().Err(err).Msg("failed to close rabbitmq connection")
		}
	}()

	trackingPublisher, err := rabbitmq.NewMQTrackingPublisher(
		amqpConn,
		mqConfig.Exchange,
		mqConfig.RoutingKey,
		logger,
	)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to create tracking publisher")
	}
	defer func() {
		if err := trackingPublisher.Close(); err != nil {
			logger.Error().Err(err).Msg("failed to close tracking publisher")
		}
	}()

	// ---- HTTP ----
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(httpmw.RequestLogger(logger))
	router.GET("/health", func(c *gin.Context) { c.Status(200) })

	// ---- Repositories ----
	vesselRepository := vessel.NewVesselRepository(gormDB)
	cargoRepository := cargo.NewCargoRepository(gormDB)
	trackingRepository := tracking.NewTrackingRepository(gormDB)

	// ---- Services ----
	vesselService := appvessel.NewVesselService(vesselRepository)
	cargoService := appcargo.NewCargoService(cargoRepository, vesselRepository, trackingPublisher)
	trackingService := apptracking.NewTrackingService(trackingRepository, cargoRepository, trackingPublisher)

	// ---- Handlers ----
	vesselHandler := httpvessel.NewVesselHandler(vesselService, logger)
	cargoHandler := httpcargo.NewCargoHandler(cargoService, logger)
	trackingHandler := httptracking.NewTrackingHandler(trackingService, logger)

	root := httpadapter.NewRootHandler(vesselHandler, cargoHandler, trackingHandler)

	strict := api.NewStrictHandler(root, nil)
	api.RegisterHandlers(router, strict)

	if err := router.Run(":" + httpConfig.Port); err != nil {
		log.Fatal(err)
	}
}
