package repository

import (
	"agrodrone/internal/database"
	"agrodrone/internal/models"
	"context"
	"errors"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type CodeRepository struct {
	db *database.Database
}

func NewCodeRepository(db *database.Database) *CodeRepository {
	return &CodeRepository{
		db: db,
	}
}

func (r *CodeRepository) SetConfirmationCode(ctx context.Context, code *models.ConfirmationCode) error {
	query, args, err := sq.Insert("otp_codes").
		Columns("user_id", "code", "purpose", "expires_at", "created_at").
		Values(code.UserID, code.Code, code.Purpose, code.ExpiresAt, code.CreatedAt).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	return nil
}

func (r *CodeRepository) GetConfirmationCode(ctx context.Context, userID uint64, purpose string) (*models.ConfirmationCode, error) {
	query, args, err := sq.Select("user_id", "code", "purpose", "expires_at", "created_at").
		From("otp_codes").
		Where(sq.Eq{"user_id": userID, "purpose": purpose}).
		OrderBy("created_at DESC").
		Limit(1).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	var code models.ConfirmationCode
	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(
		&code.UserID,
		&code.Code,
		&code.Purpose,
		&code.ExpiresAt,
		&code.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}

		return nil, err
	}

	return &code, nil

}

func (r *CodeRepository) GetConfirmationCodeByCode(ctx context.Context, confirmationCode string) (*models.ConfirmationCode, error) {
	query, args, err := sq.Select("user_id", "code", "purpose", "expires_at", "created_at").
		From("otp_codes").
		Where(sq.Eq{"code": confirmationCode}).
		OrderBy("created_at DESC").
		Limit(1).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	var code models.ConfirmationCode
	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(
		&code.UserID,
		&code.Code,
		&code.Purpose,
		&code.ExpiresAt,
		&code.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}

		return nil, err
	}

	return &code, nil

}

func (r *CodeRepository) DeleteConfirmationCode(ctx context.Context, userID uint64) error {
	query, args, err := sq.Delete("otp_codes").
		Where(sq.Eq{"user_id": userID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}

		return err
	}

	return nil

}
