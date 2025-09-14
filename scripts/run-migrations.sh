#!/bin/sh
set -e

echo "Waiting for PostgreSQL to be ready..."
until PGPASSWORD=postgres pg_isready -h postgres -p 5432 -U postgres; do
  echo "PostgreSQL is not ready yet - sleeping"
  sleep 2
done

echo "PostgreSQL is ready, running migrations..."
cd /app
./migrate -path /app/migrations -database "postgres://postgres:postgres@postgres:5432/postgres?sslmode=disable" up
echo "Migrations completed"