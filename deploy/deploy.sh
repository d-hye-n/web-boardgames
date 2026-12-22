#!/usr/bin/env bash
# Deploy Web Boardgames to a Linux (x86_64) server over SSH.
#
#   deploy/deploy.sh setup   one-time: Caddy (HTTPS), folders, systemd service, firewall rules for 80/443
#   deploy/deploy.sh full    build + upload binary and UI, restart (rooms in progress reset)
#   deploy/deploy.sh web     upload UI files only, no restart (rooms in progress keep going)
#   deploy/deploy.sh status  service state and /healthz
#
# Server settings come from deploy/.env (not committed), for example:
#   DEPLOY_HOST=ubuntu@203.0.113.10
#   DEPLOY_KEY=~/.ssh/oci-key
#   ACME_EMAIL=you@example.com   # TLS account e-mail, used by `setup`
#   STATS_KEY=<long random text>  # opens /usage.html#<key>; without it the page stays shut
set -euo pipefail

cd "$(dirname "$0")/.."
[ -f deploy/.env ] && . deploy/.env
: "${DEPLOY_HOST:?set DEPLOY_HOST in deploy/.env}"
DEPLOY_KEY="${DEPLOY_KEY:-}"
DEPLOY_KEY="${DEPLOY_KEY/#\~/$HOME}"
ROOT=/opt/webboardgames
KEEP=5

ssh_opts=(-o BatchMode=yes -o ConnectTimeout=15)
[ -n "$DEPLOY_KEY" ] && ssh_opts+=(-i "$DEPLOY_KEY")
remote() { ssh "${ssh_opts[@]}" "$DEPLOY_HOST" "$@"; }

stamp="$(date -u +%Y%m%d%H%M%S)"
version="$(git describe --always --dirty)"

upload_web() {
  local dir="$ROOT/webs/$stamp"
  echo "→ UI files → $dir"
  tar -C cmd/server/web -czf - . | remote "sudo mkdir -p '$dir' && sudo tar -xzf - -C '$dir' && sudo chmod -R a+rX '$dir'"
  # Swap the web symlink in one rename so no request sees a half-copied folder.
  remote "cd $ROOT && sudo ln -sfn 'webs/$stamp' web.tmp && sudo mv -Tf web.tmp web && ls -1dt webs/* | tail -n +$((KEEP + 1)) | xargs -r sudo rm -rf"
}

# The systemd unit and the key for the usage page, which goes through stdin so
# it shows up in no process list.
install_service() {
  remote "sudo tee /etc/systemd/system/webboardgames.service >/dev/null" < deploy/webboardgames.service
  printf 'STATS_KEY=%s\n' "${STATS_KEY:-}" | remote "sudo install -m 600 /dev/stdin /etc/webboardgames.env && sudo systemctl daemon-reload"
}

health() {
  remote "for i in \$(seq 1 20); do curl -fsS http://127.0.0.1:8080/healthz && exit 0; sleep 0.5; done; exit 1"
}

case "${1:-}" in
  setup)
    remote "sudo mkdir -p $ROOT/releases $ROOT/webs"
    install_service
    # Oracle's Ubuntu image rejects everything not listed before its final REJECT rule.
    remote "for p in 80 443; do sudo iptables -C INPUT -p tcp --dport \$p -m state --state NEW -j ACCEPT 2>/dev/null || sudo iptables -I INPUT 5 -p tcp --dport \$p -m state --state NEW -j ACCEPT; done; (command -v netfilter-persistent >/dev/null && sudo netfilter-persistent save >/dev/null) || true"
    # Caddy from its official apt repository; it fetches and renews the TLS certificate itself.
    remote "command -v caddy >/dev/null || { sudo apt-get install -y -qq debian-keyring debian-archive-keyring apt-transport-https curl >/dev/null && curl -1sLf https://dl.cloudsmith.io/public/caddy/stable/gpg.key | sudo gpg --dearmor --yes -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg && curl -1sLf https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt | sudo tee /etc/apt/sources.list.d/caddy-stable.list >/dev/null && sudo apt-get update -qq && sudo apt-get install -y -qq caddy >/dev/null; }"
    # The Caddyfile reads the ACME e-mail from the caddy unit's environment.
    : "${ACME_EMAIL:?set ACME_EMAIL in deploy/.env}"
    remote "sudo mkdir -p /etc/systemd/system/caddy.service.d && printf '[Service]\nEnvironment=ACME_EMAIL=%s\n' '$ACME_EMAIL' | sudo tee /etc/systemd/system/caddy.service.d/acme-email.conf >/dev/null && sudo systemctl daemon-reload"
    remote "sudo tee /etc/caddy/Caddyfile >/dev/null" < deploy/Caddyfile
    remote "sudo systemctl daemon-reload && sudo systemctl enable webboardgames >/dev/null 2>&1 && sudo systemctl restart webboardgames && sudo caddy validate --config /etc/caddy/Caddyfile >/dev/null && sudo systemctl enable caddy >/dev/null 2>&1 && sudo systemctl reload-or-restart caddy; echo setup done"
    ;;
  full)
    echo "→ build linux/amd64 ($version)"
    mkdir -p dist
    GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=$version" -o dist/webboardgames-linux-amd64 ./cmd/server
    rel="$ROOT/releases/$stamp-$version"
    echo "→ binary → $rel"
    remote "sudo mkdir -p '$rel' && sudo tee '$rel/webboardgames' >/dev/null && sudo chmod 755 '$rel/webboardgames'" < dist/webboardgames-linux-amd64
    upload_web
    install_service
    prev="$(remote "readlink $ROOT/current || true")"
    remote "cd $ROOT && sudo ln -sfn '$rel' current.tmp && sudo mv -Tf current.tmp current && sudo systemctl restart webboardgames"
    if health; then
      echo
      remote "cd $ROOT && ls -1dt releases/* | tail -n +$((KEEP + 1)) | xargs -r sudo rm -rf"
      echo "✓ deployed $version"
    else
      echo "✗ health check failed" >&2
      if [ -n "$prev" ]; then
        echo "→ rolling back to $prev" >&2
        remote "cd $ROOT && sudo ln -sfn '$prev' current.tmp && sudo mv -Tf current.tmp current && sudo systemctl restart webboardgames"
      fi
      remote "sudo journalctl -u webboardgames -n 30 --no-pager" >&2 || true
      exit 1
    fi
    ;;
  web)
    upload_web
    echo "✓ UI updated ($version), no restart"
    ;;
  status)
    remote "systemctl is-active webboardgames; readlink $ROOT/current; readlink $ROOT/web; curl -fsS http://127.0.0.1:8080/healthz; echo"
    ;;
  *)
    sed -n '2,11p' "$0"
    exit 1
    ;;
esac
