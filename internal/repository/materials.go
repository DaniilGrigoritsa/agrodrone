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

type MaterialsRepository struct {
	db *database.Database
}

func NewMaterialsRepository(db *database.Database) *MaterialsRepository {
	return &MaterialsRepository{db: db}
}

func (r *MaterialsRepository) CreateMaterial(ctx context.Context, material *models.Material) (*models.Material, error) {
	query, args, err := sq.Insert("materials").
		Columns(
			"user_id",
			"materials_type",
			"materials_name",
			"amount",
			"status",
		).
		Values(
			material.UserID,
			material.Type,
			material.Name,
			material.Amount,
			material.Status,
		).
		Suffix("RETURNING id, created_at").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(&material.ID, &material.CreatedAt)
	if err != nil {
		return nil, err
	}

	return material, nil
}

func (r *MaterialsRepository) GetMaterialByID(ctx context.Context, id uint64) (*models.Material, error) {
	query, args, err := sq.Select(
		"id",
		"user_id",
		"materials_type",
		"materials_name",
		"amount",
		"status",
		"created_at",
	).
		From("materials").
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var userID sql.NullInt64
	var material models.Material
	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(
		&material.ID,
		&userID,
		&material.Type,
		&material.Name,
		&material.Amount,
		&material.Status,
		&material.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if userID.Valid {
		material.UserID = uint64(userID.Int64)
	}

	return &material, nil
}

func (r *MaterialsRepository) UpdateMaterial(ctx context.Context, material *models.Material) error {
	query, args, err := sq.Update("materials").
		Set("materials_type", material.Type).
		Set("materials_name", material.Name).
		Set("amount", material.Amount).
		Set("status", material.Status).
		Where(sq.Eq{"id": material.ID}).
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

func (r *MaterialsRepository) DeleteMaterialByID(ctx context.Context, id uint64) error {
	query, args, err := sq.Delete("materials").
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

func (r *MaterialsRepository) ListMaterials(ctx context.Context, limit, offset uint64) ([]*models.Material, error) {
	query, args, err := sq.Select(
		"id",
		"user_id",
		"materials_type",
		"materials_name",
		"amount",
		"status",
		"created_at",
	).
		From("materials").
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

	var materials []*models.Material
	for rows.Next() {
		var userID sql.NullInt64
		var m models.Material
		if err := rows.Scan(
			&m.ID,
			&userID,
			&m.Type,
			&m.Name,
			&m.Amount,
			&m.Status,
			&m.CreatedAt,
		); err != nil {
			return nil, err
		}
		if userID.Valid {
			m.UserID = uint64(userID.Int64)
		}
		materials = append(materials, &m)
	}

	return materials, nil
}

func (r *MaterialsRepository) GetMaterialsByUserId(ctx context.Context, userID uint64) ([]*models.Material, error) {
	query, args, err := sq.Select(
		"id",
		"user_id",
		"materials_type",
		"materials_name",
		"amount",
		"status",
		"created_at",
	).
		From("materials").
		Where(sq.Eq{"user_id": userID}).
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

	var materials []*models.Material
	for rows.Next() {
		var userID sql.NullInt64
		var m models.Material
		if err := rows.Scan(
			&m.ID,
			&userID,
			&m.Type,
			&m.Name,
			&m.Amount,
			&m.Status,
			&m.CreatedAt,
		); err != nil {
			return nil, err
		}
		if userID.Valid {
			m.UserID = uint64(userID.Int64)
		}
		materials = append(materials, &m)
	}

	return materials, nil
}

func (r *MaterialsRepository) SelectMaterial(ctx context.Context, sm *models.SelectedMaterial) (*models.SelectedMaterial, error) {
	query, args, err := sq.Insert("selected_materials").
		Columns("order_id", "material_id", "amount").
		Values(sm.OrderID, sm.MaterialID, sm.Amount).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(&sm.ID)
	if err != nil {
		return nil, err
	}

	return sm, nil
}

func (r *MaterialsRepository) UnselectMaterial(ctx context.Context, materialID, orderID int32) error {
	query, args, err := sq.Delete("selected_materials").
		Where(sq.Eq{"material_id": materialID, "order_id": orderID}).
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

func (r *MaterialsRepository) ListSelectedMaterials(ctx context.Context, orderID int32) ([]*models.SelectedMaterial, error) {
	query, args, err := sq.Select(
		"id",
		"order_id",
		"material_id",
		"amount",
	).
		From("selected_materials").
		Where(sq.Eq{"order_id": orderID}).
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

	var selectedMaterials []*models.SelectedMaterial
	for rows.Next() {
		var sm models.SelectedMaterial
		if err := rows.Scan(
			&sm.ID,
			&sm.OrderID,
			&sm.MaterialID,
			&sm.Amount,
		); err != nil {
			return nil, err
		}
		selectedMaterials = append(selectedMaterials, &sm)
	}

	return selectedMaterials, nil
}
