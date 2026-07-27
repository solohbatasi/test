#!/bin/sh
set -eu
: "${DATABASE_URL:?DATABASE_URL is required}"
exec goose -dir /migrations postgres "$DATABASE_URL" up
