#!/usr/bin/env bash
#
# Starts the container image given as $1, of the kind $2 ("frontend" or
# "api"), and asserts it serves its part of the site the way the Helm chart
# runs it: health, readiness and metrics on the admin listener, and on the
# public one the prerendered home page in each locale, robots.txt and the
# sitemap for the frontend, or the API routes and no page for the API. Run
# by the docker-build job in .github/workflows/checks.yaml right after it
# builds and loads the image, so this never needs a registry.
#
# The container starts with no secret at all, and with the invented values below
# where the service requires one: without CHALLENGE_KEY and
# SMTP_HOST the contact form answers 503 and everything else still serves.
set -euo pipefail

if [[ $# -ne 2 || ($2 != "frontend" && $2 != "api") ]]; then
  echo "usage: $0 <image-ref> frontend|api" >&2
  exit 1
fi

image="$1"
kind="$2"
container="ostendorf-tech-smoke-$$"
base_url="http://127.0.0.1:8080"
admin_url="http://127.0.0.1:8081"
ready_timeout=30
fail=0

cleanup() {
  local status=$?
  if [[ $status -ne 0 ]]; then
    echo "---- ${container} logs ----" >&2
    docker logs "$container" 2>&1 || true
    echo "---- end ${container} logs ----" >&2
  fi
  docker rm --force "$container" >/dev/null 2>&1 || true
  exit "$status"
}
trap cleanup EXIT

# ALLOW_PLAIN_HTTP matches docker-compose.yaml's own local run: this
# script talks to the container directly over plain HTTP, with nothing
# terminating TLS in front of it, unlike the chart's own default.
#
# The frontend refuses to start without an operator, so it gets an invented one: the five
# required OPERATOR_* values, none of them a real person or address. The API refuses to start
# without CONTACT_TO, so it gets an invented recipient on the reserved domain example.test.
operator_env=()
case "$kind" in
  frontend)
    operator_env=(
      --env "OPERATOR_NAME=Smoke Test Operator"
      --env "OPERATOR_STREET=Example Street 1"
      --env "OPERATOR_POSTAL_CODE=12345"
      --env "OPERATOR_CITY=Exampletown"
      --env "OPERATOR_EMAIL=operator@example.test"
    )
    ;;
  api)
    operator_env=(--env "CONTACT_TO=inbox@example.test")
    ;;
esac

docker run \
  --detach \
  --name "$container" \
  --publish "127.0.0.1:8080:8080" \
  --publish "127.0.0.1:8081:8081" \
  --env "ALLOW_PLAIN_HTTP=true" \
  ${operator_env[@]+"${operator_env[@]}"} \
  "$image" >/dev/null

# wait_for_health polls /healthz on the admin listener for up to
# ready_timeout seconds, failing immediately once the container itself
# has exited rather than waiting out the full timeout for a process that
# is already gone.
wait_for_health() {
  local elapsed=0 state exit_code
  while ((elapsed < ready_timeout)); do
    state="$(docker inspect --format '{{.State.Running}}' "$container" 2>/dev/null || echo false)"
    if [[ $state != "true" ]]; then
      exit_code="$(docker inspect --format '{{.State.ExitCode}}' "$container" 2>/dev/null || echo unknown)"
      echo "${container} exited early with code ${exit_code}" >&2
      return 1
    fi
    if curl --fail --silent --show-error --max-time 2 "${admin_url}/healthz" >/dev/null 2>&1; then
      return 0
    fi
    sleep 1
    elapsed=$((elapsed + 1))
  done
  echo "timed out after ${ready_timeout}s waiting for /healthz" >&2
  return 1
}

if ! wait_for_health; then
  exit 1
fi

# assert_status and assert_contains each record a failure and keep
# going, the same way internal/config aggregates every problem into one
# report instead of stopping at the first one. Both default to base_url,
# the public listener; a third argument points at a different one, the
# admin listener's admin_url.
assert_status() {
  local path="$1" want="$2" url="${3:-$base_url}" got
  got="$(curl --silent --output /dev/null --write-out '%{http_code}' "${url}${path}")" || got=""
  if [[ $got != "$want" ]]; then
    echo "GET ${url}${path}: want status ${want}, got \"${got}\"" >&2
    fail=1
  fi
}

assert_contains() {
  local path="$1" needle="$2" url="${3:-$base_url}" body
  body="$(curl --silent "${url}${path}")" || body=""
  if [[ $body != *"$needle"* ]]; then
    echo "GET ${url}${path}: missing \"${needle}\"" >&2
    fail=1
  fi
}

assert_status "/healthz" "200" "$admin_url"
assert_status "/readyz" "200" "$admin_url"
assert_status "/metrics" "200" "$admin_url"

# The public listener answers none of the admin routes.
assert_status "/metrics" "404"

case "$kind" in
  frontend)
    # id="hero-title" is structural markup on the home page's hero section
    # (web/src/views/HomeView.vue), not copy: it exists only in the
    # prerendered page, never in the empty SPA shell web/index.html ships.
    # Asserting on it proves the prerendered HTML survived into this image.
    assert_status "/de/" "200"
    assert_contains "/de/" 'id="hero-title"'
    assert_status "/en/" "200"
    assert_contains "/en/" 'id="hero-title"'
    assert_status "/robots.txt" "200"
    assert_status "/sitemap.xml" "200"
    # The frontend serves no API: the Ingress routes /api to the API image.
    assert_status "/api/v1/instagram" "404"
    ;;
  api)
    # The feed section's read answers from an empty cache without a feed
    # service, and the API serves no page.
    assert_status "/api/v1/instagram" "200"
    assert_status "/de/" "404"
    assert_status "/sitemap.xml" "404"
    ;;
esac

if [[ $fail -ne 0 ]]; then
  echo "smoke test failed" >&2
  exit 1
fi

echo "smoke test passed"
