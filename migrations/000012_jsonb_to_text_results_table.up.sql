ALTER TABLE field_analysis_results
    ALTER COLUMN coordinates_array    TYPE TEXT USING coordinates_array::TEXT,
    ALTER COLUMN final_clusters       TYPE TEXT USING final_clusters::TEXT,
    ALTER COLUMN field_mask           TYPE TEXT USING field_mask::TEXT,
    ALTER COLUMN canvas_bands         TYPE TEXT USING canvas_bands::TEXT,
    ALTER COLUMN canvas_index         TYPE TEXT USING canvas_index::TEXT,
    ALTER COLUMN station_coords       TYPE TEXT USING station_coords::TEXT,
    ALTER COLUMN cluster_stats_df     TYPE TEXT USING cluster_stats_df::TEXT,
    ALTER COLUMN drones_df            TYPE TEXT USING drones_df::TEXT,
    ALTER COLUMN segments_df          TYPE TEXT USING segments_df::TEXT,
    ALTER COLUMN segment_summary_df   TYPE TEXT USING segment_summary_df::TEXT;
