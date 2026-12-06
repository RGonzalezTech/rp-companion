#!/usr/bin/env bash
set -euo pipefail

# bootstrap.sh — one-command template personalization for the Wails v3 GUI Template.
# Replaces all placeholders, regenerates TypeScript bindings, and runs verify.
#
# Usage:   ./bootstrap.sh <app-name> <module-path>
# Example: ./bootstrap.sh my-app github.com/me/my-app

if [ $# -ne 2 ]; then
    echo "Usage: $0 <app-name> <module-path>"
    echo ""
    echo "  app-name     Slug for your app (e.g. my-app). Replaces 'gui-template'"
    echo "               in Taskfile.yml and main.go."
    echo "  module-path  Go module path (e.g. github.com/me/my-app). Replaces"
    echo "               'changeme' in go.mod, Go imports, and frontend bindings."
    echo ""
    echo "Example:"
    echo "  $0 my-app github.com/me/my-app"
    exit 1
fi

APP_NAME="$1"
MODULE_PATH="$2"

if [ -z "$APP_NAME" ] || [ -z "$MODULE_PATH" ]; then
    echo "Error: both app-name and module-path must be non-empty" >&2
    exit 1
fi

# Ensure wails3 is reachable (common Go install locations on Windows/MSYS2).
export PATH="/c/Program Files/Go/bin:$HOME/go/bin:$PATH"
if ! command -v wails3 &>/dev/null; then
    echo "Error: wails3 not found on PATH." >&2
    echo "Install it with:  go install github.com/wailsapp/wails/v3/cmd/wails3@latest" >&2
    exit 1
fi

echo "==> Bootstrapping '${APP_NAME}' with module path '${MODULE_PATH}'..."

# -----------------------------------------------------------------
# Step 1: Replace 'changeme' placeholder with the real module path.
# Uses '|' as the sed delimiter so forward slashes in Go module
# paths (github.com/me/my-app) never need escaping.
# -----------------------------------------------------------------
echo ""
echo "==> Replacing 'changeme' placeholder..."

FILES_CHANGEME=(
    "go.mod"
    "main.go"
    "internal/bridge/app_service.go"
    "internal/bridge/app_service_test.go"
    "internal/core/health/service_test.go"
    "frontend/src/lib/api-adapter.ts"
)

for f in "${FILES_CHANGEME[@]}"; do
    if [ -f "$f" ]; then
        perl -pi -e "s|changeme|${MODULE_PATH}|g" "$f"
        echo "  OK  $f"
    else
        echo "  SKIP  $f (not found)"
    fi
done

# -----------------------------------------------------------------
# Step 2: Replace 'gui-template' with the real app name.
# -----------------------------------------------------------------
echo ""
echo "==> Replacing 'gui-template' placeholder..."

FILES_APPNAME=(
    "Taskfile.yml"
    "main.go"
    "frontend/src/App.tsx"
    "playwright.config.ts"
    "build/windows/info.json"
)

for f in "${FILES_APPNAME[@]}"; do
    if [ -f "$f" ]; then
        perl -pi -e "s|gui-template|${APP_NAME}|g" "$f"
        echo "  OK  $f"
    else
        echo "  SKIP  $f (not found)"
    fi
done

# -----------------------------------------------------------------
# Step 3: Regenerate TypeScript bindings under the new module path.
# -----------------------------------------------------------------
echo ""
echo "==> Regenerating TypeScript bindings..."
wails3 generate bindings -ts -i -clean
echo "  OK  frontend/bindings/ regenerated"

# Stage the regenerated bindings so the verify gate's git-diff check passes.
# The old module-path bindings (changeme/) are deleted by -clean; the new
# ones are created. Staging both removes the stale-index diff that would
# otherwise fail check:bindings.
git add -A frontend/bindings

# -----------------------------------------------------------------
# Step 3.5: Install frontend dependencies so verify gate can run tests.
# -----------------------------------------------------------------
echo ""
echo "==> Installing frontend dependencies..."
cd frontend && npm ci && cd ..
echo "  OK  frontend/node_modules installed"

# -----------------------------------------------------------------
# Step 4: Run the full deterministic verification gate.
# -----------------------------------------------------------------
echo ""
echo "==> Running verification gate (go test + check bindings + frontend test)..."
wails3 task verify

echo ""
echo "============================================"
echo "  Bootstrap complete — all checks passed!"
echo "============================================"
echo ""
echo "  App name:    ${APP_NAME}"
echo "  Module path: ${MODULE_PATH}"
echo ""
echo "  Next steps:"
echo "    wails3 dev               # Start dev mode with hot reload"
echo "    wails3 task verify       # Re-run the verification gate"
