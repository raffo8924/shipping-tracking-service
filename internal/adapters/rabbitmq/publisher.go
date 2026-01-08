package rabbitmq

import (
	"context"
	"encoding/json"

	amqp "github.com/rabbitmq/amqp091-go"
	dtracking "github.com/raffo8924/shipping-tracking-service/internal/domain/tracking"
	"github.com/rs/zerolog"
)

type Publisher struct {
	ch         *amqp.Channel
	exchange   string
	routingKey string
	logger     zerolog.Logger
}

var _ dtracking.Publisher = (*Publisher)(nil)

func NewMQTrackingPublisher(
	conn *amqp.Connection,
	exchange,
	routingKey string,
	logger zerolog.Logger,
) (*Publisher, error) {

	logger = logger.With().
		Str("component", "rabbitmq_publisher").
		Str("exchange", exchange).
		Str("routingKey", routingKey).
		Logger()

	ch, err := conn.Channel()
	if err != nil {
		logger.Error().
			Err(err).
			Msg("failed to open rabbitmq channel")
		return nil, err
	}

	logger.Info().
		Msg("rabbitmq channel created")

	// idempotent
	if err := ch.ExchangeDeclare(
		exchange,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		logger.Error().
			Err(err).
			Str("exchange", exchange).
			Msg("failed to declare exchange")

		_ = ch.Close()
		return nil, err
	}

	logger.Info().
		Str("type", "topic").
		Msg("exchange declared")

	return &Publisher{
		ch:         ch,
		exchange:   exchange,
		routingKey: routingKey,
		logger:     logger,
	}, nil
}

func (p *Publisher) PublishTrackingEvent(
	ctx context.Context,
	evt dtracking.TrackingEvent,
) error {

	body, err := json.Marshal(evt)
	if err != nil {
		p.logger.Error().
			Err(err).
			Interface("event", evt).
			Msg("failed to marshal CargoStatusChanged event")
		return err
	}

	log := p.logger.With().
		Str("event", "CargoStatusChanged").
		Logger()

	log.Info().
		Msg("publishing event")

	err = p.ch.PublishWithContext(
		ctx,
		p.exchange,
		p.routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)

	if err != nil {
		log.Error().
			Err(err).
			Msg("failed to publish event")
		return err
	}

	log.Info().
		Msg("event published successfully")

	return nil
}

func (p *Publisher) Close() error {
	p.logger.Info().
		Msg("closing rabbitmq publisher channel")
	return p.ch.Close()
}
