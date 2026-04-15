package repository

import (
	"agrodrone/internal/database"
	"agrodrone/internal/models"
	"context"
	"database/sql"
	"errors"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type FieldsRepository struct {
	db *database.Database
}

func NewFieldsRepository(db *database.Database) *FieldsRepository {
	return &FieldsRepository{
		db: db,
	}
}

func (r *FieldsRepository) CreateField(ctx context.Context, field *models.Field) (*models.Field, error) {
	query, args, err := sq.Insert("fields").
		Columns("cadastral_number", "map_file", "user_id").
		Values(field.CadastralNumber, field.MapFile, field.UserID).
		Suffix("RETURNING id, user_id").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var userID sql.NullInt64
	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(&field.ID, &userID)
	if err != nil {
		return nil, err
	}

	if userID.Valid {
		field.UserID = uint64(userID.Int64)
	}

	return field, nil
}

func (r *FieldsRepository) GetFieldByID(ctx context.Context, id uint64) (*models.Field, error) {
	query, args, err := sq.Select("id", "cadastral_number", "map_file", "user_id").
		From("fields").
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	row := r.db.Pool.QueryRow(ctx, query, args...)

	var field models.Field
	var userID sql.NullInt64
	err = row.Scan(&field.ID, &field.CadastralNumber, &field.MapFile, &userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if userID.Valid {
		field.UserID = uint64(userID.Int64)
	}

	return &field, nil
}

func (r *FieldsRepository) GetFieldsByUserId(ctx context.Context, userID uint64) ([]*models.Field, error) {
	query, args, err := sq.Select("id", "cadastral_number", "map_file", "user_id").
		From("fields").
		Where(sq.Eq{"user_id": userID}).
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

	var fields []*models.Field
	for rows.Next() {
		var f models.Field
		var userID sql.NullInt64
		if err := rows.Scan(&f.ID, &f.CadastralNumber, &f.MapFile, &userID); err != nil {
			return nil, err
		}
		if userID.Valid {
			f.UserID = uint64(userID.Int64)
		}
		fields = append(fields, &f)
	}

	return fields, nil
}

func (r *FieldsRepository) UpdateField(ctx context.Context, field *models.Field) error {
	query, args, err := sq.Update("fields").
		Set("cadastral_number", field.CadastralNumber).
		Set("map_file", field.MapFile).
		Where(sq.Eq{"id": field.ID}).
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

func (r *FieldsRepository) DeleteFieldByID(ctx context.Context, id uint64) error {
	query, args, err := sq.Delete("fields").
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

func (r *FieldsRepository) ListFields(ctx context.Context, limit, offset uint64) ([]*models.Field, error) {
	query, args, err := sq.Select("id", "cadastral_number", "map_file", "user_id").
		From("fields").
		Limit(limit).
		Offset(offset).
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

	var fields []*models.Field
	for rows.Next() {
		var f models.Field
		var userID sql.NullInt64
		if err := rows.Scan(&f.ID, &f.CadastralNumber, &f.MapFile, &userID); err != nil {
			return nil, err
		}
		if userID.Valid {
			f.UserID = uint64(userID.Int64)
		}
		fields = append(fields, &f)
	}

	return fields, nil
}

func (r *FieldsRepository) GetFieldsByOrderId(ctx context.Context, orderID uint64) ([]*models.Field, error) {
	query, args, err := sq.Select("f.id", "f.cadastral_number", "f.map_file", "f.user_id").
		From("fields f").
		Join("field_orders fo ON f.id = fo.field_id").
		Where(sq.Eq{"fo.order_id": orderID}).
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

	var fields []*models.Field
	for rows.Next() {
		var f models.Field
		var userID sql.NullInt64
		if err := rows.Scan(&f.ID, &f.CadastralNumber, &f.MapFile, &f.UserID); err != nil {
			return nil, err
		}
		if userID.Valid {
			f.UserID = uint64(userID.Int64)
		}
		fields = append(fields, &f)
	}

	return fields, nil
}
