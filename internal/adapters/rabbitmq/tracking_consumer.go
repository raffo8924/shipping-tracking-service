package rabbitmq

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	apptracking "github.com/raffo8924/shipping-tracking-service/internal/app/tracking"
	"github.com/raffo8924/shipping-tracking-service/internal/config"
	dtracking "github.com/raffo8924/shipping-tracking-service/internal/domain/tracking"
	"github.com/rs/zerolog"
)

type TrackingConsumer struct {
	ch     *amqp.Channel
	cfg    *config.MQTTPublisherConfig
	logger zerolog.Logger

	service apptracking.EventService
}

func NewTrackingConsumer(
	conn *amqp.Connection,
	cfg *config.MQTTPublisherConfig,
	logger zerolog.Logger,
	service apptracking.EventService,
) (*TrackingConsumer, error) {
	if conn == nil {
		return nil, errors.New("rabbitmq connection is nil")
	}
	if cfg == nil {
		return nil, errors.New("mq config is nil")
	}
	if service == nil {
		return nil, errors.New("tracking service is nil")
	}
	if cfg.Exchange == "" {
		return nil, errors.New("mq exchange is empty")
	}
	if cfg.RoutingKey == "" {
		return nil, errors.New("mq routingKey is empty")
	}
	if cfg.Queue == "" {
		return nil, errors.New("mq queue is empty")
	}

	logger = logger.With().
		Str("component", "rabbitmq_tracking_consumer").
		Str("exchange", cfg.Exchange).
		Str("routingKey", cfg.RoutingKey).
		Str("queue", cfg.Queue).
		Logger()

	ch, err := conn.Channel()
	if err != nil {
		logger.Error().Err(err).Msg("failed to open rabbitmq channel")
		return nil, err
	}

	// Topology idempotente
	if err := ch.ExchangeDeclare(cfg.Exchange, "topic", true, false, false, false, nil); err != nil {
		logger.Error().Err(err).Msg("failed to declare exchange")
		_ = ch.Close()
		return nil, err
	}

	q, err := ch.QueueDeclare(
		cfg.Queue,
		true,  // durable
		false, // autoDelete
		false, // exclusive
		false, // noWait
		nil,
	)
	if err != nil {
		logger.Error().Err(err).Msg("failed to declare queue")
		_ = ch.Close()
		return nil, err
	}

	if err := ch.QueueBind(q.Name, cfg.RoutingKey, cfg.Exchange, false, nil); err != nil {
		logger.Error().Err(err).Msg("failed to bind queue")
		_ = ch.Close()
		return nil, err
	}

	prefetch := parsePrefetch(cfg.Prefetch, 10, logger)
	if err := ch.Qos(prefetch, 0, false); err != nil {
		logger.Error().Err(err).Int("prefetch", prefetch).Msg("failed to set QoS")
		_ = ch.Close()
		return nil, err
	}

	logger.Info().
		Int("prefetch", prefetch).
		Msg("tracking consumer initialized")

	return &TrackingConsumer{
		ch:      ch,
		cfg:     cfg,
		logger:  logger,
		service: service,
	}, nil
}

func (c *TrackingConsumer) Start(ctx context.Context) error {
	deliveries, err := c.ch.Consume(
		c.cfg.Queue,
		"",    // consumer tag
		false, // autoAck
		false, // exclusive
		false, // noLocal
		false, // noWait
		nil,
	)
	if err != nil {
		c.logger.Error().Err(err).Msg("failed to start consuming")
		return err
	}

	c.logger.Info().Msg("consumer started")

	for {
		select {
		case <-ctx.Done():
			c.logger.Info().Msg("consumer stopping (context cancelled)")
			return nil

		case d, ok := <-deliveries:
			if !ok {
				c.logger.Warn().Msg("deliveries channel closed")
				return nil
			}

			start := time.Now()

			var evt dtracking.TrackingEvent
			if err := json.Unmarshal(d.Body, &evt); err != nil {
				// Poison message -> reject sin requeue
				c.logger.Error().
					Err(err).
					Str("message_id", d.MessageId).
					Str("correlation_id", d.CorrelationId).
					Str("content_type", d.ContentType).
					Int("body_bytes", len(d.Body)).
					Msg("failed to unmarshal TrackingEvent; rejecting (no requeue)")

				_ = d.Reject(false)
				continue
			}

			msgLog := c.logger.With().
				Str("message_id", d.MessageId).
				Str("correlation_id", d.CorrelationId).
				Str("content_type", d.ContentType).
				Int("body_bytes", len(d.Body)).
				Dur("latency", time.Since(start)).
				Logger()

			if rid, ok := headerString(d.Headers, "request_id"); ok {
				msgLog = msgLog.With().Str("request_id", rid).Logger()
			}

			// 1) Registrar evento (guardar en cargo_events)
			if err := c.service.RegisterEvent(ctx, evt); err != nil {
				msgLog.Error().
					Err(err).
					Interface("event", evt).
					Msg("failed to register tracking event; nack (requeue=true)")

				_ = d.Nack(false, true) // requeue=true
				continue
			}

			// 2) Log OK + Ack
			msgLog.Info().
				Interface("event", evt).
				Msg("tracking event registered successfully")

			_ = d.Ack(false)
		}
	}
}

func (c *TrackingConsumer) Close() error {
	c.logger.Info().Msg("closing rabbitmq consumer channel")
	if c.ch == nil {
		return nil
	}
	return c.ch.Close()
}

func parsePrefetch(raw string, fallback int, logger zerolog.Logger) int {
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		logger.Warn().
			Str("RABBITMQ_PREFETCH", raw).
			Int("fallback", fallback).
			Msg("invalid prefetch value; using fallback")
		return fallback
	}
	return v
}

func headerString(headers amqp.Table, key string) (string, bool) {
	if headers == nil {
		return "", false
	}
	v, ok := headers[key]
	if !ok || v == nil {
		return "", false
	}
	switch t := v.(type) {
	case string:
		return t, true
	case []byte:
		return string(t), true
	default:
		return "", false
	}
}
