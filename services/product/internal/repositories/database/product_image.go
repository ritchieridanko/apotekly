package database

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/ritchieridanko/apotekly/services/product/internal/models"
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	db "github.com/ritchieridanko/apotekly/services/shared/infra/database"
	"github.com/ritchieridanko/apotekly/services/shared/libs/ce"
	"go.opentelemetry.io/otel/trace"
)

type ProductImageDatabase interface {
	CreateMany(ctx context.Context, data *models.CreateProductImages) (pis []models.ProductImage, err *ce.Error)
	GetAll(ctx context.Context, productID uuid.UUID) (pis []models.ProductImage, err *ce.Error)
	CountAll(ctx context.Context, productID uuid.UUID) (total int64, highestSortOrder int16, err *ce.Error)
	Update(ctx context.Context, params *models.UpdateProductImageP, data *models.UpdateProductImageD) (pi *models.ProductImage, err *ce.Error)
	DeleteAll(ctx context.Context, productID uuid.UUID) (err *ce.Error)

	// NOTE: Shall be placed WITHIN a transaction
	Reorder(ctx context.Context, params *models.ReorderProductImage, newSortOrder int16) (pi *models.ProductImage, err *ce.Error)
	Delete(ctx context.Context, params *models.DeleteProductImage) (imageKey string, err *ce.Error)
}

type productImageDatabase struct {
	database *db.Database
	tracer   trace.Tracer
}

func NewProductImageDatabase(db *db.Database, t trace.Tracer) ProductImageDatabase {
	return &productImageDatabase{database: db, tracer: t}
}

func (d *productImageDatabase) CreateMany(ctx context.Context, data *models.CreateProductImages) ([]models.ProductImage, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "CreateManyProductImages", constants.TraceAttrDatabase)
	defer span.End()

	total := len(data.Images)
	if total == 0 {
		return nil, ce.NewError(ce.CodeInvalidPayload, ce.MsgInvalidPayload, nil)
	}

	valClauses := []string{}
	args := []any{}
	numCols := 6

	for i, image := range data.Images {
		base := i * numCols

		valClauses = append(valClauses,
			fmt.Sprintf(
				"($%d, $%d, $%d, $%d, $%d, $%d)",
				base+1, base+2, base+3, base+4, base+5, base+6,
			),
		)

		args = append(args,
			image.ID,
			data.ProductID,
			image.Name,
			image.ImageKey,
			image.AltText,
			image.SortOrder,
		)
	}

	query := fmt.Sprintf(
		`
			INSERT INTO product_images
				(id, product_id, name, image_key, alt_text, sort_order)
			VALUES
				%s
			RETURNING
				id, name, image_key, alt_text, sort_order
		`,
		strings.Join(valClauses, ", "),
	)

	rows, err := d.database.QueryAll(
		ctx, query,
		args...,
	)
	if err != nil {
		return nil, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			fmt.Errorf("failed to create many product images: %w", err),
		)
	}
	defer rows.Close()

	pis := make([]models.ProductImage, 0, total)

	for rows.Next() {
		var pi models.ProductImage
		err := rows.Scan(
			&pi.ID,
			&pi.Name,
			&pi.ImageKey,
			&pi.AltText,
			&pi.SortOrder,
		)
		if err != nil {
			return nil, ce.NewError(
				ce.CodeDBQueryExec,
				ce.MsgInternalServer,
				fmt.Errorf("failed to create many product images: %w", err),
			)
		}

		pis = append(pis, pi)
	}
	if err := rows.Err(); err != nil {
		return nil, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			fmt.Errorf("failed to create many product images: %w", err),
		)
	}

	return pis, nil
}

func (d *productImageDatabase) GetAll(ctx context.Context, productID uuid.UUID) ([]models.ProductImage, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "GetAllProductImages", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		SELECT
			id, name, image_key, alt_text, sort_order
		FROM
			product_images
		WHERE
			product_id = $1
		ORDER BY
			sort_order ASC
	`

	rows, err := d.database.QueryAll(
		ctx, query,
		productID,
	)
	if err != nil {
		return nil, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			fmt.Errorf("failed to get all product images: %w", err),
		)
	}
	defer rows.Close()

	pis := make([]models.ProductImage, 0)

	for rows.Next() {
		var pi models.ProductImage
		err := rows.Scan(
			&pi.ID,
			&pi.Name,
			&pi.ImageKey,
			&pi.AltText,
			&pi.SortOrder,
		)
		if err != nil {
			return nil, ce.NewError(
				ce.CodeDBQueryExec,
				ce.MsgInternalServer,
				fmt.Errorf("failed to get all product images: %w", err),
			)
		}

		pis = append(pis, pi)
	}
	if err := rows.Err(); err != nil {
		return nil, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			fmt.Errorf("failed to get all product images: %w", err),
		)
	}

	return pis, nil
}

func (d *productImageDatabase) CountAll(ctx context.Context, productID uuid.UUID) (int64, int16, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "CountAllProductImages", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		SELECT
			sort_order,

			COUNT(*) OVER() AS total
		FROM
			product_images
		WHERE
			product_id = $1
		ORDER BY
			sort_order DESC
		LIMIT
			1
	`
	if d.database.WithinTx(ctx) {
		query += " FOR UPDATE"
	}

	var total int64
	var highestSortOrder int16
	err := d.database.QueryOne(
		ctx, query,
		productID,
	).Scan(
		&highestSortOrder,
		&total,
	)
	if err != nil {
		if errors.Is(err, ce.ErrDBQueryNoRows) {
			return 0, 0, nil
		}
		return 0, 0, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			fmt.Errorf("failed to count all product images: %w", err),
		)
	}

	return total, highestSortOrder, nil
}

func (d *productImageDatabase) Update(ctx context.Context, params *models.UpdateProductImageP, data *models.UpdateProductImageD) (*models.ProductImage, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "UpdateProductImage", constants.TraceAttrDatabase)
	defer span.End()

	setClauses := []string{}
	args := []any{}
	argPos := 1

	if data.Name != nil {
		setClauses = append(setClauses, "name = $"+strconv.Itoa(argPos))
		args = append(args, *data.Name)
		argPos++
	}
	if data.AltText != nil {
		setClauses = append(setClauses, "alt_text = $"+strconv.Itoa(argPos))
		args = append(args, *data.AltText)
		argPos++
	}
	if len(setClauses) == 0 {
		return nil, ce.NewError(ce.CodeNoUpdatedFieldsProvided, ce.MsgNoUpdatedFieldsProvided, nil)
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, params.ProductImageID, params.ProductID)

	query := fmt.Sprintf(
		`
			UPDATE
				product_images
			SET
				%s
			WHERE
				id = $%d
				AND product_id = $%d
			RETURNING
				id, name, image_key, alt_text, sort_order
		`,
		strings.Join(setClauses, ", "), argPos, argPos+1,
	)

	var pi models.ProductImage
	err := d.database.QueryOne(
		ctx, query,
		args...,
	).Scan(
		&pi.ID,
		&pi.Name,
		&pi.ImageKey,
		&pi.AltText,
		&pi.SortOrder,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to update product image: %w", err)

		if errors.Is(err, ce.ErrDBQueryNoRows) {
			return nil, ce.NewError(
				ce.CodeProductImageNotFound,
				ce.MsgProductImageNotFound,
				wrappedErr,
			)
		}
		return nil, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	return &pi, nil
}

func (d *productImageDatabase) Reorder(ctx context.Context, params *models.ReorderProductImage, newSortOrder int16) (*models.ProductImage, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "ReorderProductImage", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		WITH
			target AS (
				SELECT
					sort_order AS old_sort
				FROM
					product_images
				WHERE
					id = $1
					AND product_id = $2
			),
			shift_others AS (
				UPDATE
					product_images
				SET
					sort_order = CASE
						WHEN
							(SELECT old_sort FROM target) < $3
							AND sort_order > (SELECT old_sort FROM target)
							AND sort_order <= $3
						THEN
							sort_order - 1
						
						WHEN
							(SELECT old_sort FROM target) > $3
							AND sort_order >= $3
							AND sort_order < (SELECT old_sort FROM target)
						THEN
							sort_order + 1
						
						ELSE
							sort_order
					END
				WHERE
					id != $1
					AND product_id = $2
			)
		
		UPDATE
			product_images
		SET
			sort_order = $3
		WHERE
			id = $1
			AND product_id = $2
		RETURNING
			id, name, image_key, alt_text, sort_order
	`

	var pi models.ProductImage
	err := d.database.QueryOne(
		ctx, query,
		params.ProductImageID,
		params.ProductID,
		newSortOrder,
	).Scan(
		&pi.ID,
		&pi.Name,
		&pi.ImageKey,
		&pi.AltText,
		&pi.SortOrder,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to reorder product image: %w", err)

		if errors.Is(err, ce.ErrDBQueryNoRows) {
			return nil, ce.NewError(
				ce.CodeProductImageNotFound,
				ce.MsgProductImageNotFound,
				wrappedErr,
			)
		}
		return nil, ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	return &pi, nil
}

func (d *productImageDatabase) Delete(ctx context.Context, params *models.DeleteProductImage) (string, *ce.Error) {
	ctx, span := d.tracer.Start(ctx, "DeleteProductImage", constants.TraceAttrDatabase)
	defer span.End()

	query := `
		WITH
			deleted AS (
				DELETE FROM
					product_images
				WHERE
					id = $1
					AND product_id = $2
				RETURNING
					image_key, sort_order
			),
			updated AS (
				UPDATE
					product_images
				SET
					sort_order = sort_order - 1
				WHERE
					product_id = $2
					AND sort_order > (SELECT sort_order FROM deleted)
			)
		
		SELECT image_key FROM deleted
	`

	var imageKey string
	err := d.database.QueryOne(
		ctx, query,
		params.ProductImageID,
		params.ProductID,
	).Scan(
		&imageKey,
	)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to delete product image: %w", err)

		if errors.Is(err, ce.ErrDBQueryNoRows) {
			return "", ce.NewError(
				ce.CodeProductImageNotFound,
				ce.MsgProductImageNotFound,
				wrappedErr,
			)
		}
		return "", ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			wrappedErr,
		)
	}

	return imageKey, nil
}

func (d *productImageDatabase) DeleteAll(ctx context.Context, productID uuid.UUID) *ce.Error {
	ctx, span := d.tracer.Start(ctx, "DeleteAllProductImages", constants.TraceAttrDatabase)
	defer span.End()

	query := "DELETE FROM product_images WHERE product_id = $1"

	err := d.database.Execute(
		ctx, query,
		productID,
	)
	if err != nil && !errors.Is(err, ce.ErrDBAffectNoRows) {
		return ce.NewError(
			ce.CodeDBQueryExec,
			ce.MsgInternalServer,
			fmt.Errorf("failed to delete all product images: %w", err),
		)
	}

	return nil
}
