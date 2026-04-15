package models

import (
	"database/sql"
	"time"
)

type FieldAnalysisInput struct {
	ID        uint64         `db:"id"`
	OrderID   uint64         `db:"order_id"`
	CreatedAt time.Time      `db:"created_at"`
	IndexName sql.NullString `db:"index_name"`
	Payload   []byte         `db:"payload"`
}

type FieldAnalysisResult struct {
	ID        uint64    `db:"id"`
	InputID   uint64    `db:"input_id"`
	CreatedAt time.Time `db:"created_at"`

	OriginalImage               sql.NullString `db:"original_image"`
	IndexImage                  sql.NullString `db:"index_image"`
	AreasWithFullIDsImage       sql.NullString `db:"areas_with_full_ids_image"`
	IndexWithBoundsImage        sql.NullString `db:"index_with_bounds_image"`
	AreasWithSegmentsAndFullIDs sql.NullString `db:"areas_with_segments_and_full_ids"`

	CoordinatesArray sql.NullString `db:"coordinates_array"`
	FinalClusters    sql.NullString `db:"final_clusters"`
	FieldMask        sql.NullString `db:"field_mask"`
	CanvasBands      sql.NullString `db:"canvas_bands"`
	CanvasIndex      sql.NullString `db:"canvas_index"`
	StationCoords    sql.NullString `db:"station_coords"`
	ClusterStatsDF   sql.NullString `db:"cluster_stats_df"`
	DronesDF         sql.NullString `db:"drones_df"`
	SegmentsDF       sql.NullString `db:"segments_df"`
	SegmentSummaryDF sql.NullString `db:"segment_summary_df"`
}
