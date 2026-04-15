BEGIN;

UPDATE field_analysis_inputs
SET index_name = 'NDVI' WHERE index_name IS NULL;

ALTER TABLE field_analysis_inputs
ALTER COLUMN index_name SET NOT NULL;

COMMIT;
