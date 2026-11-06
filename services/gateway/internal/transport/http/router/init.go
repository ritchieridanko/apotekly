package router

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ritchieridanko/apotekly/services/gateway/internal/transport/http/handlers"
	"github.com/ritchieridanko/apotekly/services/gateway/internal/transport/http/middlewares"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/utils/jwt"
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

	// Path: /v1/auth
	auth := v1.Group("/auth")
	{
		// Sign Up
		auth.POST("/signup", rlm.LimitByIPAddress("auth:su", 1*time.Minute, 10), ah.SignUp)

		// Sign In
		auth.POST("/signin", rlm.LimitByIPAddress("auth:si", 1*time.Minute, 10), ah.SignIn)

		// Sign Out
		auth.POST("/signout", middlewares.Auth(j), rlm.LimitByAuthID("auth:so", 1*time.Minute, 10), ah.SignOut)

		// Rotate Token
		auth.POST("/refresh", rlm.LimitByIPAddress("auth:r", 1*time.Minute, 20), ah.RotateAuthToken)

		// Path: /v1/auth/email
		email := auth.Group("/email")
		{
			// Check Availability
			email.GET("/available", rlm.LimitByIPAddress("auth:eac", 1*time.Minute, 20), ah.IsEmailAvailable)

			// Path: /v1/auth/email/verification
			verification := email.Group("/verification", middlewares.Auth(j), rlm.LimitByAuthID("auth:ev", 1*time.Minute, 10))
			{
				// Resend
				verification.POST("", ah.ResendVerification)

				// Confirm
				verification.POST("/confirm", ah.VerifyEmail)
			}

			// Path: /v1/auth/email/change
			change := email.Group("/change", middlewares.Auth(j), rlm.LimitByAuthID("auth:ec", 1*time.Minute, 10))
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
			password.PATCH("", middlewares.Auth(j), rlm.LimitByAuthID("auth:pc", 1*time.Minute, 10), ah.ChangePassword)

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
		pharmacy.POST("", middlewares.Auth(j), rlm.LimitByAuthID("phar:pc", 1*time.Minute, 5), phh.CreatePharmacy)

		// Fetch All
		pharmacy.GET("", rlm.LimitByIPAddress("phar:pfa", 1*time.Minute, 50), middlewares.AuthOptional(j), phh.GetAllPharmacies)

		// Path: /v1/pharmacies/me
		me := pharmacy.Group("/me", middlewares.Auth(j))
		{
			// Fetch
			me.GET("", rlm.LimitByAuthID("phar:me", 1*time.Minute, 50), phh.GetMe)

			// Update
			me.PATCH("", rlm.LimitByAuthID("phar:pu", 1*time.Minute, 20), phh.UpdatePharmacy)

			// Update Profile Picture
			me.PUT("/profile-picture", rlm.LimitByAuthID("phar:ppu", 1*time.Minute, 10), phh.UpdateProfilePicture)

			// Update Profile Banner
			me.PUT("/profile-banner", rlm.LimitByAuthID("phar:pbu", 1*time.Minute, 10), phh.UpdateProfileBanner)
		}

		// Path: /v1/pharmacies/:pharmacy_id
		pharmacyID := pharmacy.Group("/:" + constants.URLParamPharmacyID)
		{
			// Fetch
			pharmacyID.GET("", rlm.LimitByIPAddress("phar:pfid", 1*time.Minute, 50), phh.GetPharmacyByID)

			// Verify
			pharmacyID.POST("/verify", middlewares.Auth(j), rlm.LimitByAuthID("phar:pv", 1*time.Minute, 5), phh.VerifyPharmacy)
		}
	}

	// Path: /v1/products
	product := v1.Group("/products")
	{
		// Create
		product.POST("", middlewares.Auth(j), rlm.LimitByAuthID("prod:pc", 1*time.Minute, 5), prh.CreateProduct)

		// Path: /v1/products/:product_id
		productID := product.Group("/:" + constants.URLParamProductID)
		{
			// Fetch
			productID.GET("", rlm.LimitByIPAddress("prod:pfid", 1*time.Minute, 50), prh.GetProductByID)

			// Update
			productID.PATCH("", middlewares.Auth(j), rlm.LimitByAuthID("prod:pu", 1*time.Minute, 20), prh.UpdateProduct)

			// Delete
			productID.DELETE("", middlewares.Auth(j), rlm.LimitByAuthID("prod:pd", 1*time.Minute, 20), prh.DeleteProduct)

			// Path: /v1/products/:product_id/images
			image := productID.Group("/images")
			{
				// Upload
				image.POST("", middlewares.Auth(j), rlm.LimitByAuthID("prod:pic", 1*time.Minute, 10), pih.UploadProductImages)

				// Fetch All
				image.GET("", rlm.LimitByIPAddress("prod:pifa", 1*time.Minute, 50), pih.GetAllProductImages)

				// Path: /v1/products/:product_id/images/:product_image_id
				imageID := image.Group("/:"+constants.URLParamProductImageID, middlewares.Auth(j))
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
		user.POST("", middlewares.Auth(j), rlm.LimitByAuthID("user:uc", 1*time.Minute, 5), uh.CreateUser)

		// Path: /v1/users/me
		me := user.Group("/me", middlewares.Auth(j))
		{
			// Fetch
			me.GET("", rlm.LimitByAuthID("user:me", 1*time.Minute, 50), uh.GetMe)

			// Update
			me.PATCH("", rlm.LimitByAuthID("user:uu", 1*time.Minute, 20), uh.UpdateUser)

			// Update Profile Picture
			me.PUT("/profile-picture", rlm.LimitByAuthID("user:ppu", 1*time.Minute, 10), uh.UpdateProfilePicture)

			// Update Profile Banner
			me.PUT("/profile-banner", rlm.LimitByAuthID("user:pbu", 1*time.Minute, 10), uh.UpdateProfileBanner)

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
