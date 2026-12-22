package di

import (
	"context"
	"fmt"

	"github.com/ritchieridanko/apotekly/services/notification/configs"
	"github.com/ritchieridanko/apotekly/services/notification/internal/channels"
	"github.com/ritchieridanko/apotekly/services/notification/internal/dispatcher"
	"github.com/ritchieridanko/apotekly/services/notification/internal/infra"
	"github.com/ritchieridanko/apotekly/services/notification/internal/processor"
	"github.com/ritchieridanko/apotekly/services/notification/internal/repositories"
	"github.com/ritchieridanko/apotekly/services/notification/internal/repositories/database"
	"github.com/ritchieridanko/apotekly/services/notification/internal/transport/event/handlers"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"

	"github.com/ritchieridanko/apotekly/services/notification/internal/usecases"
	infdb "github.com/ritchieridanko/apotekly/services/shared/infra/database"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/infra/mailer"
	"github.com/ritchieridanko/apotekly/services/shared/infra/subscriber"
	em "github.com/ritchieridanko/apotekly/services/shared/libs/middlewares/event"
)

type Container struct {
	config     *configs.Config
	database   *infdb.Database
	transactor *infdb.Transactor
	logger     *logger.Logger
	mailer     *mailer.Mailer
	tracer     trace.Tracer

	acs   *subscriber.Subscriber
	aecrs *subscriber.Subscriber
	aevrs *subscriber.Subscriber
	aprrs *subscriber.Subscriber

	ec channels.EmailChannel

	eidb database.EventInboxDatabase

	eir repositories.EventInboxRepository

	au  usecases.AuthUsecase
	eiu usecases.EventInboxUsecase

	aeh *handlers.AuthEventHandler

	lem  em.EventMiddleware
	rqem em.EventMiddleware
	rcem em.EventMiddleware

	ed *dispatcher.Dispatcher

	ep1 *processor.Processor
	ep2 *processor.Processor
}

func Init(cfg *configs.Config, inf *infra.Infra) (*Container, error) {
	// Infra
	db := infdb.NewDatabase(inf.Database())
	tx := infdb.NewTransactor(inf.Database())
	l := logger.NewLogger(inf.Logger())
	m := mailer.NewMailer(inf.Mailer())
	t := otel.Tracer(cfg.App.Name)

	// Subscribers
	acs := subscriber.NewSubscriber(inf.SubscriberAC(), l, t)
	aecrs := subscriber.NewSubscriber(inf.SubscriberAECR(), l, t)
	aevrs := subscriber.NewSubscriber(inf.SubscriberAEVR(), l, t)
	aprrs := subscriber.NewSubscriber(inf.SubscriberAPRR(), l, t)

	// Channels
	ec, err := channels.NewEmailChannel(cfg.Client.Addr, cfg.Mailer.From, cfg.App.LogoURL, m, l, t)
	if err != nil {
		return nil, err
	}

	// Databases
	eidb := database.NewEventInboxDatabase(db, t)

	// Repositories
	eir := repositories.NewEventInboxRepository(eidb)

	// Usecases
	au := usecases.NewAuthUsecase(ec, t)
	eiu := usecases.NewEventInboxUsecase(eir, t)

	// Event Handlers
	aeh := handlers.NewAuthEventHandler(eiu)

	// Event Middlewares
	lem := em.Logging(l)
	rcem := em.Recovery(l)
	rqem := em.Request()

	// Event Dispatcher
	ed := dispatcher.Init(au, eir, tx, t)

	// Event Processors
	ep1 := processor.Init("1", ed, l)
	ep2 := processor.Init("2", ed, l)

	return &Container{
		config:     cfg,
		database:   db,
		transactor: tx,
		logger:     l,
		mailer:     m,
		tracer:     t,
		acs:        acs,
		aecrs:      aecrs,
		aevrs:      aevrs,
		aprrs:      aprrs,
		ec:         ec,
		eidb:       eidb,
		eir:        eir,
		au:         au,
		eiu:        eiu,
		aeh:        aeh,
		lem:        lem,
		rcem:       rcem,
		rqem:       rqem,
		ed:         ed,
		ep1:        ep1,
		ep2:        ep2,
	}, nil
}

func (c *Container) RunSubscriberAC(ctx context.Context) error {
	return c.acs.Listen(
		ctx,
		c.rqem(c.rcem(c.lem(
			c.aeh.HandleAC,
		))),
	)
}

func (c *Container) RunSubscriberAECR(ctx context.Context) error {
	return c.aecrs.Listen(
		ctx,
		c.rqem(c.rcem(c.lem(
			c.aeh.HandleAECR,
		))),
	)
}

func (c *Container) RunSubscriberAEVR(ctx context.Context) error {
	return c.aevrs.Listen(
		ctx,
		c.rqem(c.rcem(c.lem(
			c.aeh.HandleAEVR,
		))),
	)
}

func (c *Container) RunSubscriberAPRR(ctx context.Context) error {
	return c.aprrs.Listen(
		ctx,
		c.rqem(c.rcem(c.lem(
			c.aeh.HandleAPRR,
		))),
	)
}

func (c *Container) RunEventProcessor1(ctx context.Context) error {
	return c.ep1.Run(ctx)
}

func (c *Container) RunEventProcessor2(ctx context.Context) error {
	return c.ep2.Run(ctx)
}

func (c *Container) Close() error {
	if err := c.mailer.Close(); err != nil {
		return fmt.Errorf("failed to close mailer: %w", err)
	}
	return nil
}
