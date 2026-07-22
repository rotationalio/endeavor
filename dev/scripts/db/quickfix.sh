#!/bin/bash

export PGPASSWORD=theeaglefliesatdawn
export PGUSER=rotational
export PGHOST=localhost
export PGPORT=6543
export PGDATABASE=endeavor

# psql -c "ALTER TABLE experiments ALTER COLUMN model_id DROP NOT NULL"
# psql -c "ALTER TABLE experiments ALTER COLUMN input_type DROP NOT NULL"
# psql -c "ALTER TABLE experiments ALTER COLUMN input_modality DROP NOT NULL"
# psql -c "ALTER TABLE experiments ALTER COLUMN output_type DROP NOT NULL"
# psql -c "ALTER TABLE experiments ALTER COLUMN output_modality DROP NOT NULL"

# psql -c "ALTER TABLE experiments ALTER COLUMN model_id SET DEFAULT NULL"
# psql -c "ALTER TABLE experiments ALTER COLUMN input_type SET DEFAULT NULL"
# psql -c "ALTER TABLE experiments ALTER COLUMN input_modality SET DEFAULT NULL"
# psql -c "ALTER TABLE experiments ALTER COLUMN output_type SET DEFAULT NULL"
# psql -c "ALTER TABLE experiments ALTER COLUMN output_modality SET DEFAULT NULL"

psql -c "ALTER TABLE test_case_versions RENAME COLUMN input_data TO context;"
psql -c "ALTER TABLE test_case_versions RENAME COLUMN input_type TO context_type;"
