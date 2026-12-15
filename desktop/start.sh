#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")/.."
port=${HTTP_PORT:-}
if [[ -z "$port" ]]; then
    address=$(docker compose port nginx 80 2>/dev/null || true)
    port=${address##*:}
fi
url="http://127.0.0.1:${port:-8080}/desk/index.html"
for browser in google-chrome-stable google-chrome chromium chromium-browser; do
    if command -v "$browser" >/dev/null; then
        exec "$browser" --app="$url" --window-size=1280,840
    fi
done
exec xdg-open "$url"
