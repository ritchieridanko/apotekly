package infra

import (
	"fmt"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/ritchieridanko/apotekly/services/product/configs"
	"github.com/ritchieridanko/apotekly/services/shared/infra/cache"
	"github.com/ritchieridanko/apotekly/services/shared/infra/database"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/infra/services"
	"github.com/ritchieridanko/apotekly/services/shared/infra/storage"
	"github.com/ritchieridanko/apotekly/services/shared/infra/tracer"
	"go.uber.org/zap"
)

type Infra struct {
	config   *configs.Config
	cache    *redis.Client
	database *pgxpool.Pool
	logger   *zap.Logger
	storage  *cloudinary.Cloudinary
	tracer   *tracer.Tracer
	ps       *services.PharmacyService
}

func Init(cfg *configs.Config) (*Infra, error) {
	l, err := logger.Init(cfg.App.Env)
	if err != nil {
		return nil, err
	}

	cc, err := cache.Init(&cfg.Cache, l)
	if err != nil {
		return nil, err
	}

	db, err := database.Init(&cfg.Database, l)
	if err != nil {
		return nil, err
	}

	s, err := storage.Init(&cfg.Storage, l)
	if err != nil {
		return nil, err
	}

	t, err := tracer.Init(cfg.App.Env, cfg.App.Name, cfg.Tracer.Addr, l)
	if err != nil {
		return nil, err
	}

	// Services
	ps, err := services.NewPharmacyService(&cfg.Service.Pharmacy, l)
	if err != nil {
		return nil, err
	}

	return &Infra{
		config:   cfg,
		cache:    cc,
		database: db,
		logger:   l,
		storage:  s,
		tracer:   t,
		ps:       ps,
	}, nil
}

func (i *Infra) Cache() *redis.Client {
	return i.cache
}

func (i *Infra) Database() *pgxpool.Pool {
	return i.database
}

func (i *Infra) Logger() *zap.Logger {
	return i.logger
}

func (i *Infra) Storage() *cloudinary.Cloudinary {
	return i.storage
}

func (i *Infra) PharmacyService() *services.PharmacyService {
	return i.ps
}

func (i *Infra) Close() error {
	if err := i.cache.Close(); err != nil {
		return fmt.Errorf("failed to close cache: %w", err)
	}
	if err := i.logger.Sync(); err != nil {
		return fmt.Errorf("failed to close logger: %w", err)
	}
	if err := i.tracer.Shutdown(); err != nil {
		return fmt.Errorf("failed to close tracer: %w", err)
	}
	if err := i.ps.Close(); err != nil {
		return fmt.Errorf("failed to close pharmacy service connection: %w", err)
	}

	i.database.Close()
	return nil
}
