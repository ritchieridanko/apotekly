package router

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ritchieridanko/apotekly/services/gateway/internal/constants"
	"github.com/ritchieridanko/apotekly/services/gateway/internal/transport/http/handlers"
	"github.com/ritchieridanko/apotekly/services/gateway/internal/transport/http/middlewares"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/libs/jwt"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

type Router struct {
	router *gin.Engine
}

func Init(
	appName,
	clientAddr string,
	j *jwt.JWT,
	l *logger.Logger,
	rlm *middlewares.RateLimiterMiddleware,
	ah *handlers.AuthHandler,
	oah *handlers.OAuthHandler,
	phh *handlers.PharmacyHandler,
	prh *handlers.ProductHandler,
	pih *handlers.ProductImageHandler,
	uh *handlers.UserHandler,
	uah *handlers.AddressHandler,
) *Router {
	r := gin.New()
	r.ContextWithFallback = true

	r.Use(middlewares.CORS(clientAddr))

	r.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(
			http.StatusOK,
			gin.H{
				"status":  http.StatusOK,
				"message": "OK",
			},
		)
	})

	v1 := r.Group(
		"/v1",
		middlewares.Request(l),
		middlewares.Recovery(l),
		otelgin.Middleware(appName),
		middlewares.Logging(clientAddr, l),
	)

	authRequired := middlewares.Auth(j, false)
	authOptional := middlewares.Auth(j, true)

	// Path: /v1/auth
	auth := v1.Group("/auth")
	{
		// Sign Up
		auth.POST("/signup", rlm.LimitByIPAddress("auth:su", 1*time.Minute, 10), ah.SignUp)

		// Sign In
		auth.POST("/signin", rlm.LimitByIPAddress("auth:si", 1*time.Minute, 10), ah.SignIn)

		// Sign Out
		auth.POST("/signout", authRequired, rlm.LimitByAuthID("auth:so", 1*time.Minute, 10), ah.SignOut)

		// Rotate Token
		auth.POST("/refresh", rlm.LimitByIPAddress("auth:r", 1*time.Minute, 20), ah.RotateAuthToken)

		// Path: /v1/auth/email
		email := auth.Group("/email")
		{
			// Check Availability
			email.GET("/available", rlm.LimitByIPAddress("auth:eac", 1*time.Minute, 20), ah.IsEmailAvailable)

			// Path: /v1/auth/email/verification
			verification := email.Group("/verification", authRequired, rlm.LimitByAuthID("auth:ev", 1*time.Minute, 10))
			{
				// Resend
				verification.POST("", ah.ResendVerification)

				// Confirm
				verification.POST("/confirm", ah.VerifyEmail)
			}

			// Path: /v1/auth/email/change
			change := email.Group("/change", authRequired, rlm.LimitByAuthID("auth:ec", 1*time.Minute, 10))
			{
				// Request
				change.POST("", ah.ChangeEmail)

				// Confirm
				change.POST("/confirm", ah.ConfirmEmailChange)
			}
		}

		// Path: /v1/auth/password
		password := auth.Group("/password")
		{
			// Update
			password.PATCH("", authRequired, rlm.LimitByAuthID("auth:pc", 1*time.Minute, 10), ah.ChangePassword)

			// Path: /v1/auth/password/reset
			reset := password.Group("/reset", rlm.LimitByIPAddress("auth:pr", 1*time.Minute, 20))
			{
				// Request
				reset.POST("", ah.ResetPassword)

				// Confirm
				reset.POST("/confirm", ah.ConfirmPasswordReset)

				// Check Validity
				reset.GET("/valid", ah.IsPasswordResetTokenValid)
			}
		}

		// Path: /v1/auth/:provider
		oauth := auth.Group("/:"+constants.URLParamProvider, rlm.LimitByIPAddress("auth:oauth", 1*time.Minute, 20))
		{
			// Authenticate
			oauth.GET("/authenticate", oah.GetAuthURL)

			// Callback
			oauth.GET("/callback", oah.Callback)
		}
	}

	// Path: /v1/pharmacies
	pharmacy := v1.Group("/pharmacies")
	{
		// Create
		pharmacy.POST("", authRequired, rlm.LimitByAuthID("phar:pc", 1*time.Minute, 5), phh.CreatePharmacy)

		// Fetch All
		pharmacy.GET("", rlm.LimitByIPAddress("phar:pfa", 1*time.Minute, 50), authOptional, phh.GetAllPharmacies)

		// Path: /v1/pharmacies/me
		me := pharmacy.Group("/me", authRequired)
		{
			// Fetch
			me.GET("", rlm.LimitByAuthID("phar:me", 1*time.Minute, 50), phh.GetMe)

			// Update
			me.PATCH("", rlm.LimitByAuthID("phar:pu", 1*time.Minute, 20), phh.UpdatePharmacy)

			// Update Avatar
			me.PUT("/avatar", rlm.LimitByAuthID("phar:pau", 1*time.Minute, 10), phh.UpdatePharmacyAvatar)

			// Update Banner
			me.PUT("/banner", rlm.LimitByAuthID("phar:pbu", 1*time.Minute, 10), phh.UpdatePharmacyBanner)
		}

		// Path: /v1/pharmacies/:pharmacy_id
		pharmacyID := pharmacy.Group("/:"+constants.URLParamPharmacyID, authRequired)
		{
			// Verify
			pharmacyID.POST("/verify", rlm.LimitByAuthID("phar:pv", 1*time.Minute, 5), phh.VerifyPharmacy)
		}

		// Path: /v1/pharmacies/s/:pharmacy_slug
		pharmacySlug := pharmacy.Group("/s/:" + constants.URLParamPharmacySlug)
		{
			// Fetch
			pharmacySlug.GET("", rlm.LimitByIPAddress("phar:pfs", 1*time.Minute, 50), phh.GetPharmacyBySlug)

			// Path: /v1/pharmacies/s/:pharmacy_slug/products/s/:product_slug
			productSlug := pharmacySlug.Group("/products/s/:" + constants.URLParamProductSlug)
			{
				// Fetch
				productSlug.GET("", rlm.LimitByIPAddress("prod:pfs", 1*time.Minute, 50), prh.GetProductBySlug)
			}
		}
	}

	// Path: /v1/products
	product := v1.Group("/products")
	{
		// Create
		product.POST("", authRequired, rlm.LimitByAuthID("prod:pc", 1*time.Minute, 5), prh.CreateProduct)

		// Path: /v1/products/:product_id
		productID := product.Group("/:" + constants.URLParamProductID)
		{
			// Update
			productID.PATCH("", authRequired, rlm.LimitByAuthID("prod:pu", 1*time.Minute, 20), prh.UpdateProduct)

			// Delete
			productID.DELETE("", authRequired, rlm.LimitByAuthID("prod:pd", 1*time.Minute, 20), prh.DeleteProduct)

			// Path: /v1/products/:product_id/images
			image := productID.Group("/images")
			{
				// Upload
				image.POST("", authRequired, rlm.LimitByAuthID("prod:pic", 1*time.Minute, 10), pih.UploadProductImages)

				// Fetch All
				image.GET("", rlm.LimitByIPAddress("prod:pifa", 1*time.Minute, 50), pih.GetAllProductImages)

				// Path: /v1/products/:product_id/images/:product_image_id
				imageID := image.Group("/:"+constants.URLParamProductImageID, authRequired)
				{
					// Update
					imageID.PATCH("", rlm.LimitByAuthID("prod:piu", 1*time.Minute, 20), pih.UpdateProductImage)

					// Reorder
					imageID.PUT("/reorder", rlm.LimitByAuthID("prod:pir", 1*time.Minute, 20), pih.ReorderProductImage)

					// Delete
					imageID.DELETE("", rlm.LimitByAuthID("prod:pid", 1*time.Minute, 20), pih.DeleteProductImage)
				}
			}
		}
	}

	// Path: /v1/users
	user := v1.Group("/users")
	{
		// Create
		user.POST("", authRequired, rlm.LimitByAuthID("user:uc", 1*time.Minute, 5), uh.CreateUser)

		// Path: /v1/users/me
		me := user.Group("/me", authRequired)
		{
			// Fetch
			me.GET("", rlm.LimitByAuthID("user:me", 1*time.Minute, 50), uh.GetMe)

			// Update
			me.PATCH("", rlm.LimitByAuthID("user:uu", 1*time.Minute, 20), uh.UpdateUser)

			// Update Avatar
			me.PUT("/avatar", rlm.LimitByAuthID("user:uau", 1*time.Minute, 10), uh.UpdateUserAvatar)

			// Path: /v1/users/me/addresses
			address := me.Group("/addresses", rlm.LimitByAuthID("user:addr", 1*time.Minute, 30))
			{
				// Create
				address.POST("", uah.CreateAddress)

				// Fetch All
				address.GET("", uah.GetAllAddresses)

				// Path: /v1/users/me/addresses/:address_id
				addressID := address.Group("/:" + constants.URLParamAddressID)
				{
					// Update
					addressID.PATCH("", uah.UpdateAddress)

					// Set Primary
					addressID.PUT("/primary", uah.SetPrimaryAddress)

					// Delete
					addressID.DELETE("", uah.DeleteAddress)
				}
			}
		}
	}

	return &Router{router: r}
}

func (r *Router) Router() *gin.Engine {
	return r.router
}
