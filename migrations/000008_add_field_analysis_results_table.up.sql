CREATE TABLE IF NOT EXISTS field_analysis_results (
    id                               SERIAL PRIMARY KEY,
    input_id                         INTEGER NOT NULL,

    original_image                   TEXT,
    index_image                      TEXT,
    areas_with_full_ids_image        TEXT,
    index_with_bounds_image          TEXT,
    coordinates_array                JSONB,
    final_clusters                   JSONB,
    field_mask                       JSONB,
    canvas_bands                     JSONB,
    canvas_index                     JSONB,
    station_coords                   JSONB,
    cluster_stats_df                 JSONB,

    areas_with_segments_and_full_ids TEXT,
    drones_df                        JSONB,
    segments_df                      JSONB,
    segment_summary_df               JSONB,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (input_id) REFERENCES field_analysis_inputs(id)
);
