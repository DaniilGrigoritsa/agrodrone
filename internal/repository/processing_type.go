package repository

import (
	"agrodrone/internal/database"
	"agrodrone/internal/models"
	"context"
	"errors"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type ProcessingTypeRepository struct {
	db *database.Database
}

func NewProcessingTypeRepository(db *database.Database) *ProcessingTypeRepository {
	return &ProcessingTypeRepository{
		db: db,
	}
}

func (r *ProcessingTypeRepository) CreateProcessingType(ctx context.Context, pt *models.ProcessingType) (*models.ProcessingType, error) {
	query, args, err := sq.Insert("types_of_processing").
		Columns("type_name", "type_description").
		Values(pt.TypeName, pt.TypeDescription).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(&pt.ID)
	if err != nil {
		return nil, err
	}

	return pt, nil
}

func (r *ProcessingTypeRepository) GetProcessingTypeByID(ctx context.Context, id uint64) (*models.ProcessingType, error) {
	query, args, err := sq.Select("id", "type_name", "type_description").
		From("types_of_processing").
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var pt models.ProcessingType
	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(&pt.ID, &pt.TypeName, &pt.TypeDescription)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &pt, nil
}

func (r *ProcessingTypeRepository) UpdateProcessingType(ctx context.Context, pt *models.ProcessingType) error {
	query, args, err := sq.Update("types_of_processing").
		Set("type_name", pt.TypeName).
		Set("type_description", pt.TypeDescription).
		Where(sq.Eq{"id": pt.ID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	cmdTag, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *ProcessingTypeRepository) DeleteProcessingTypeByID(ctx context.Context, id uint64) error {
	query, args, err := sq.Delete("types_of_processing").
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	cmdTag, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *ProcessingTypeRepository) ListProcessingTypes(ctx context.Context) ([]*models.ProcessingType, error) {
	query, args, err := sq.Select("id", "type_name", "type_description").
		From("types_of_processing").
		OrderBy("id ASC").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var types []*models.ProcessingType
	for rows.Next() {
		var pt models.ProcessingType
		if err := rows.Scan(&pt.ID, &pt.TypeName, &pt.TypeDescription); err != nil {
			return nil, err
		}
		types = append(types, &pt)
	}

	return types, nil
}
