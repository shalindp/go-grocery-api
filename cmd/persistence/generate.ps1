$ErrorActionPreference = "Continue"

$ScriptDir = $PSScriptRoot
$SqlcDir = "$ScriptDir/sqlc"
$SqlcConfig = "$ScriptDir/sqlc.yaml"

Write-Host "=== SQLC Code Generation ===" -ForegroundColor Cyan
Write-Host "Script directory: $ScriptDir"
Write-Host "SQLC directory: $SqlcDir"
Write-Host ""

$SchemaFiles = @(
    "$SqlcDir/schemas/init-schema.sql"
    "$SqlcDir/schemas/app-user-schema.sql"
    "$SqlcDir/schemas/refresh-token-schema.sql"
    "$SqlcDir/schemas/selected-stores-schema.sql"
    "$SqlcDir/schemas/product-schema.sql"
    "$SqlcDir/schemas/store-product-schema.sql"
    "$SqlcDir/schemas/product-store-product-schema.sql"
    "$SqlcDir/schemas/woolworths-session-schema.sql"
    "$SqlcDir/schemas/paknsave-session-schema.sql"
)

Write-Host "=== Composing Schema Files ===" -ForegroundColor Cyan

foreach ($file in $SchemaFiles) {
    if (Test-Path $file) {
        Write-Host "  [OK] $file" -ForegroundColor Green
    } else {
        Write-Host "  [MISSING] $file" -ForegroundColor Red
        throw "Schema file not found: $file"
    }
}

Write-Host ""
Write-Host "Writing combined schema to: $SqlcDir/full-schema.sql" -ForegroundColor Yellow

try {
    $SchemaFiles | ForEach-Object { Get-Content $_ } | Set-Content "$SqlcDir/full-schema.sql"
    Write-Host "Schema composition complete." -ForegroundColor Green
} catch {
    Write-Host "Failed to compose schema files: $_" -ForegroundColor Red
    throw
}

Write-Host ""
Write-Host "=== Composing Query Files ===" -ForegroundColor Cyan

$QueryFiles = Get-ChildItem -Path "$SqlcDir/queries" -Filter "*.sql" -ErrorAction SilentlyContinue
if ($QueryFiles) {
    foreach ($file in $QueryFiles) {
        Write-Host "  [OK] $($file.Name)" -ForegroundColor Green
    }

    Write-Host ""
    Write-Host "Writing combined queries to: $SqlcDir/full-queries.sql" -ForegroundColor Yellow

    try {
        Get-Content "$SqlcDir/queries/*.sql" | Set-Content "$SqlcDir/full-queries.sql"
        Write-Host "Query composition complete." -ForegroundColor Green
    } catch {
        Write-Host "Failed to compose query files: $_" -ForegroundColor Red
        throw
    }
} else {
    Write-Host "  [WARNING] No query files found in $SqlcDir/queries" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "=== Creating Reset DB Script ===" -ForegroundColor Cyan

$ResetDbContent = @"
-- Reset database: drop all tables in correct order (respecting foreign keys)
DROP TABLE IF EXISTS product_store_product;
DROP TABLE IF EXISTS store_product;
DROP TABLE IF EXISTS product;
DROP TABLE IF EXISTS selected_stores;
DROP TABLE IF EXISTS refresh_token;
DROP TABLE IF EXISTS app_user;
DROP TABLE IF EXISTS woolworths_session;
DROP TABLE IF EXISTS paknsave_session;
"@

try {
    Set-Content -Path "$SqlcDir/reset-db.sql" -Value $ResetDbContent
    Write-Host "Reset DB script created: $SqlcDir/reset-db.sql" -ForegroundColor Green
} catch {
    Write-Host "Failed to create reset-db.sql: $_" -ForegroundColor Red
    throw
}

Write-Host ""
Write-Host "=== Running SQLC Generate ===" -ForegroundColor Cyan
Write-Host "Config file: $SqlcConfig" -ForegroundColor Yellow

$output = & sqlc generate -f "$SqlcConfig" 2>&1
$exitCode = $LASTEXITCODE

if ($exitCode -eq 0) {
    Write-Host "SQLC generate completed successfully." -ForegroundColor Green
    if ($output) {
        Write-Host $output
    }
} else {
    Write-Host "SQLC generate failed with exit code: $exitCode" -ForegroundColor Red
    Write-Host ""
    Write-Host "=== SQLC Error Output ===" -ForegroundColor Red
    if ($output) {
        Write-Host $output -ForegroundColor Red
    }
    Write-Host ""
    exit $exitCode
}

Write-Host ""
Write-Host "=== Done ===" -ForegroundColor Cyan
