#!/usr/bin/env bash
# Builds Dockerfile.plugins and the sample plugin, runs the image and checks that the
# plugin works and that a file whose digest is not listed is refused.
#
#   scripts/plugin-image-smoke.sh [default-image]
#
# With a default (static) image it also checks that this one says it cannot load plugins.
# Works under Docker-in-Docker: no bind mounts, no published ports. Removes what it creates.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

DEFAULT_IMAGE="${1:-}"
ID="arcana-plugin-smoke-$$-$(date +%s)"
WORK="$(mktemp -d)"
SERVER_IMAGE="$ID:server"
PLUGIN_IMAGE="$ID:plugin"

cleanup() {
    rc=$?
    trap - EXIT
    if [ "$rc" -ne 0 ]; then docker logs --tail 60 "$ID-server" 2>&1 || true; fi
    docker rm -fv "$ID-server" "$ID-static" "$ID-plugin" "$ID-pg" "$ID-redis" >/dev/null 2>&1 || true
    docker network rm "$ID" >/dev/null 2>&1 || true
    docker rmi "$SERVER_IMAGE" "$PLUGIN_IMAGE" >/dev/null 2>&1 || true
    rm -rf "${WORK:?}"
    exit "$rc"
}
trap cleanup EXIT
trap 'exit 1' INT TERM ALRM

fail() { echo "plugin-image-smoke: FAIL: $*" >&2; exit 1; }

wait_for() { # <description> <command...>
    what="$1"; shift
    for _ in $(seq 1 90); do
        if "$@" >/dev/null 2>&1; then return 0; fi
        sleep 2
    done
    fail "timed out waiting for $what"
}

sha256() { if command -v sha256sum >/dev/null; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d' ' -f1; }

docker build -f Dockerfile.plugins --target plugin -t "$PLUGIN_IMAGE" .
docker build -f Dockerfile.plugins -t "$SERVER_IMAGE" .
docker create --name "$ID-plugin" "$PLUGIN_IMAGE" none >/dev/null
docker cp "$ID-plugin":/hello.so "$WORK/hello.so"
cp "$WORK/hello.so" "$WORK/unlisted.so"
printf 'x' >> "$WORK/unlisted.so"
chmod 644 "$WORK"/*.so
ALLOWED="$(sha256 "$WORK/hello.so")"
UNLISTED="$(sha256 "$WORK/unlisted.so")"

# Throwaway credentials for this run only.
SECRET="$(od -An -N32 -tx1 /dev/urandom | tr -d ' \n')"
docker network create "$ID" >/dev/null
docker run -d --name "$ID-pg" --network "$ID" -e POSTGRES_PASSWORD="$SECRET" -e POSTGRES_DB=arcana postgres:17-alpine >/dev/null
docker run -d --name "$ID-redis" --network "$ID" redis:8-alpine >/dev/null
wait_for "PostgreSQL" docker exec "$ID-pg" pg_isready -h "$ID-pg" -U postgres -d arcana
wait_for "Redis" docker exec "$ID-redis" redis-cli ping

create_server() { # <name> <image>
    docker create --name "$1" --network "$ID" \
        -e JWT_SECRET="$SECRET" -e GRPC_SHARED_SECRET="$SECRET" \
        -e ARCANA_DATABASE_DRIVER=postgres -e ARCANA_DATABASE_HOST="$ID-pg" -e ARCANA_DATABASE_PORT=5432 \
        -e ARCANA_DATABASE_NAME=arcana -e ARCANA_DATABASE_USER=postgres -e ARCANA_DATABASE_PASSWORD="$SECRET" \
        -e ARCANA_REDIS_HOST="$ID-redis" -e ARCANA_DEPLOYMENT_PROTOCOL=http \
        -e ARCANA_PLUGIN_AUTO_LOAD=true -e ARCANA_PLUGIN_ALLOWED_SHA256="$ALLOWED" \
        "$2" >/dev/null
}
wait_healthy() { # <container>
    for _ in $(seq 1 90); do
        if health "$1" >/dev/null 2>&1; then return 0; fi
        [ "$(docker inspect -f '{{.State.Running}}' "$1")" = true ] || { docker logs --tail 20 "$1"; fail "$1 exited"; }
        sleep 2
    done
    fail "timed out waiting for $1"
}
health() { docker exec "$1" wget -q -O- http://127.0.0.1:8080/health; }
logged() { # <container> <text>
    docker logs "$1" > "$WORK/log" 2>&1
    grep -qF "$2" "$WORK/log"
}

create_server "$ID-server" "$SERVER_IMAGE"
docker cp "$WORK/hello.so" "$ID-server":/app/plugins/hello.so
docker cp "$WORK/unlisted.so" "$ID-server":/app/plugins/unlisted.so
docker start "$ID-server" >/dev/null
wait_healthy "$ID-server"

API=http://127.0.0.1:8080/api/v1
TOKEN="$(docker exec "$ID-server" wget -q -O- --header 'Content-Type: application/json' \
    --post-data '{"username":"smoke","email":"smoke@example.com","password":"Sm0ke!pass"}' "$API/auth/register" \
    | sed -n 's/.*"access_token":"\([^"]*\)".*/\1/p')"
[ -n "$TOKEN" ] || fail "registration returned no access token"

BODY="$(docker exec "$ID-server" wget -q -O- --header "Authorization: Bearer $TOKEN" "$API/ext/hello/greet/Ada")" \
    || fail "the plugin route did not answer"
[ "$BODY" = '{"caller":"smoke","message":"Hello, Ada"}' ] || fail "unexpected answer from the plugin route: $BODY"
echo "ok: plugin route answers with a token: $BODY"

if docker exec "$ID-server" wget -S -O- "$API/ext/hello/greet/Ada" > "$WORK/anonymous" 2>&1; then
    fail "the plugin route answers without a token"
fi
grep -q ' 401 ' "$WORK/anonymous" || fail "the plugin route without a token is not 401: $(cat "$WORK/anonymous")"
echo "ok: plugin route without a token is 401"

logged "$ID-server" "sha256 $UNLISTED is not listed in plugin.allowed_sha256" || fail "the unlisted file was not refused"
echo "ok: file with an unlisted digest is refused"

if [ -n "$DEFAULT_IMAGE" ]; then
    create_server "$ID-static" "$DEFAULT_IMAGE"
    docker start "$ID-static" >/dev/null
    wait_healthy "$ID-static"
    logged "$ID-static" "this server binary cannot load native plugins" || fail "the default image does not say that it cannot load plugins"
    echo "ok: default image starts and says that it cannot load plugins"
fi
echo "plugin-image-smoke: PASS"
