#!/bin/bash
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

# Compose schema files in dependency order
{
  cat "$SCRIPT_DIR/schemas/init-schema.sql"
  cat "$SCRIPT_DIR/schemas/app-user-schema.sql"
  cat "$SCRIPT_DIR/schemas/refresh-token-schema.sql"
  cat "$SCRIPT_DIR/schemas/selected-stores-schema.sql"
  cat "$SCRIPT_DIR/schemas/product-schema.sql"
  cat "$SCRIPT_DIR/schemas/store-product-schema.sql"
  cat "$SCRIPT_DIR/schemas/product-store-product-schema.sql"
  cat "$SCRIPT_DIR/schemas/woolworths-session-schema.sql"
  cat "$SCRIPT_DIR/schemas/paknsave-session-schema.sql"
} > "$SCRIPT_DIR/full-schema.sql"

# Compose query files
cat "$SCRIPT_DIR/queries"/*.sql > "$SCRIPT_DIR/full-queries.sql"

# Run sqlc generate
cd "$PROJECT_ROOT" && sqlc generate
