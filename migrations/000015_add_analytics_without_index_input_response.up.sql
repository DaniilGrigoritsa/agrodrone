BEGIN;

ALTER TABLE field_analysis_inputs
ALTER COLUMN index_name DROP NOT NULL;

COMMIT;
