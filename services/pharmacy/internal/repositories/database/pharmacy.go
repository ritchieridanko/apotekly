package database

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/ritchieridanko/apotekly/services/pharmacy/internal/models"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	db "github.com/ritchieridanko/apotekly/services/shared/infra/database"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"github.com/ritchieridanko/apotekly/services/shared/libs/utils"
	"go.opentelemetry.io/otel/trace"
)

type PharmacyDatabase interface {
	Create(ctx context.Context, data *models.CreatePharmacy) (p *models.Pharmacy, err *ce.Error)
	GetID(ctx context.Context, authID uint64) (pharmacyID uuid.UUID, err *ce.Error)
	GetIDBySlug(ctx context.Context, slug string) (pharmacyID uuid.UUID, err *ce.Error)
	GetStatus(ctx context.Context, authID uint64) (status string, err *ce.Error)
	GetStatusAndLocation(ctx context.Context, authID uint64) (status, location string, err *ce.Error)
	GetBySlug(ctx context.Context, slug string) (p *models.Pharmacy, err *ce.Error)
	GetByAuthID(ctx context.Context, authID uint64) (p *models.Pharmacy, err *ce.Error)
	GetAll(ctx context.Context, params *models.GetAllPharmacies) (pss []models.PharmacySummary, nextCursor string, hasMore bool, err *ce.Error)
	Update(ctx context.Context, authID uint64, data *models.UpdatePharmacy) (p *models.Pharmacy, err *ce.Error)
	UpdateAvatarKey(ctx context.Context, authID uint64, avatarKey string) (p *models.Pharmacy, err *ce.Error)
	UpdateBannerKey(ctx context.Context, authID uint64, bannerKey string) (p *models.Pharmacy, err *ce.Error)
	SetVerified(ctx context.Context, pharmacyID uuid.UUID, data *models.SetPharmacyVerified) (err *ce.Error)
}

type pharmacyDatabase struct {
	database *db.Database
	tracer   trace.Tracer
}

func NewPharmacyDatabase(db *db.Database, t trace.Tracer) PharmacyDatabase {
	return &pharmacyDatabase{database: db, tracer: t}
}

func (d *pharmacyDatabase) Create(ctx context.Context, data *models.CreatePharmacy) (*models.Pharmacy, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "CreatePharmacy", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		INSERT INTO pharmacies (
			auth_id, name, legal_name, slug, description, online_hours, country,
			subdivision_1, subdivision_2, subdivision_3, subdivision_4, street,
			postal_code, latitude, longitude, location, email, phone, website, whatsapp
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15,
			ST_SetSRID(ST_MakePoint($15, $14), 4326), $16, $17, $18, $19
		)
		RETURNING
			id, name, legal_name, slug, description, status, is_operational,
			online_hours, country, subdivision_1, subdivision_2, subdivision_3,
			subdivision_4, street, postal_code, latitude, longitude, email, phone,
			website, whatsapp, avatar_key, banner_key, verified_at, created_at
	`

	var p models.Pharmacy
	err := d.database.QueryOne(
		ctx, query,
		data.AuthID,
		data.Name,
		data.LegalName,
		data.Slug,
		data.Description,
		data.OnlineHours,
		data.Country,
		data.Subdivision1,
		data.Subdivision2,
		data.Subdivision3,
		data.Subdivision4,
		data.Street,
		data.PostalCode,
		data.Latitude,
		data.Longitude,
		data.Email,
		data.Phone,
		data.Website,
		data.Whatsapp,
	).Scan(
		&p.ID,
		&p.Name,
		&p.LegalName,
		&p.Slug,
		&p.Description,
		&p.Status,
		&p.IsOperational,
		&p.OnlineHours,
		&p.Country,
		&p.Subdivision1,
		&p.Subdivision2,
		&p.Subdivision3,
		&p.Subdivision4,
		&p.Street,
		&p.PostalCode,
		&p.Latitude,
		&p.Longitude,
		&p.Email,
		&p.Phone,
		&p.Website,
		&p.Whatsapp,
		&p.AvatarKey,
		&p.BannerKey,
		&p.VerifiedAt,
		&p.CreatedAt,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to create pharmacy: %w", err)

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			if pgErr.ConstraintName == "idx_pharmacies_unique_auth" {
				// Auth ID already exists
				return nil, ce.NewError(
					ce.CodePharmacyAlreadyExists,
					ce.MsgPharmacyAlreadyExists,
					wrappedErr,
				)
			}
			if pgErr.ConstraintName == "idx_pharmacies_unique_slug" {
				// Slug already exists
				return nil, ce.NewError(
					ce.CodeSlugAlreadyExists,
					ce.MsgInternalServer,
					wrappedErr,
				)
			}
		}
		return nil, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	return &p, nil
}

func (d *pharmacyDatabase) GetID(ctx context.Context, authID uint64) (uuid.UUID, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "GetPharmacyID", constants.TraceAttrDatabase)
	defer span.End()

	query := "SELECT id FROM pharmacies WHERE auth_id = $1 AND deleted_at IS NULL"
	if d.database.WithinTx(ctx) {
		query += " FOR UPDATE"
	}

	var pharmacyID uuid.UUID
	err := d.database.QueryOne(
		ctx, query,
		authID,
	).Scan(
		&pharmacyID,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to get pharmacy id: %w", err)

		if errors.Is(err, ce.ErrDBQueryNoRows) {
			return uuid.Nil, ce.NewError(
				ce.CodePharmacyNotFound,
				ce.MsgPharmacyNotFound,
				wrappedErr,
			)
		}
		return uuid.Nil, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	return pharmacyID, nil
}

func (d *pharmacyDatabase) GetIDBySlug(ctx context.Context, slug string) (uuid.UUID, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "GetPharmacyIDBySlug", constants.TraceAttrDatabase)
	defer span.End()

	query := "SELECT id FROM pharmacies WHERE slug = $1 AND deleted_at IS NULL"
	if d.database.WithinTx(ctx) {
		query += " FOR UPDATE"
	}

	var pharmacyID uuid.UUID
	err := d.database.QueryOne(
		ctx, query,
		slug,
	).Scan(
		&pharmacyID,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to get pharmacy id by slug: %w", err)

		if errors.Is(err, ce.ErrDBQueryNoRows) {
			return uuid.Nil, ce.NewError(
				ce.CodePharmacyNotFound,
				ce.MsgPharmacyNotFound,
				wrappedErr,
			)
		}
		return uuid.Nil, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	return pharmacyID, nil
}

func (d *pharmacyDatabase) GetStatus(ctx context.Context, authID uint64) (string, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "GetPharmacyStatus", constants.TraceAttrDatabase)
	defer span.End()

	query := "SELECT status FROM pharmacies WHERE auth_id = $1 AND deleted_at IS NULL"
	if d.database.WithinTx(ctx) {
		query += " FOR UPDATE"
	}

	var status string
	err := d.database.QueryOne(
		ctx, query,
		authID,
	).Scan(
		&status,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to get pharmacy status: %w", err)

		if errors.Is(err, ce.ErrDBQueryNoRows) {
			return "", ce.NewError(
				ce.CodePharmacyNotFound,
				ce.MsgPharmacyNotFound,
				wrappedErr,
			)
		}
		return "", ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	return status, nil
}

func (d *pharmacyDatabase) GetStatusAndLocation(ctx context.Context, authID uint64) (string, string, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "GetPharmacyStatusAndLocation", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		SELECT
			status, ST_AsText(location)
		FROM
			pharmacies
		WHERE
			auth_id = $1
			AND deleted_at IS NULL
	`
	if d.database.WithinTx(ctx) {
		query += " FOR UPDATE"
	}

	var status, location string
	err := d.database.QueryOne(
		ctx, query,
		authID,
	).Scan(
		&status,
		&location,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to get pharmacy status and location: %w", err)

		if errors.Is(err, ce.ErrDBQueryNoRows) {
			return "", "", ce.NewError(
				ce.CodePharmacyNotFound,
				ce.MsgPharmacyNotFound,
				wrappedErr,
			)
		}
		return "", "", ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	return status, location, nil
}

func (d *pharmacyDatabase) GetBySlug(ctx context.Context, slug string) (*models.Pharmacy, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "GetPharmacyBySlug", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		SELECT
			id, name, legal_name, slug, description, status, is_operational,
			online_hours, country, subdivision_1, subdivision_2, subdivision_3,
			subdivision_4, street, postal_code, latitude, longitude, email, phone,
			website, whatsapp, avatar_key, banner_key, verified_at, created_at
		FROM
			pharmacies
		WHERE
			slug = $1
			AND deleted_at IS NULL
	`
	if d.database.WithinTx(ctx) {
		query += " FOR UPDATE"
	}

	var p models.Pharmacy
	err := d.database.QueryOne(
		ctx, query,
		slug,
	).Scan(
		&p.ID,
		&p.Name,
		&p.LegalName,
		&p.Slug,
		&p.Description,
		&p.Status,
		&p.IsOperational,
		&p.OnlineHours,
		&p.Country,
		&p.Subdivision1,
		&p.Subdivision2,
		&p.Subdivision3,
		&p.Subdivision4,
		&p.Street,
		&p.PostalCode,
		&p.Latitude,
		&p.Longitude,
		&p.Email,
		&p.Phone,
		&p.Website,
		&p.Whatsapp,
		&p.AvatarKey,
		&p.BannerKey,
		&p.VerifiedAt,
		&p.CreatedAt,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to get pharmacy by slug: %w", err)

		if errors.Is(err, ce.ErrDBQueryNoRows) {
			return nil, ce.NewError(
				ce.CodePharmacyNotFound,
				ce.MsgPharmacyNotFound,
				wrappedErr,
			)
		}
		return nil, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	return &p, nil
}

func (d *pharmacyDatabase) GetByAuthID(ctx context.Context, authID uint64) (*models.Pharmacy, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "GetPharmacyByAuthID", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		SELECT
			id, name, legal_name, slug, description, status, is_operational,
			online_hours, country, subdivision_1, subdivision_2, subdivision_3,
			subdivision_4, street, postal_code, latitude, longitude, email, phone,
			website, whatsapp, avatar_key, banner_key, verified_at, created_at
		FROM
			pharmacies
		WHERE
			auth_id = $1
			AND deleted_at IS NULL
	`
	if d.database.WithinTx(ctx) {
		query += " FOR UPDATE"
	}

	var p models.Pharmacy
	err := d.database.QueryOne(
		ctx, query,
		authID,
	).Scan(
		&p.ID,
		&p.Name,
		&p.LegalName,
		&p.Slug,
		&p.Description,
		&p.Status,
		&p.IsOperational,
		&p.OnlineHours,
		&p.Country,
		&p.Subdivision1,
		&p.Subdivision2,
		&p.Subdivision3,
		&p.Subdivision4,
		&p.Street,
		&p.PostalCode,
		&p.Latitude,
		&p.Longitude,
		&p.Email,
		&p.Phone,
		&p.Website,
		&p.Whatsapp,
		&p.AvatarKey,
		&p.BannerKey,
		&p.VerifiedAt,
		&p.CreatedAt,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to get pharmacy by auth id: %w", err)

		if errors.Is(err, ce.ErrDBQueryNoRows) {
			return nil, ce.NewError(
				ce.CodePharmacyNotFound,
				ce.MsgPharmacyNotFound,
				wrappedErr,
			)
		}
		return nil, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	return &p, nil
}

func (d *pharmacyDatabase) GetAll(ctx context.Context, params *models.GetAllPharmacies) ([]models.PharmacySummary, string, bool, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "GetAllPharmacies", constants.TraceAttrDatabase)
	defer span.End()

	ctes := []string{}
	args := []any{}
	argPos := 1

	if params.HasLocation() {
		if params.WithCoordinates() {
			ctes = append(ctes, "user_loc AS (SELECT ST_SetSRID(ST_MakePoint($"+strconv.Itoa(argPos+1)+", $"+strconv.Itoa(argPos)+"), 4326)::GEOGRAPHY AS location)")

			args = append(args, *params.Latitude, *params.Longitude)
			argPos += 2
		} else if params.WithLocationPoint() {
			ctes = append(ctes, "user_loc AS (SELECT ST_GeogFromText($"+strconv.Itoa(argPos)+") AS location)")
			args = append(args, *params.Location)
			argPos++
		}
	}

	distExpr := " NULL::DOUBLE PRECISION AS distance_m"
	joinClause := ""
	if params.HasLocation() {
		distExpr = " ST_Distance(p.location, u.location) AS distance_m"
		joinClause = " JOIN user_loc u ON TRUE"
	}

	baseSelectClause := fmt.Sprintf(
		`
			SELECT
				p.id, p.name, p.slug, p.online_hours, p.avatar_key, p.created_at,
				%s
			FROM
				pharmacies p
				%s
			WHERE
				p.is_operational = TRUE
				AND p.deleted_at IS NULL
		`,
		distExpr, joinClause,
	)

	var query string
	if params.HasLocation() {
		ctes = append(ctes, "ranked AS ("+baseSelectClause+")")
		query = "WITH " + strings.Join(ctes, ", ") + " SELECT id, name, slug, online_hours, avatar_key, created_at, distance_m FROM ranked WHERE TRUE"

		if params.AfterDistanceM != nil && params.AfterID != nil {
			query += " AND (distance_m, id) > ($" + strconv.Itoa(argPos) + ", $" + strconv.Itoa(argPos+1) + ")"
			args = append(args, *params.AfterDistanceM, *params.AfterID)
			argPos += 2
		}

		query += " ORDER BY distance_m ASC, id ASC"
	} else {
		query = baseSelectClause

		if params.AfterCreatedAt != nil && params.AfterID != nil {
			query += " AND (p.created_at, p.id) < ($" + strconv.Itoa(argPos) + ", $" + strconv.Itoa(argPos+1) + ")"
			args = append(args, *params.AfterCreatedAt, *params.AfterID)
			argPos += 2
		}

		query += " ORDER BY p.created_at DESC, p.id DESC"
	}

	query += " LIMIT $" + strconv.Itoa(argPos)
	args = append(args, params.Limit+1)

	rows, err := d.database.QueryAll(
		ctx, query,
		args...,
	)
	if err != nil {
		return nil, "", false, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			fmt.Errorf("failed to get all pharmacies: %w", err),
		)
	}
	defer rows.Close()

	pss := make([]models.PharmacySummary, 0, params.Limit+1)
	for rows.Next() {
		var ps models.PharmacySummary
		err := rows.Scan(
			&ps.ID,
			&ps.Name,
			&ps.Slug,
			&ps.OnlineHours,
			&ps.AvatarKey,
			&ps.CreatedAt,
			&ps.DistanceM,
		)
		if err != nil {
			return nil, "", false, ce.NewError(
				ce.CodeDBQueryExec,
				ce.MsgInternalServer,
				fmt.Errorf("failed to get all pharmacies: %w", err),
			)
		}

		pss = append(pss, ps)
	}
	if err := rows.Err(); err != nil {
		return nil, "", false, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			fmt.Errorf("failed to get all pharmacies: %w", err),
		)
	}

	hasMore := false
	if len(pss) > params.Limit {
		pss = pss[:params.Limit]
		hasMore = true
	}

	nextCursor := ""
	if hasMore && len(pss) > 0 {
		last := pss[len(pss)-1]

		var pc models.PharmacyCursor
		if params.HasLocation() {
			pc = models.PharmacyCursor{
				AfterDistanceM: last.DistanceM,
				AfterID:        &last.ID,
			}
		} else {
			pc = models.PharmacyCursor{
				AfterCreatedAt: &last.CreatedAt,
				AfterID:        &last.ID,
			}
		}

		c, err := utils.EncodeCursor(pc)
		if err != nil {
			return nil, "", false, ce.NewError(
				ce.CodeCursorEncodingFailed,
				ce.MsgInternalServer,
				fmt.Errorf("failed to get all pharmacies: %w", err),
			)
		}

		nextCursor = c
	}

	return pss, nextCursor, hasMore, nil
}

func (d *pharmacyDatabase) Update(ctx context.Context, authID uint64, data *models.UpdatePharmacy) (*models.Pharmacy, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "UpdatePharmacy", constants.TraceAttrDatabase)
	defer span.End()

	setClauses := []string{}
	args := []any{}
	argPos := 1

	if data.Name != nil {
		setClauses = append(setClauses, "name = $"+strconv.Itoa(argPos))
		args = append(args, *data.Name)
		argPos++
	}
	if data.LegalName != nil {
		setClauses = append(setClauses, "legal_name = $"+strconv.Itoa(argPos))
		args = append(args, *data.LegalName)
		argPos++
	}
	if data.Slug != nil {
		setClauses = append(setClauses, "slug = $"+strconv.Itoa(argPos))
		args = append(args, *data.Slug)
		argPos++
	}
	if data.Description != nil {
		setClauses = append(setClauses, "description = $"+strconv.Itoa(argPos))
		args = append(args, *data.Description)
		argPos++
	}
	if data.OnlineHours != nil {
		setClauses = append(setClauses, "online_hours = $"+strconv.Itoa(argPos))
		args = append(args, *data.OnlineHours)
		argPos++
	}
	if data.Country != nil {
		setClauses = append(setClauses, "country = $"+strconv.Itoa(argPos))
		args = append(args, *data.Country)
		argPos++
	}
	if data.Subdivision1 != nil {
		setClauses = append(setClauses, "subdivision_1 = $"+strconv.Itoa(argPos))
		args = append(args, *data.Subdivision1)
		argPos++
	}
	if data.Subdivision2 != nil {
		setClauses = append(setClauses, "subdivision_2 = $"+strconv.Itoa(argPos))
		args = append(args, *data.Subdivision2)
		argPos++
	}
	if data.Subdivision3 != nil {
		setClauses = append(setClauses, "subdivision_3 = $"+strconv.Itoa(argPos))
		args = append(args, *data.Subdivision3)
		argPos++
	}
	if data.Subdivision4 != nil {
		setClauses = append(setClauses, "subdivision_4 = $"+strconv.Itoa(argPos))
		args = append(args, *data.Subdivision4)
		argPos++
	}
	if data.Street != nil {
		setClauses = append(setClauses, "street = $"+strconv.Itoa(argPos))
		args = append(args, *data.Street)
		argPos++
	}
	if data.PostalCode != nil {
		setClauses = append(setClauses, "postal_code = $"+strconv.Itoa(argPos))
		args = append(args, *data.PostalCode)
		argPos++
	}
	if data.Latitude != nil && data.Longitude != nil {
		setClauses = append(
			setClauses,
			"latitude = $"+strconv.Itoa(argPos),
			"longitude = $"+strconv.Itoa(argPos+1),
			"location = ST_SetSRID(ST_MakePoint($"+strconv.Itoa(argPos+1)+", $"+strconv.Itoa(argPos)+"), 4326)",
		)

		args = append(args, *data.Latitude, *data.Longitude)
		argPos += 2
	}
	if data.Email != nil {
		setClauses = append(setClauses, "email = $"+strconv.Itoa(argPos))
		args = append(args, *data.Email)
		argPos++
	}
	if data.Phone != nil {
		setClauses = append(setClauses, "phone = $"+strconv.Itoa(argPos))
		args = append(args, *data.Phone)
		argPos++
	}
	if data.Website != nil {
		setClauses = append(setClauses, "website = $"+strconv.Itoa(argPos))
		args = append(args, *data.Website)
		argPos++
	}
	if data.Whatsapp != nil {
		setClauses = append(setClauses, "whatsapp = $"+strconv.Itoa(argPos))
		args = append(args, *data.Whatsapp)
		argPos++
	}
	if len(setClauses) == 0 {
		return nil, ce.NewError(ce.CodeNoUpdatedFieldsProvided, ce.MsgNoUpdatedFieldsProvided, nil)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, authID)

	query := fmt.Sprintf(
		`
			UPDATE
				pharmacies
			SET
				%s
			WHERE
				auth_id = $%d
				AND deleted_at IS NULL
			RETURNING
				id, name, legal_name, slug, description, status, is_operational,
				online_hours, country, subdivision_1, subdivision_2, subdivision_3,
				subdivision_4, street, postal_code, latitude, longitude, email, phone,
				website, whatsapp, avatar_key, banner_key, verified_at, created_at
		`,
		strings.Join(setClauses, ", "), argPos,
	)

	var p models.Pharmacy
	err := d.database.QueryOne(
		ctx, query,
		args...,
	).Scan(
		&p.ID,
		&p.Name,
		&p.LegalName,
		&p.Slug,
		&p.Description,
		&p.Status,
		&p.IsOperational,
		&p.OnlineHours,
		&p.Country,
		&p.Subdivision1,
		&p.Subdivision2,
		&p.Subdivision3,
		&p.Subdivision4,
		&p.Street,
		&p.PostalCode,
		&p.Latitude,
		&p.Longitude,
		&p.Email,
		&p.Phone,
		&p.Website,
		&p.Whatsapp,
		&p.AvatarKey,
		&p.BannerKey,
		&p.VerifiedAt,
		&p.CreatedAt,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to update pharmacy: %w", err)

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			// Slug already exists
			return nil, ce.NewError(
				ce.CodeSlugAlreadyExists,
				ce.MsgInternalServer,
				wrappedErr,
			)
		}
		if errors.Is(err, ce.ErrDBQueryNoRows) {
			return nil, ce.NewError(
				ce.CodePharmacyNotFound,
				ce.MsgPharmacyNotFound,
				wrappedErr,
			)
		}
		return nil, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	return &p, nil
}

func (d *pharmacyDatabase) UpdateAvatarKey(ctx context.Context, authID uint64, avatarKey string) (*models.Pharmacy, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "UpdatePharmacyAvatarKey", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		UPDATE
			pharmacies
		SET
			avatar_key = $2,
			updated_at = NOW()
		WHERE
			auth_id = $1
			AND deleted_at IS NULL
		RETURNING
			id, name, legal_name, slug, description, status, is_operational,
			online_hours, country, subdivision_1, subdivision_2, subdivision_3,
			subdivision_4, street, postal_code, latitude, longitude, email, phone,
			website, whatsapp, avatar_key, banner_key, verified_at, created_at
	`

	var p models.Pharmacy
	err := d.database.QueryOne(
		ctx, query,
		authID,
		avatarKey,
	).Scan(
		&p.ID,
		&p.Name,
		&p.LegalName,
		&p.Slug,
		&p.Description,
		&p.Status,
		&p.IsOperational,
		&p.OnlineHours,
		&p.Country,
		&p.Subdivision1,
		&p.Subdivision2,
		&p.Subdivision3,
		&p.Subdivision4,
		&p.Street,
		&p.PostalCode,
		&p.Latitude,
		&p.Longitude,
		&p.Email,
		&p.Phone,
		&p.Website,
		&p.Whatsapp,
		&p.AvatarKey,
		&p.BannerKey,
		&p.VerifiedAt,
		&p.CreatedAt,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to update pharmacy avatar key: %w", err)

		if errors.Is(err, ce.ErrDBQueryNoRows) {
			return nil, ce.NewError(
				ce.CodePharmacyNotFound,
				ce.MsgPharmacyNotFound,
				wrappedErr,
			)
		}
		return nil, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	return &p, nil
}

func (d *pharmacyDatabase) UpdateBannerKey(ctx context.Context, authID uint64, bannerKey string) (*models.Pharmacy, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "UpdatePharmacyBannerKey", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		UPDATE
			pharmacies
		SET
			banner_key = $2,
			updated_at = NOW()
		WHERE
			auth_id = $1
			AND deleted_at IS NULL
		RETURNING
			id, name, legal_name, slug, description, status, is_operational,
			online_hours, country, subdivision_1, subdivision_2, subdivision_3,
			subdivision_4, street, postal_code, latitude, longitude, email, phone,
			website, whatsapp, avatar_key, banner_key, verified_at, created_at
	`

	var p models.Pharmacy
	err := d.database.QueryOne(
		ctx, query,
		authID,
		bannerKey,
	).Scan(
		&p.ID,
		&p.Name,
		&p.LegalName,
		&p.Slug,
		&p.Description,
		&p.Status,
		&p.IsOperational,
		&p.OnlineHours,
		&p.Country,
		&p.Subdivision1,
		&p.Subdivision2,
		&p.Subdivision3,
		&p.Subdivision4,
		&p.Street,
		&p.PostalCode,
		&p.Latitude,
		&p.Longitude,
		&p.Email,
		&p.Phone,
		&p.Website,
		&p.Whatsapp,
		&p.AvatarKey,
		&p.BannerKey,
		&p.VerifiedAt,
		&p.CreatedAt,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to update pharmacy banner key: %w", err)

		if errors.Is(err, ce.ErrDBQueryNoRows) {
			return nil, ce.NewError(
				ce.CodePharmacyNotFound,
				ce.MsgPharmacyNotFound,
				wrappedErr,
			)
		}
		return nil, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	return &p, nil
}

func (d *pharmacyDatabase) SetVerified(ctx context.Context, pharmacyID uuid.UUID, data *models.SetPharmacyVerified) *ce.Error {
	ctx, span := d.tracer.Start(ctx, "SetPharmacyVerified", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		UPDATE
			pharmacies
		SET
			verified_at = NOW(),
			verified_by = $2,
			status = $3,
			updated_at = NOW()
		WHERE
			id = $1
			AND deleted_at IS NULL
	`

	err := d.database.Execute(
		ctx, query,
		pharmacyID,
		data.VerifiedBy,
		data.Status,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to set pharmacy verified: %w", err)

		if errors.Is(err, ce.ErrDBAffectNoRows) {
			return ce.NewError(
				ce.CodePharmacyNotFound,
				ce.MsgPharmacyNotFound,
				wrappedErr,
			)
		}
		return ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	return nil
}
