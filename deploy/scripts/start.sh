#!/bin/sh
set -eu
: "${API_ORIGIN:?API_ORIGIN is required for Nuxt SSR}"
exec "$@"
