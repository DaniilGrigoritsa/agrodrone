package repository

import (
	"agrodrone/internal/database"
	"agrodrone/internal/models"
	"context"
	"errors"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type ReviewsRepository struct {
	db *database.Database
}

func NewReviewsRepository(db *database.Database) *ReviewsRepository {
	return &ReviewsRepository{db: db}
}

func (r *ReviewsRepository) CreateReview(ctx context.Context, review *models.Review) (*models.Review, error) {
	query, args, err := sq.Insert("reviews").
		Columns("user_id", "text").
		Values(review.UserID, review.Text).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(&review.ID)
	if err != nil {
		return nil, err
	}

	return review, nil
}

func (r *ReviewsRepository) GetReviewByID(ctx context.Context, id int32) (*models.Review, error) {
	query, args, err := sq.Select(
		"r.id",
		"r.user_id",
		"u.first_name",
		"r.text",
	).
		From("reviews r").
		Join("users u ON u.id = r.user_id").
		Where(sq.Eq{"r.id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var review models.Review
	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(
		&review.ID,
		&review.UserID,
		&review.UserName,
		&review.Text,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &review, nil
}

func (r *ReviewsRepository) UpdateReview(ctx context.Context, review *models.Review) error {
	query, args, err := sq.Update("reviews").
		Set("user_id", review.UserID).
		Set("text", review.Text).
		Where(sq.Eq{"id": review.ID}).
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

func (r *ReviewsRepository) DeleteReviewByID(ctx context.Context, id int32) error {
	query, args, err := sq.Delete("reviews").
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

func (r *ReviewsRepository) ListReviews(ctx context.Context, limit, offset uint64) ([]*models.Review, error) {
	query, args, err := sq.Select(
		"r.id",
		"r.user_id",
		"u.first_name",
		"r.text",
	).
		From("reviews r").
		Join("users u ON u.id = r.user_id").
		Limit(limit).
		Offset(offset).
		OrderBy("r.id DESC").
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

	var reviews []*models.Review
	for rows.Next() {
		var review models.Review
		if err := rows.Scan(&review.ID, &review.UserID, &review.UserName, &review.Text); err != nil {
			return nil, err
		}
		reviews = append(reviews, &review)
	}

	return reviews, nil
}
