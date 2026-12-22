package di

import (
	"github.com/ritchieridanko/apotekly/services/gateway/configs"
	"github.com/ritchieridanko/apotekly/services/gateway/internal/clients"
	"github.com/ritchieridanko/apotekly/services/gateway/internal/infra"
	"github.com/ritchieridanko/apotekly/services/gateway/internal/repositories/cache"
	"github.com/ritchieridanko/apotekly/services/gateway/internal/transport/http/handlers"
	"github.com/ritchieridanko/apotekly/services/gateway/internal/transport/http/middlewares"
	"github.com/ritchieridanko/apotekly/services/gateway/internal/transport/http/router"
	"github.com/ritchieridanko/apotekly/services/gateway/internal/transport/http/server"
	infcc "github.com/ritchieridanko/apotekly/services/shared/infra/cache"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/libs/cookie"
	"github.com/ritchieridanko/apotekly/services/shared/libs/jwt"
	"github.com/ritchieridanko/apotekly/services/shared/libs/validator"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

type Container struct {
	config *configs.Config
	cache  *infcc.Cache
	logger *logger.Logger
	tracer trace.Tracer

	ac  clients.AuthClient
	oac clients.OAuthClient
	phc clients.PharmacyClient
	prc clients.ProductClient
	pic clients.ProductImageClient
	uc  clients.UserClient
	uac clients.AddressClient

	rlcc cache.RateLimiterCache

	cookie    *cookie.Cookie
	jwt       *jwt.JWT
	validator *validator.Validator

	ah  *handlers.AuthHandler
	oah *handlers.OAuthHandler
	phh *handlers.PharmacyHandler
	prh *handlers.ProductHandler
	pih *handlers.ProductImageHandler
	uh  *handlers.UserHandler
	uah *handlers.AddressHandler

	rlm *middlewares.RateLimiterMiddleware

	router *router.Router
	server *server.Server
}

func Init(cfg *configs.Config, inf *infra.Infra) *Container {
	// Infra
	cc := infcc.NewCache(inf.Cache())
	l := logger.NewLogger(inf.Logger())
	t := otel.Tracer(cfg.App.Name)

	// Clients
	ac := clients.NewAuthClient(inf.AuthService().AuthClient(), t)
	oac := clients.NewOAuthClient(inf.AuthService().OAuthClient(), t)
	phc := clients.NewPharmacyClient(inf.PharmacyService().PharmacyClient(), t)
	prc := clients.NewProductClient(inf.ProductService().ProductClient(), t)
	pic := clients.NewProductImageClient(inf.ProductService().ProductImageClient(), t)
	uc := clients.NewUserClient(inf.UserService().UserClient(), t)
	uac := clients.NewAddressClient(inf.UserService().AddressClient(), t)

	// Caches
	rlcc := cache.NewRateLimiterCache(cc, t)

	// Utils
	c := cookie.Init(cfg.App.Env, "")
	j := jwt.Init(cfg.JWT.Secret, cfg.JWT.Secret, cfg.JWT.Duration)
	v := validator.Init()

	// Handlers
	ah := handlers.NewAuthHandler(ac, v, c)
	oah := handlers.NewOAuthHandler(cfg.Client.Addr, oac, v, c)
	phh := handlers.NewPharmacyHandler(phc, ac, c, l)
	prh := handlers.NewProductHandler(prc)
	pih := handlers.NewProductImageHandler(pic)
	uh := handlers.NewUserHandler(uc)
	uah := handlers.NewAddressHandler(uac)

	// Middlewares
	rlm := middlewares.NewRateLimiterMiddleware(rlcc, l)

	// Router
	r := router.Init(cfg.App.Name, cfg.Client.Addr, j, l, rlm, ah, oah, phh, prh, pih, uh, uah)

	// Server
	srv := server.Init(&cfg.Server, r, l)

	return &Container{
		config:    cfg,
		cache:     cc,
		logger:    l,
		tracer:    t,
		ac:        ac,
		oac:       oac,
		phc:       phc,
		prc:       prc,
		pic:       pic,
		uc:        uc,
		uac:       uac,
		rlcc:      rlcc,
		cookie:    c,
		jwt:       j,
		validator: v,
		ah:        ah,
		oah:       oah,
		phh:       phh,
		prh:       prh,
		pih:       pih,
		uh:        uh,
		uah:       uah,
		rlm:       rlm,
		router:    r,
		server:    srv,
	}
}

func (c *Container) Server() *server.Server {
	return c.server
}
