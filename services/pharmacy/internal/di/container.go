package di

import (
	"github.com/ritchieridanko/apotekly/services/pharmacy/configs"
	"github.com/ritchieridanko/apotekly/services/pharmacy/internal/clients"
	"github.com/ritchieridanko/apotekly/services/pharmacy/internal/infra"
	"github.com/ritchieridanko/apotekly/services/pharmacy/internal/repositories"
	"github.com/ritchieridanko/apotekly/services/pharmacy/internal/repositories/database"
	"github.com/ritchieridanko/apotekly/services/pharmacy/internal/transport/rpc/handlers"
	"github.com/ritchieridanko/apotekly/services/pharmacy/internal/transport/rpc/server"
	"github.com/ritchieridanko/apotekly/services/pharmacy/internal/usecases"
	infdb "github.com/ritchieridanko/apotekly/services/shared/infra/database"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/infra/storage"
	"github.com/ritchieridanko/apotekly/services/shared/libs/validator"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

type Container struct {
	config     *configs.Config
	database   *infdb.Database
	transactor *infdb.Transactor
	logger     *logger.Logger
	storage    *storage.Storage
	tracer     trace.Tracer

	ac  clients.AuthClient
	pc  clients.ProductClient
	uc  clients.UserClient
	uac clients.AddressClient

	pdb database.PharmacyDatabase

	pr repositories.PharmacyRepository

	validator *validator.Validator

	pu usecases.PharmacyUsecase

	ph *handlers.PharmacyHandler

	server *server.Server
}

func Init(cfg *configs.Config, inf *infra.Infra) *Container {
	// Infra
	db := infdb.NewDatabase(inf.Database())
	tx := infdb.NewTransactor(inf.Database())
	l := logger.NewLogger(inf.Logger())
	s := storage.NewStorage(inf.Storage(), l)
	t := otel.Tracer(cfg.App.Name)

	// Clients
	ac := clients.NewAuthClient(inf.AuthService().AuthClient(), t)
	pc := clients.NewProductClient(inf.ProductService().ProductClient(), t)
	uc := clients.NewUserClient(inf.UserService().UserClient(), t)
	uac := clients.NewAddressClient(inf.UserService().AddressClient(), t)

	// Databases
	pdb := database.NewPharmacyDatabase(db, t)

	// Repositories
	pr := repositories.NewPharmacyRepository(pdb)

	// Libs
	v := validator.Init()

	// Usecases
	pu := usecases.NewPharmacyUsecase(pr, ac, pc, uc, uac, tx, s, v, t)

	// Handlers
	ph := handlers.NewPharmacyHandler(pu)

	// Server
	srv := server.Init(&cfg.Server, l, ph)

	return &Container{
		config:     cfg,
		database:   db,
		transactor: tx,
		logger:     l,
		storage:    s,
		tracer:     t,
		ac:         ac,
		pc:         pc,
		uc:         uc,
		uac:        uac,
		pdb:        pdb,
		pr:         pr,
		validator:  v,
		pu:         pu,
		ph:         ph,
		server:     srv,
	}
}

func (c *Container) Server() *server.Server {
	return c.server
}
