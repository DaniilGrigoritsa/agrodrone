package repository

import (
	"context"
	"errors"
	"fmt"

	"agrodrone/internal/database"
	"agrodrone/internal/models"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type WorkflowRepository struct {
	db *database.Database
}

func NewWorkflowRepository(db *database.Database) *WorkflowRepository {
	return &WorkflowRepository{db: db}
}

func (r *WorkflowRepository) InsertInput(ctx context.Context, input *models.FieldAnalysisInput) (*models.FieldAnalysisInput, error) {
	query, args, err := sq.Insert("field_analysis_inputs").
		Columns(
			"order_id",
			"index_name",
			"payload",
		).
		Values(
			input.OrderID,
			input.IndexName,
			input.Payload,
		).
		Suffix("RETURNING id, created_at").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(&input.ID, &input.CreatedAt)
	if err != nil {
		return nil, err
	}

	return input, nil
}

func (r *WorkflowRepository) GetInputByID(ctx context.Context, inputID uint64) (*models.FieldAnalysisInput, error) {
	query, args, err := sq.Select(
		"id",
		"order_id",
		"created_at",
		"index_name",
		"payload",
	).
		From("field_analysis_inputs").
		Where(sq.Eq{"id": inputID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	input := &models.FieldAnalysisInput{}
	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(
		&input.ID,
		&input.OrderID,
		&input.CreatedAt,
		&input.IndexName,
		&input.Payload,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return input, nil
}

func (r *WorkflowRepository) GetInputsByOrderId(ctx context.Context, orderID uint64) ([]*models.FieldAnalysisInput, error) {
	query, args, err := sq.Select(
		"id",
		"order_id",
		"created_at",
		"index_name",
		"payload",
	).
		From("field_analysis_inputs").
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

	var inputs []*models.FieldAnalysisInput
	for rows.Next() {
		input := &models.FieldAnalysisInput{}
		if err := rows.Scan(
			&input.ID,
			&input.OrderID,
			&input.CreatedAt,
			&input.IndexName,
			&input.Payload,
		); err != nil {
			return nil, err
		}
		inputs = append(inputs, input)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return inputs, nil
}

func (r *WorkflowRepository) InsertResult(ctx context.Context, result *models.FieldAnalysisResult) (*models.FieldAnalysisResult, error) {
	builder := sq.Insert("field_analysis_results").
		Columns(
			"input_id",
			"original_image",
			"index_image",
			"areas_with_full_ids_image",
			"index_with_bounds_image",
			"coordinates_array",
			"final_clusters",
			"field_mask",
			"canvas_bands",
			"canvas_index",
			"station_coords",
			"cluster_stats_df",
		).
		Values(
			result.InputID,
			result.OriginalImage,
			result.IndexImage,
			result.AreasWithFullIDsImage,
			result.IndexWithBoundsImage,
			result.CoordinatesArray,
			result.FinalClusters,
			result.FieldMask,
			result.CanvasBands,
			result.CanvasIndex,
			result.StationCoords,
			result.ClusterStatsDF,
		).
		Suffix("RETURNING id, created_at").
		PlaceholderFormat(sq.Dollar)

	query, args, err := builder.ToSql()
	if err != nil {
		return nil, err
	}

	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(&result.ID, &result.CreatedAt)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (r *WorkflowRepository) UpdateMergeResult(ctx context.Context, result *models.FieldAnalysisResult) error {
	builder := sq.Update("field_analysis_results").
		Set("areas_with_full_ids_image", result.AreasWithFullIDsImage).
		Set("index_with_bounds_image", result.IndexWithBoundsImage).
		Set("coordinates_array", result.CoordinatesArray).
		Where(sq.Eq{"id": result.ID}).
		PlaceholderFormat(sq.Dollar)

	query, args, err := builder.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build update query for result ID %d: %w", result.ID, err)
	}

	cmdTag, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute update for result ID %d: %w", result.ID, err)
	}
	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("no rows updated for result ID %d", result.ID)
	}

	return nil
}

func (r *WorkflowRepository) UpdateCalculateDronePathsResult(ctx context.Context, result *models.FieldAnalysisResult) error {
	builder := sq.Update("field_analysis_results").
		Set("areas_with_segments_and_full_ids", result.AreasWithSegmentsAndFullIDs).
		Set("drones_df", result.DronesDF).
		Set("segments_df", result.SegmentsDF).
		Set("segment_summary_df", result.SegmentSummaryDF).
		Where(sq.Eq{"id": result.ID}).
		PlaceholderFormat(sq.Dollar)

	query, args, err := builder.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build update query for result ID %d: %w", result.ID, err)
	}

	cmdTag, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute update for result ID %d: %w", result.ID, err)
	}
	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("no rows updated for result ID %d", result.ID)
	}

	return nil
}

func (r *WorkflowRepository) GetResultByInputID(ctx context.Context, inputID uint64) (*models.FieldAnalysisResult, error) {
	query, args, err := sq.Select(
		"id",
		"input_id",
		"created_at",
		"original_image",
		"index_image",
		"areas_with_full_ids_image",
		"index_with_bounds_image",
		"areas_with_segments_and_full_ids",
		"coordinates_array",
		"final_clusters",
		"field_mask",
		"canvas_bands",
		"canvas_index",
		"station_coords",
		"cluster_stats_df",
		"drones_df",
		"segments_df",
		"segment_summary_df",
	).
		From("field_analysis_results").
		Where(sq.Eq{"input_id": inputID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	result := &models.FieldAnalysisResult{}
	err = r.db.Pool.QueryRow(ctx, query, args...).Scan(
		&result.ID,
		&result.InputID,
		&result.CreatedAt,
		&result.OriginalImage,
		&result.IndexImage,
		&result.AreasWithFullIDsImage,
		&result.IndexWithBoundsImage,
		&result.AreasWithSegmentsAndFullIDs,
		&result.CoordinatesArray,
		&result.FinalClusters,
		&result.FieldMask,
		&result.CanvasBands,
		&result.CanvasIndex,
		&result.StationCoords,
		&result.ClusterStatsDF,
		&result.DronesDF,
		&result.SegmentsDF,
		&result.SegmentSummaryDF,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return result, nil
}
