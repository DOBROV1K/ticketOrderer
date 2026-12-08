#!/bin/sh
set -eu

for database in catalog booking ticket; do
    psql -X -v ON_ERROR_STOP=1 -d postgres -v db="$database" <<'SQL'
SELECT format('CREATE DATABASE %I', :'db')
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = :'db') \gexec
SQL
done
