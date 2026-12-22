package di

import (
	"github.com/ritchieridanko/apotekly/services/product/configs"
	"github.com/ritchieridanko/apotekly/services/product/internal/clients"
	"github.com/ritchieridanko/apotekly/services/product/internal/infra"
	"github.com/ritchieridanko/apotekly/services/product/internal/repositories"
	"github.com/ritchieridanko/apotekly/services/product/internal/repositories/cache"
	"github.com/ritchieridanko/apotekly/services/product/internal/repositories/database"
	"github.com/ritchieridanko/apotekly/services/product/internal/transport/rpc/handlers"
	"github.com/ritchieridanko/apotekly/services/product/internal/transport/rpc/server"
	"github.com/ritchieridanko/apotekly/services/product/internal/usecases"
	infcc "github.com/ritchieridanko/apotekly/services/shared/infra/cache"
	infdb "github.com/ritchieridanko/apotekly/services/shared/infra/database"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/infra/storage"
	"github.com/ritchieridanko/apotekly/services/shared/libs/validator"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

type Container struct {
	config     *configs.Config
	cache      *infcc.Cache
	database   *infdb.Database
	transactor *infdb.Transactor
	logger     *logger.Logger
	storage    *storage.Storage
	tracer     trace.Tracer

	pcl clients.PharmacyClient

	pcc cache.PharmacyCache

	pdb  database.ProductDatabase
	pidb database.ProductImageDatabase

	pr  repositories.ProductRepository
	pir repositories.ProductImageRepository

	validator *validator.Validator

	pu  usecases.ProductUsecase
	piu usecases.ProductImageUsecase

	ph  *handlers.ProductHandler
	pih *handlers.ProductImageHandler

	server *server.Server
}

func Init(cfg *configs.Config, inf *infra.Infra) *Container {
	// Infra
	cc := infcc.NewCache(inf.Cache())
	db := infdb.NewDatabase(inf.Database())
	tx := infdb.NewTransactor(inf.Database())
	l := logger.NewLogger(inf.Logger())
	s := storage.NewStorage(inf.Storage(), l)
	t := otel.Tracer(cfg.App.Name)

	// Clients
	pcl := clients.NewPharmacyClient(inf.PharmacyService().PharmacyClient(), t)

	// Caches
	pcc := cache.NewPharmacyCache(cc, t)

	// Databases
	pdb := database.NewProductDatabase(db, t)
	pidb := database.NewProductImageDatabase(db, t)

	// Repositories
	pr := repositories.NewProductRepository(pdb)
	pir := repositories.NewProductImageRepository(pidb)

	// Libs
	v := validator.Init()

	// Usecases
	piu := usecases.NewProductImageUsecase(int64(cfg.Image.Product.MaxTotal), pr, pir, pcl, tx, s, v, l, t)
	pu := usecases.NewProductUsecase(piu, pr, pcc, pcl, tx, v, l, t)

	// Handlers
	ph := handlers.NewProductHandler(pu)
	pih := handlers.NewProductImageHandler(piu)

	// Server
	srv := server.Init(&cfg.Server, l, ph, pih)

	return &Container{
		config:     cfg,
		cache:      cc,
		database:   db,
		transactor: tx,
		logger:     l,
		storage:    s,
		tracer:     t,
		pcl:        pcl,
		pcc:        pcc,
		pdb:        pdb,
		pidb:       pidb,
		pr:         pr,
		pir:        pir,
		validator:  v,
		pu:         pu,
		piu:        piu,
		ph:         ph,
		pih:        pih,
		server:     srv,
	}
}

func (c *Container) Server() *server.Server {
	return c.server
}
