package usecases

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/ritchieridanko/apotekly/services/pharmacy/internal/clients"
	"github.com/ritchieridanko/apotekly/services/pharmacy/internal/models"
	"github.com/ritchieridanko/apotekly/services/pharmacy/internal/repositories"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/infra/database"
	"github.com/ritchieridanko/apotekly/services/shared/infra/logger"
	"github.com/ritchieridanko/apotekly/services/shared/infra/storage"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"github.com/ritchieridanko/apotekly/services/shared/libs/utils"
	"github.com/ritchieridanko/apotekly/services/shared/libs/validator"
	"go.opentelemetry.io/otel/trace"
)

const (
	maxPharmacyCreationRetries int = 5
	maxPharmacyUpdateRetries   int = 5
	pharmacySlugSuffixBytes    int = 3
)

type PharmacyUsecase interface {
	CreatePharmacy(ctx context.Context, req *models.CreatePharmacyReq) (p *models.Pharmacy, err *ce.Error)
	GetPharmacyID(ctx context.Context, authID uint64) (pharmacyID uuid.UUID, err *ce.Error)
	GetPharmacyIDBySlug(ctx context.Context, slug string) (pharmacyID uuid.UUID, err *ce.Error)
	GetPharmacyStatus(ctx context.Context, authID uint64) (status string, err *ce.Error)
	GetPharmacyStatusAndLocation(ctx context.Context, authID uint64) (status, location string, err *ce.Error)
	GetPharmacyBySlug(ctx context.Context, slug string) (p *models.Pharmacy, err *ce.Error)
	GetMe(ctx context.Context) (p *models.Pharmacy, err *ce.Error)
	GetAllPharmacies(ctx context.Context, req *models.GetAllPharmaciesReq) (pss []models.PharmacySummary, nextCursor string, hasMore bool, err *ce.Error)
	UpdatePharmacy(ctx context.Context, req *models.UpdatePharmacyReq) (p *models.Pharmacy, err *ce.Error)
	UpdatePharmacyAvatar(ctx context.Context, avatarURL string) (p *models.Pharmacy, err *ce.Error)
	UpdatePharmacyBanner(ctx context.Context, bannerURL string) (p *models.Pharmacy, err *ce.Error)
	VerifyPharmacy(ctx context.Context, pharmacyID uuid.UUID) (err *ce.Error)
}

type pharmacyUsecase struct {
	pr         repositories.PharmacyRepository
	ac         clients.AuthClient
	pc         clients.ProductClient
	uc         clients.UserClient
	uac        clients.AddressClient
	transactor *database.Transactor
	storage    *storage.Storage
	validator  *validator.Validator
	tracer     trace.Tracer
}

func NewPharmacyUsecase(
	pr repositories.PharmacyRepository,
	ac clients.AuthClient,
	pc clients.ProductClient,
	uc clients.UserClient,
	uac clients.AddressClient,
	tx *database.Transactor,
	s *storage.Storage,
	v *validator.Validator,
	t trace.Tracer,
) PharmacyUsecase {
	return &pharmacyUsecase{
		pr:         pr,
		ac:         ac,
		pc:         pc,
		uc:         uc,
		uac:        uac,
		transactor: tx,
		storage:    s,
		validator:  v,
		tracer:     t,
	}
}

func (u *pharmacyUsecase) CreatePharmacy(ctx context.Context, req *models.CreatePharmacyReq) (*models.Pharmacy, *ce.Error) {
	ctx, span := u.tracer.Start(ctx, "CreatePharmacy", constants.TraceAttrUsecase)
	defer span.End()

	authCtx := utils.CtxAuth(ctx)
	if authCtx == nil {
		return nil, ce.NewError(
			ce.CodeMissingContextValue,
			ce.MsgInternalServer,
			errors.New("auth missing from context"),
		)
	}

	authIDField := logger.NewField("auth_id", authCtx.AuthID)

	// Data Normalization
	name := strings.TrimSpace(req.Name)
	legalName := utils.TrimSpacePtr(req.LegalName)
	description := utils.TrimSpacePtr(req.Description)
	country := strings.ToLower(strings.TrimSpace(req.Country))
	subdivision1 := utils.ToLowerPtr(utils.TrimSpacePtr(req.Subdivision1))
	subdivision2 := utils.ToLowerPtr(utils.TrimSpacePtr(req.Subdivision2))
	subdivision3 := utils.ToLowerPtr(utils.TrimSpacePtr(req.Subdivision3))
	subdivision4 := utils.ToLowerPtr(utils.TrimSpacePtr(req.Subdivision4))
	street := strings.TrimSpace(req.Street)
	postalCode := strings.ToLower(strings.TrimSpace(req.PostalCode))
	latitude := utils.Round(req.Latitude, constants.CoordinatePrecisionValue)
	longitude := utils.Round(req.Longitude, constants.CoordinatePrecisionValue)
	email := utils.ToLowerPtr(utils.TrimSpacePtr(req.Email))
	phone := utils.TrimSpacePtr(req.Phone)
	website := utils.TrimSpacePtr(req.Website)
	whatsapp := utils.TrimSpacePtr(req.Whatsapp)

	// Data Validation
	if ok, why := u.validator.Name(name, "Name"); !ok {
		return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
	}
	if legalName != nil {
		if ok, why := u.validator.Name(*legalName, "Legal name"); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if description != nil {
		if ok, why := u.validator.Description(*description); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if req.OnlineHours != nil {
		if ok, why := u.validator.OnlineHours(*req.OnlineHours); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if ok, why := u.validator.Country(country, "Country"); !ok {
		return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
	}
	if subdivision1 != nil {
		if ok, why := u.validator.AddrSubdivision(*subdivision1); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if subdivision2 != nil {
		if ok, why := u.validator.AddrSubdivision(*subdivision2); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if subdivision3 != nil {
		if ok, why := u.validator.AddrSubdivision(*subdivision3); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if subdivision4 != nil {
		if ok, why := u.validator.AddrSubdivision(*subdivision4); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if ok, why := u.validator.Name(street, "Street"); !ok {
		return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
	}
	if ok, why := u.validator.PostalCode(postalCode); !ok {
		return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
	}
	if ok, why := u.validator.Latitude(latitude); !ok {
		return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
	}
	if ok, why := u.validator.Longitude(longitude); !ok {
		return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
	}
	if email != nil {
		if ok, why := u.validator.Email(*email); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if phone != nil {
		if ok, why := u.validator.Phone(*phone); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if website != nil {
		if ok, why := u.validator.URL(*website); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if whatsapp != nil {
		if ok, why := u.validator.Phone(*whatsapp); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}

	var p *models.Pharmacy
	err := u.transactor.WithTx(ctx, func(ctx context.Context) *ce.Error {
		for attempt := 0; attempt < maxPharmacyCreationRetries; attempt++ {
			// Slug Generation
			slug, err := utils.Slugify(name, pharmacySlugSuffixBytes)
			if err != nil {
				return ce.NewError(ce.CodeSlugGenerationFailed, ce.MsgInternalServer, err)
			}

			// Pharmacy Creation
			pharmacy, createErr := u.pr.Create(
				ctx,
				&models.CreatePharmacy{
					AuthID:       authCtx.AuthID,
					Name:         name,
					LegalName:    legalName,
					Slug:         slug,
					Description:  description,
					OnlineHours:  req.OnlineHours,
					Country:      country,
					Subdivision1: subdivision1,
					Subdivision2: subdivision2,
					Subdivision3: subdivision3,
					Subdivision4: subdivision4,
					Street:       street,
					PostalCode:   postalCode,
					Latitude:     latitude,
					Longitude:    longitude,
					Email:        email,
					Phone:        phone,
					Website:      website,
					Whatsapp:     whatsapp,
				},
			)
			if createErr != nil && createErr.Code() == ce.CodeSlugAlreadyExists {
				continue
			}
			if createErr != nil {
				return createErr
			}

			// New Role Setting
			if err := u.ac.SetRolePharmacy(ctx, authCtx.AuthID); err != nil {
				if err.Code() == ce.CodeNotFound {
					return ce.NewError(
						ce.CodeAuthNotRegistered,
						ce.MsgInvalidCredentials,
						err.Unwrap(),
						err.Fields()...,
					)
				}
				return err
			}

			p = pharmacy
			return nil
		}

		return ce.NewError(
			ce.CodePharmacyCreationMaxRetriesReached,
			ce.MsgInternalServer,
			errors.New("max retries reached for pharmacy creation"),
		)
	})
	if err != nil {
		return nil, err.Append(authIDField)
	}

	return p, nil
}

func (u *pharmacyUsecase) GetPharmacyID(ctx context.Context, authID uint64) (uuid.UUID, *ce.Error) {
	ctx, span := u.tracer.Start(ctx, "GetPharmacyID", constants.TraceAttrUsecase)
	defer span.End()

	return u.pr.GetID(ctx, authID)
}

func (u *pharmacyUsecase) GetPharmacyIDBySlug(ctx context.Context, slug string) (uuid.UUID, *ce.Error) {
	ctx, span := u.tracer.Start(ctx, "GetPharmacyIDBySlug", constants.TraceAttrUsecase)
	defer span.End()

	return u.pr.GetIDBySlug(ctx, slug)
}

func (u *pharmacyUsecase) GetPharmacyStatus(ctx context.Context, authID uint64) (string, *ce.Error) {
	ctx, span := u.tracer.Start(ctx, "GetPharmacyStatus", constants.TraceAttrUsecase)
	defer span.End()

	return u.pr.GetStatus(ctx, authID)
}

func (u *pharmacyUsecase) GetPharmacyStatusAndLocation(ctx context.Context, authID uint64) (string, string, *ce.Error) {
	ctx, span := u.tracer.Start(ctx, "GetPharmacyStatusAndLocation", constants.TraceAttrUsecase)
	defer span.End()

	return u.pr.GetStatusAndLocation(ctx, authID)
}

func (u *pharmacyUsecase) GetPharmacyBySlug(ctx context.Context, slug string) (*models.Pharmacy, *ce.Error) {
	ctx, span := u.tracer.Start(ctx, "GetPharmacyBySlug", constants.TraceAttrUsecase)
	defer span.End()

	// Data Normalization
	s := strings.ToLower(strings.TrimSpace(slug))

	// Data Validation
	if ok, why := u.validator.Slug(s); !ok {
		return nil, ce.NewError(ce.CodeInvalidParams, why, nil)
	}

	// Pharmacy Fetching
	p, err := u.pr.GetBySlug(ctx, s)
	if err != nil {
		return nil, err
	}
	if p.AvatarKey != nil {
		// Avatar URL Building
		url, err := u.storage.BuildImageURL(*p.AvatarKey)
		if err != nil {
			return nil, ce.NewError(ce.CodeStorageURLBuildingFailed, ce.MsgInternalServer, err)
		}

		p.AvatarURL = &url
	}
	if p.BannerKey != nil {
		// Banner URL Building
		url, err := u.storage.BuildImageURL(*p.BannerKey)
		if err != nil {
			return nil, ce.NewError(ce.CodeStorageURLBuildingFailed, ce.MsgInternalServer, err)
		}

		p.BannerURL = &url
	}
	return p, nil
}

func (u *pharmacyUsecase) GetMe(ctx context.Context) (*models.Pharmacy, *ce.Error) {
	ctx, span := u.tracer.Start(ctx, "PharmacyGetMe", constants.TraceAttrUsecase)
	defer span.End()

	authCtx := utils.CtxAuth(ctx)
	if authCtx == nil {
		return nil, ce.NewError(
			ce.CodeMissingContextValue,
			ce.MsgInternalServer,
			errors.New("auth missing from context"),
		)
	}

	authIDField := logger.NewField("auth_id", authCtx.AuthID)

	// Pharmacy Fetching
	p, err := u.pr.GetByAuthID(ctx, authCtx.AuthID)
	if err != nil {
		return nil, err.Append(authIDField)
	}
	if p.AvatarKey != nil {
		// Avatar URL Building
		url, err := u.storage.BuildImageURL(*p.AvatarKey)
		if err != nil {
			return nil, ce.NewError(ce.CodeStorageURLBuildingFailed, ce.MsgInternalServer, err)
		}

		p.AvatarURL = &url
	}
	if p.BannerKey != nil {
		// Banner URL Building
		url, err := u.storage.BuildImageURL(*p.BannerKey)
		if err != nil {
			return nil, ce.NewError(ce.CodeStorageURLBuildingFailed, ce.MsgInternalServer, err)
		}

		p.BannerURL = &url
	}
	return p, nil
}

func (u *pharmacyUsecase) GetAllPharmacies(ctx context.Context, req *models.GetAllPharmaciesReq) ([]models.PharmacySummary, string, bool, *ce.Error) {
	ctx, span := u.tracer.Start(ctx, "GetAllPharmacies", constants.TraceAttrUsecase)
	defer span.End()

	authCtx := utils.CtxAuth(ctx)

	// Data Normalization
	latitude := utils.RoundPtr(req.Latitude, constants.CoordinatePrecisionValue)
	longitude := utils.RoundPtr(req.Longitude, constants.CoordinatePrecisionValue)
	cursor := utils.TrimSpacePtr(req.Cursor)

	// Data Validation
	if latitude != nil && longitude != nil {
		if ok, why := u.validator.Latitude(*latitude); !ok {
			return nil, "", false, ce.NewError(ce.CodeInvalidParams, why, nil)
		}
		if ok, why := u.validator.Longitude(*longitude); !ok {
			return nil, "", false, ce.NewError(ce.CodeInvalidParams, why, nil)
		}
	}

	limit := req.Limit
	if limit < 1 {
		limit = constants.PageDefaultLimitPharmacy
	} else if limit > constants.PageMaxLimitPharmacy {
		limit = constants.PageMaxLimitPharmacy
	}

	var pc *models.PharmacyCursor
	if cursor != nil {
		// Cursor Decoding
		c, err := utils.DecodeCursor[models.PharmacyCursor](*cursor)
		if err != nil {
			return nil, "", false, ce.NewError(ce.CodeCursorDecodingFailed, ce.MsgInternalServer, err)
		}

		pc = c
	}

	var location *string
	if (latitude == nil || longitude == nil) && authCtx != nil {
		// Primary Address Location Fetching
		loc, err := u.uac.GetPrimaryAddressLocation(ctx, authCtx.AuthID)
		if err != nil && err.Code() != ce.CodeNotFound {
			return nil, "", false, err
		}
		if loc != "" {
			location = &loc
		}
	}

	// All Pharmacies Fetching
	return u.pr.GetAll(
		ctx,
		&models.GetAllPharmacies{
			Latitude:  latitude,
			Longitude: longitude,
			Location:  location,

			PharmacyCursor: pc,
			Limit:          limit,
		},
	)
}

func (u *pharmacyUsecase) UpdatePharmacy(ctx context.Context, req *models.UpdatePharmacyReq) (*models.Pharmacy, *ce.Error) {
	ctx, span := u.tracer.Start(ctx, "UpdatePharmacy", constants.TraceAttrUsecase)
	defer span.End()

	authCtx := utils.CtxAuth(ctx)
	if authCtx == nil {
		return nil, ce.NewError(
			ce.CodeMissingContextValue,
			ce.MsgInternalServer,
			errors.New("auth missing from context"),
		)
	}

	authIDField := logger.NewField("auth_id", authCtx.AuthID)

	// Data Normalization
	name := utils.TrimSpacePtr(req.Name)
	legalName := utils.TrimSpacePtr(req.LegalName)
	description := utils.TrimSpacePtr(req.Description)
	country := utils.ToLowerPtr(utils.TrimSpacePtr(req.Country))
	subdivision1 := utils.ToLowerPtr(utils.TrimSpacePtr(req.Subdivision1))
	subdivision2 := utils.ToLowerPtr(utils.TrimSpacePtr(req.Subdivision2))
	subdivision3 := utils.ToLowerPtr(utils.TrimSpacePtr(req.Subdivision3))
	subdivision4 := utils.ToLowerPtr(utils.TrimSpacePtr(req.Subdivision4))
	street := utils.TrimSpacePtr(req.Street)
	postalCode := utils.ToLowerPtr(utils.TrimSpacePtr(req.PostalCode))
	latitude := utils.RoundPtr(req.Latitude, constants.CoordinatePrecisionValue)
	longitude := utils.RoundPtr(req.Longitude, constants.CoordinatePrecisionValue)
	email := utils.ToLowerPtr(utils.TrimSpacePtr(req.Email))
	phone := utils.TrimSpacePtr(req.Phone)
	website := utils.TrimSpacePtr(req.Website)
	whatsapp := utils.TrimSpacePtr(req.Whatsapp)

	// Data Validation
	if name != nil {
		if ok, why := u.validator.Name(*name, "Name"); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if legalName != nil {
		if ok, why := u.validator.Name(*legalName, "Legal name"); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if description != nil {
		if ok, why := u.validator.Description(*description); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if req.OnlineHours != nil {
		if ok, why := u.validator.OnlineHours(*req.OnlineHours); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if country != nil {
		if ok, why := u.validator.Country(*country, "Country"); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if subdivision1 != nil {
		if ok, why := u.validator.AddrSubdivision(*subdivision1); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if subdivision2 != nil {
		if ok, why := u.validator.AddrSubdivision(*subdivision2); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if subdivision3 != nil {
		if ok, why := u.validator.AddrSubdivision(*subdivision3); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if subdivision4 != nil {
		if ok, why := u.validator.AddrSubdivision(*subdivision4); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if street != nil {
		if ok, why := u.validator.Name(*street, "Street"); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if postalCode != nil {
		if ok, why := u.validator.PostalCode(*postalCode); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if (latitude != nil && longitude == nil) || (latitude == nil && longitude != nil) {
		return nil, ce.NewError(ce.CodeInvalidPayload, ce.MsgLatAndLonRequired, nil, authIDField)
	}
	if latitude != nil {
		if ok, why := u.validator.Latitude(*latitude); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if longitude != nil {
		if ok, why := u.validator.Longitude(*longitude); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if email != nil {
		if ok, why := u.validator.Email(*email); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if phone != nil {
		if ok, why := u.validator.Phone(*phone); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if website != nil {
		if ok, why := u.validator.URL(*website); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}
	if whatsapp != nil {
		if ok, why := u.validator.Phone(*whatsapp); !ok {
			return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authIDField)
		}
	}

	var p *models.Pharmacy
	err := u.transactor.WithTx(ctx, func(ctx context.Context) *ce.Error {
		for attempt := 0; attempt < maxPharmacyUpdateRetries; attempt++ {
			var slug *string
			if name != nil {
				// Slug Generation
				s, err := utils.Slugify(*name, pharmacySlugSuffixBytes)
				if err != nil {
					return ce.NewError(ce.CodeSlugGenerationFailed, ce.MsgInternalServer, err)
				}

				slug = &s
			}

			// Pharmacy Update
			pharmacy, err := u.pr.Update(
				ctx,
				authCtx.AuthID,
				&models.UpdatePharmacy{
					Name:         name,
					LegalName:    legalName,
					Slug:         slug,
					Description:  description,
					OnlineHours:  req.OnlineHours,
					Country:      country,
					Subdivision1: subdivision1,
					Subdivision2: subdivision2,
					Subdivision3: subdivision3,
					Subdivision4: subdivision4,
					Street:       street,
					PostalCode:   postalCode,
					Latitude:     latitude,
					Longitude:    longitude,
					Email:        email,
					Phone:        phone,
					Website:      website,
					Whatsapp:     whatsapp,
				},
			)
			if err != nil && err.Code() == ce.CodeSlugAlreadyExists {
				continue
			}
			if err != nil {
				return err
			}
			if pharmacy.AvatarKey != nil {
				// Avatar URL Building
				url, err := u.storage.BuildImageURL(*pharmacy.AvatarKey)
				if err != nil {
					return ce.NewError(ce.CodeStorageURLBuildingFailed, ce.MsgInternalServer, err)
				}

				pharmacy.AvatarURL = &url
			}
			if pharmacy.BannerKey != nil {
				// Banner URL Building
				url, err := u.storage.BuildImageURL(*pharmacy.BannerKey)
				if err != nil {
					return ce.NewError(ce.CodeStorageURLBuildingFailed, ce.MsgInternalServer, err)
				}

				pharmacy.BannerURL = &url
			}

			if latitude != nil && longitude != nil {
				// Product Locations Update
				err := u.pc.UpdateProductLocations(
					ctx,
					&models.UpdateProductLocationsReq{
						PharmacyID: pharmacy.ID,

						Latitude:  *latitude,
						Longitude: *longitude,
					},
				)
				if err != nil {
					return err
				}
			}

			p = pharmacy
			return nil
		}

		return ce.NewError(
			ce.CodePharmacyUpdateMaxRetriesReached,
			ce.MsgInternalServer,
			errors.New("max retries reached for pharmacy update"),
		)
	})
	if err != nil {
		return nil, err.Append(authIDField)
	}

	return p, nil
}

func (u *pharmacyUsecase) UpdatePharmacyAvatar(ctx context.Context, avatarURL string) (*models.Pharmacy, *ce.Error) {
	ctx, span := u.tracer.Start(ctx, "UpdatePharmacyAvatar", constants.TraceAttrUsecase)
	defer span.End()

	authCtx := utils.CtxAuth(ctx)
	if authCtx == nil {
		return nil, ce.NewError(
			ce.CodeMissingContextValue,
			ce.MsgInternalServer,
			errors.New("auth missing from context"),
		)
	}
	if authCtx.PharmacyID == nil {
		return nil, ce.NewError(
			ce.CodeMissingContextValue,
			ce.MsgInternalServer,
			errors.New("pharmacy_id missing from auth context"),
		)
	}

	authFields := []logger.Field{
		logger.NewField("auth_id", authCtx.AuthID),
		logger.NewField("pharmacy_id", authCtx.PharmacyID.String()),
	}

	// Data Normalization
	url := strings.TrimSpace(avatarURL)

	// Data Validation
	if ok, why := u.validator.StorageURL(url); !ok {
		return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authFields...)
	}

	// URL Public ID Extraction
	publicID, err := u.storage.ExtractPublicID(url, constants.StorageFilePathTempImages)
	if err != nil {
		return nil, ce.NewError(
			ce.CodeInvalidPayload,
			ce.MsgInvalidPayload,
			err,
			authFields...,
		)
	}

	// Image File Renaming
	res, err := u.storage.Rename(
		ctx,
		publicID,
		"pharmacies/avatars/"+authCtx.PharmacyID.String(),
		true,
		true,
	)
	if err != nil {
		return nil, ce.NewError(
			ce.CodeStorageFileRenamingFailed,
			ce.MsgInternalServer,
			err,
			authFields...,
		)
	}

	// Pharmacy Avatar Update
	p, updateErr := u.pr.UpdateAvatarKey(ctx, authCtx.AuthID, res.PublicID)
	if updateErr != nil {
		return nil, updateErr.Append(authFields...)
	}
	if p.AvatarKey != nil {
		// Avatar URL Building
		url, err := u.storage.BuildImageURL(*p.AvatarKey)
		if err != nil {
			return nil, ce.NewError(ce.CodeStorageURLBuildingFailed, ce.MsgInternalServer, err)
		}

		p.AvatarURL = &url
	}
	if p.BannerKey != nil {
		// Banner URL Building
		url, err := u.storage.BuildImageURL(*p.BannerKey)
		if err != nil {
			return nil, ce.NewError(ce.CodeStorageURLBuildingFailed, ce.MsgInternalServer, err)
		}

		p.BannerURL = &url
	}

	return p, nil
}

func (u *pharmacyUsecase) UpdatePharmacyBanner(ctx context.Context, bannerURL string) (*models.Pharmacy, *ce.Error) {
	ctx, span := u.tracer.Start(ctx, "UpdatePharmacyBanner", constants.TraceAttrUsecase)
	defer span.End()

	authCtx := utils.CtxAuth(ctx)
	if authCtx == nil {
		return nil, ce.NewError(
			ce.CodeMissingContextValue,
			ce.MsgInternalServer,
			errors.New("auth missing from context"),
		)
	}
	if authCtx.PharmacyID == nil {
		return nil, ce.NewError(
			ce.CodeMissingContextValue,
			ce.MsgInternalServer,
			errors.New("pharmacy_id missing from auth context"),
		)
	}

	authFields := []logger.Field{
		logger.NewField("auth_id", authCtx.AuthID),
		logger.NewField("pharmacy_id", authCtx.PharmacyID.String()),
	}

	// Data Normalization
	url := strings.TrimSpace(bannerURL)

	// Data Validation
	if ok, why := u.validator.StorageURL(url); !ok {
		return nil, ce.NewError(ce.CodeInvalidPayload, why, nil, authFields...)
	}

	// URL Public ID Extraction
	publicID, err := u.storage.ExtractPublicID(url, constants.StorageFilePathTempImages)
	if err != nil {
		return nil, ce.NewError(
			ce.CodeInvalidPayload,
			ce.MsgInvalidPayload,
			err,
			authFields...,
		)
	}

	// Image File Renaming
	res, err := u.storage.Rename(
		ctx,
		publicID,
		"pharmacies/banners/"+authCtx.PharmacyID.String(),
		true,
		true,
	)
	if err != nil {
		return nil, ce.NewError(
			ce.CodeStorageFileRenamingFailed,
			ce.MsgInternalServer,
			err,
			authFields...,
		)
	}

	// Pharmacy Banner Update
	p, updateErr := u.pr.UpdateBannerKey(ctx, authCtx.AuthID, res.PublicID)
	if updateErr != nil {
		return nil, updateErr.Append(authFields...)
	}
	if p.AvatarKey != nil {
		// Avatar URL Building
		url, err := u.storage.BuildImageURL(*p.AvatarKey)
		if err != nil {
			return nil, ce.NewError(ce.CodeStorageURLBuildingFailed, ce.MsgInternalServer, err)
		}

		p.AvatarURL = &url
	}
	if p.BannerKey != nil {
		// Banner URL Building
		url, err := u.storage.BuildImageURL(*p.BannerKey)
		if err != nil {
			return nil, ce.NewError(ce.CodeStorageURLBuildingFailed, ce.MsgInternalServer, err)
		}

		p.BannerURL = &url
	}

	return p, nil
}

func (u *pharmacyUsecase) VerifyPharmacy(ctx context.Context, pharmacyID uuid.UUID) *ce.Error {
	ctx, span := u.tracer.Start(ctx, "VerifyPharmacy", constants.TraceAttrUsecase)
	defer span.End()

	authCtx := utils.CtxAuth(ctx)
	if authCtx == nil {
		return ce.NewError(
			ce.CodeMissingContextValue,
			ce.MsgInternalServer,
			errors.New("auth missing from context"),
		)
	}

	authIDField := logger.NewField("auth_id", authCtx.AuthID)

	// User ID Fetching
	userID, err := u.uc.GetUserID(ctx, authCtx.AuthID)
	if err != nil && err.Code() == ce.CodeNotFound {
		return ce.NewError(
			ce.CodeAuthNotRegistered,
			ce.MsgInvalidCredentials,
			err.Unwrap(),
			err.Append(
				authIDField,
			).Fields()...,
		)
	}
	if err != nil {
		return err.Append(authIDField)
	}

	// Pharmacy Status Update
	err = u.pr.SetVerified(
		ctx,
		pharmacyID,
		&models.SetPharmacyVerified{
			VerifiedBy: userID,
			Status:     constants.PharmacyStatusActive,
		},
	)
	if err != nil {
		return err.Append(authIDField)
	}

	return nil
}
