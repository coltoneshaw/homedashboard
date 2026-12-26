#!/usr/bin/env bash
# compose-https-proof.sh: the https front door proved on a real Docker, in CI.
#
# 1. A network forced to 172.31.0.0/16 takes the top of Docker's default pool,
#    the way a second stack on the same box can.
# 2. The plain stack (https off: deploy/compose.yml alone) starts beside it and
#    creates only its default network, and the app stays on default under
#    every overlay. With the hearing and reading files on, the app still
#    reaches its database. A proxy of the household's own (plain Caddy
#    the proof starts beside it, not the https file) is trusted by its address:
#    through it the app records the real client, and the same forged header
#    sent straight to the app is ignored.
# 3. The same project with https on (COMPOSE_FILE=compose.yml:compose.https.yml,
#    the line README tells a household to put in deploy/.env) starts too, and
#    the https proofs pass: the root fetched and trusted, the stream, port 80,
#    the origin check, a forged X-Forwarded-For through Caddy and directly, and
#    the trust unset.
#
# Every host port it binds is a free one it picks at the start, so nothing
# else on the runner can hold it. If a step fails it prints who listens where.
#
# It removes only what it made: its own project, its own image and its decoy
# network. It never runs on a household box: make compose-https-proof is for CI.
set -euo pipefail

cd "$(dirname "$0")/../deploy"

suffix=$(od -An -N4 -tx1 /dev/urandom | tr -d ' \n')
export COMPOSE_PROJECT_NAME="homedashboard-proof-$suffix"
export IMAGE="$COMPOSE_PROJECT_NAME:proof"
decoy="$COMPOSE_PROJECT_NAME-decoy"
own="$COMPOSE_PROJECT_NAME-own-proxy"
proxy_ip=10.247.83.10

export POSTGRES_PASSWORD=proof
export HTTPS_SITE=localhost HTTPS_TLS=internal
# free N: N different free TCP ports on loopback, held open together while
# they are picked so no two are the same.
free() {
	python3 -c 'import socket,sys
s=[socket.socket() for _ in range(int(sys.argv[1]))]
for x in s: x.bind(("127.0.0.1",0))
print(" ".join(str(x.getsockname()[1]) for x in s))' "$1"
}
read -r app_port own_port https_port http_port <<<"$(free 4)"
export HTTPS_PORT=$https_port HTTPS_HTTP_PORT=$http_port
export PUBLIC_URL="https://localhost:$https_port" COOKIE_SECURE=true
export APP_PORT="127.0.0.1:$app_port"
app="http://127.0.0.1:$app_port" own_url="http://127.0.0.1:$own_port" front="https://localhost:$https_port"
echo "ports: app=$app_port household proxy=$own_port https=$https_port http=$http_port"
export AUTH_TRUSTED_PROXIES="$proxy_ip/32"
work=$(mktemp -d)

cleanup() {
	status=$?
	if [ "$status" != 0 ]; then
		docker compose ps -a || true
		docker compose logs --tail 40 https app || true
		echo "listening on the host:"
		ss -ltnp || true
	fi
	COMPOSE_FILE=compose.yml:compose.hear.yml:compose.read.yml:compose.https.yml docker compose down -v --remove-orphans || true
	docker rm -f "$own" >/dev/null 2>&1 || true
	docker network rm "$decoy" >/dev/null 2>&1 || true
	docker image rm "$IMAGE" >/dev/null 2>&1 || true
	rm -rf "$work"
	exit "$status"
}
trap cleanup EXIT

say() { printf '\n== %s\n' "$*"; }
fail() { echo "FAIL: $*" >&2; exit 1; }
retry() { for _ in $(seq 1 30); do "$@" && return 0; sleep 2; done; return 1; }

# recorded URL [curl args]: one write with a forged header; prints the address its log row holds.
recorded() {
	local url=$1 id
	shift
	id=$(curl -s "$@" -D - -o /dev/null -X POST -H 'X-Forwarded-For: 203.0.113.7' -H "Origin: ${url%%/api/*}" \
		-H 'Content-Type: application/json' -d '{}' "$url" | tr -d '\r' | awk 'tolower($1)=="x-request-id:"{print $2}')
	[ -n "$id" ] || fail "no request id from $url"
	sleep 1
	docker compose exec -T db psql -U homedashboard -d homedashboard -tAc "select ip from log_entries where request_id='$id'"
}
said() { docker compose logs app | grep -c "X-Forwarded-For came from a peer outside" || true; }

say "a network on 172.31.0.0/16, as a second stack can hold it"
docker network create --subnet 172.31.0.0/16 "$decoy" >/dev/null

say "the app keeps default under every overlay"
appnets() { COMPOSE_FILE=$1 docker compose config --format json | jq -r '.services.app.networks | keys | sort | join(",")'; }
for row in compose.yml=default compose.yml:compose.hear.yml=default,hear compose.yml:compose.read.yml=default,read \
	compose.yml:compose.https.yml=default,front compose.yml:compose.hear.yml:compose.read.yml:compose.https.yml=default,front,hear,read; do
	got=$(appnets "${row%%=*}")
	echo "${row%%=*}: $got"
	[ "$got" = "${row#*=}" ] || fail "with ${row%%=*} the app is on $got, not ${row#*=}"
done

say "https off: the plain stack starts beside it"
export COMPOSE_FILE=compose.yml
docker compose config --quiet
docker compose up -d --build --wait --wait-timeout 300 db app
nets=$(docker network ls --filter "label=com.docker.compose.project=$COMPOSE_PROJECT_NAME" --format '{{.Name}}')
echo "$nets"
case "$nets" in *_front*) fail "https off made a front network" ;; esac
[ "$nets" = "${COMPOSE_PROJECT_NAME}_default" ] || fail "a plain start made a network beside default"
for n in $nets; do
	sub=$(docker network inspect -f '{{range .IPAM.Config}}{{.Subnet}}{{end}}' "$n")
	case "$sub" in 10.247.83.*) fail "https off holds the https range on $n" ;; esac
done
retry curl -sf $app/api/v1/health -o /dev/null

say "hearing and reading on: the app still reaches its database"
COMPOSE_FILE=compose.yml:compose.hear.yml:compose.read.yml docker compose up -d --wait --wait-timeout 300 db app
retry curl -sf http://127.0.0.1:8080/api/v1/health -o /dev/null
COMPOSE_FILE=compose.yml docker compose up -d --wait db app

say "https off, behind a proxy of the household's own"
caddy_image=$(sed -n 's/^ *image: *\(caddy[^ ]*\).*/\1/p' compose.https.yml)
[ -n "$caddy_image" ] || fail "no caddy image in compose.https.yml"
docker run -d --name "$own" --network "${COMPOSE_PROJECT_NAME}_default" -p "127.0.0.1:$own_port:80" \
	"$caddy_image" caddy reverse-proxy --from :80 --to app:8080 >/dev/null
own_ip=$(docker inspect -f "{{(index .NetworkSettings.Networks \"${COMPOSE_PROJECT_NAME}_default\").IPAddress}}" "$own")
[ -n "$own_ip" ] || fail "the household's proxy has no address"
AUTH_TRUSTED_PROXIES="$own_ip/32" docker compose up -d --wait app
retry curl -sf $own_url/api/v1/health -o /dev/null
via=$(recorded $own_url/api/v1/session/claim)
direct=$(recorded $app/api/v1/session/claim)
echo "household proxy=$own_ip through it=$via directly=$direct"
[ -n "$via" ] && [ -n "$direct" ] || fail "a write left no address"
[ "$via" != "$own_ip" ] && [ "$via" != 203.0.113.7 ] || fail "through the household's proxy the app recorded $via"
[ "$direct" != 203.0.113.7 ] || fail "straight to the app the forged header was taken"
docker rm -f "$own" >/dev/null

say "https on: the same project with compose.https.yml"
export COMPOSE_FILE=compose.yml:compose.https.yml
docker compose config --quiet
docker compose up -d --wait --wait-timeout 300 db app
docker compose up -d https
docker compose ps
retry curl -sk -o /dev/null $front/
retry docker compose cp https:/data/caddy/pki/authorities/local/root.crt "$work/root.crt"
openssl x509 -in "$work/root.crt" -noout -subject -enddate
ca=(--cacert "$work/root.crt")

say "the copied root trusts the stream"
retry curl -sf "${ca[@]}" $front/api/v1/health -o /dev/null
curl -sI "${ca[@]}" $front/ | head -1 | grep -E " 200" >/dev/null || fail "https / is not 200"
echo | openssl s_client -connect "localhost:$https_port" -servername localhost -CAfile "$work/root.crt" 2>/dev/null \
	| grep -q "Verify return code: 0" || fail "openssl does not verify with the root"
if curl -sf $front/api/v1/health -o /dev/null; then fail "trusted without the root"; fi

say "port 80 redirects to https"
loc=$(curl -sI "http://localhost:$http_port/admin?x=1" | tr -d '\r' | awk 'tolower($1)=="location:"{print $2}')
# What the product sends today: the redirect names no port, so on an https
# port other than 443 it is wrong. Task t813 makes it name the published port.
[ "$loc" = "https://localhost/admin?x=1" ] || fail "port 80 sent location $loc"

say "the origin check"
claim() { curl -s "${ca[@]}" -o /dev/null -w '%{http_code}' -X POST -H "Origin: $1" -H 'Content-Type: application/json' -d '{}' $front/api/v1/session/claim; }
same=$(claim "$front") other=$(claim https://other.example)
echo "same=$same other=$other"
[ "$same" != "$other" ] || fail "another origin passes as this one"

say "a forged X-Forwarded-For, through Caddy and directly"
via=$(recorded $front/api/v1/session/claim "${ca[@]}")
direct=$(recorded $app/api/v1/session/claim)
echo "through Caddy=$via directly=$direct"
[ -n "$via" ] && [ -n "$direct" ] || fail "a write left no address"
[ "$via" != 203.0.113.7 ] && [ "$via" != "$proxy_ip" ] || fail "through Caddy the app recorded $via"
[ "$direct" != 203.0.113.7 ] || fail "directly the app took the forged header"
[ "$(said)" = 1 ] || fail "the untrusted peer was not said once"
recorded $app/api/v1/session/claim >/dev/null
[ "$(said)" = 1 ] || fail "the untrusted peer was said again"

say "the trust unset: every client is the proxy"
AUTH_TRUSTED_PROXIES='' docker compose up -d --wait app
retry curl -sf "${ca[@]}" $front/api/v1/health -o /dev/null
via=$(recorded $front/api/v1/session/claim "${ca[@]}")
echo "through Caddy, trust unset=$via"
[ "$via" = "$proxy_ip" ] || fail "with the trust unset the app recorded $via"
docker compose up -d --wait app

say "the front door holds its address, and keeps its root over a restart"
c=$(docker compose ps -q https)
got=$(docker inspect -f "{{(index .NetworkSettings.Networks \"${COMPOSE_PROJECT_NAME}_front\").IPAddress}}" "$c")
[ "$got" = "$proxy_ip" ] || fail "the front door is on $got"
docker compose restart https
retry curl -sf "${ca[@]}" $front/api/v1/health -o /dev/null

say "proved"
