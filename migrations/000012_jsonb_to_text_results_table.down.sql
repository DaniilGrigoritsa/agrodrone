ALTER TABLE field_analysis_results
    ALTER COLUMN coordinates_array    TYPE JSONB USING coordinates_array::JSONB,
    ALTER COLUMN final_clusters       TYPE JSONB USING final_clusters::JSONB,
    ALTER COLUMN field_mask           TYPE JSONB USING field_mask::JSONB,
    ALTER COLUMN canvas_bands         TYPE JSONB USING canvas_bands::JSONB,
    ALTER COLUMN canvas_index         TYPE JSONB USING canvas_index::JSONB,
    ALTER COLUMN station_coords       TYPE JSONB USING station_coords::JSONB,
    ALTER COLUMN cluster_stats_df     TYPE JSONB USING cluster_stats_df::JSONB,
    ALTER COLUMN drones_df            TYPE JSONB USING drones_df::JSONB,
    ALTER COLUMN segments_df          TYPE JSONB USING segments_df::JSONB,
    ALTER COLUMN segment_summary_df   TYPE JSONB USING segment_summary_df::JSONB;
