# Deploying DownRadar to a Linux VM with Docker Compose

This builds the images from the source on the VM and runs the whole stack:
Postgres (volume), Redis, the Go API (migrations and the vendor poller start
with it), the Nuxt frontend, and Caddy in front. Only Caddy publishes ports
(80, 443). The browser never talks to the API directly: Nuxt proxies `/api/v1/**`
to it on the compose network, so no CORS or second public URL is involved.

This is separate from `compose.prod.yml`, which serves the registry/CI deploy
for downradar.info and expects prebuilt images.

Tested in a sandbox: images build, all five containers go healthy, migrations
run, `downradar-seed` loads 75 vendors, and the site and `/api/v1/vendors` answer
through Caddy. Not tested: Let's Encrypt (needs a real domain), email, OAuth,
and a clean-VM Docker install. The sandbox had no outbound DNS from containers,
so vendor polling was not exercised.

## 1. VM requirements

Ubuntu 22.04/24.04 or Debian 12, 2 vCPU, 2 GB RAM (the frontend build needs
about 1.5 GB; add 2 GB swap on smaller machines), 10 GB disk. Open inbound
80 and 443 (and 22) in the cloud firewall. Outbound HTTPS must work, because the
poller fetches vendor status pages.

## 2. Install Docker

```bash
curl -fsSL https://get.docker.com | sudo sh
sudo usermod -aG docker "$USER"   # log out and back in afterwards
docker compose version            # needs the v2 plugin
```

## 3. Clone and configure

```bash
git clone https://github.com/pras-labs/downradar.git
cd downradar
cp deploy/vm/env.example .env
```

Edit `.env` and replace every `CHANGE_ME`. Generate secrets with
`openssl rand -hex 32` for `INTERNAL_TOKEN` and `APP_KEY`; pick any strong
`POSTGRES_PASSWORD`.

Two choices decide the rest:

- Plain HTTP on the VM's IP (default): `SITE_ADDRESS=:80`,
  `PUBLIC_URL=http://<vm-ip>`, `SESSION_COOKIE_SECURE=false`. The session cookie
  is `Secure` by default in the app, and a browser drops it over HTTP, so signing
  in only works with `false` here.
- A domain with automatic HTTPS: point its A record at the VM, then
  `SITE_ADDRESS=downradar.example.com`, `PUBLIC_URL=https://downradar.example.com`,
  `SESSION_COOKIE_SECURE=true`. Caddy gets the certificate on first request.

`SMTP_ADDR` is empty, so alerts and email sign in are off. Set `SMTP_ADDR`,
`SMTP_USER`, `SMTP_PASSWORD` and `MAIL_FROM` to turn them on. GitHub, Google,
Slack and Discord sign in stay off until their client ids are set and the
callback URL (`PUBLIC_URL` + `/api/v1/auth/<provider>/callback`) is registered.

## 4. Start

All commands go through a wrapper that selects the compose file and `.env`:

```bash
deploy/vm/dr.sh up -d --build        # first build takes several minutes
deploy/vm/dr.sh run --rm api downradar-seed -file /app/seed/vendors.yaml
deploy/vm/dr.sh run --rm api downradar-user -email you@example.com -name "You" -role admin
```

The seed is needed once; without it the vendor list is empty. It only upserts,
so re-running is safe.

## 5. Verify

```bash
deploy/vm/dr.sh ps                        # db, redis, api, web, caddy: healthy/running
curl -s localhost/api/v1/vendors | head -c 200
```

Then open `PUBLIC_URL` in a browser. Vendors fill in as the first polls finish
(within a minute or so).

## 6. Test a PR branch

The open PRs are #1 (incident banner, `claude/project-thread-ctin3d`) and #2
(favourites, `claude/project-thread-pmljgg`). Each is based on `main`.

```bash
git fetch origin
git checkout claude/project-thread-ctin3d      # PR #1 alone
deploy/vm/dr.sh up -d --build
```

For both together, build a throwaway merge locally on the VM (not pushed):

```bash
git checkout -B test-combined origin/main
git merge --no-edit origin/claude/project-thread-ctin3d origin/claude/project-thread-pmljgg
deploy/vm/dr.sh up -d --build
```

If the merge conflicts, test them one at a time. Migrations run on API start and
are not reversible by switching branches: if PR #1 added one, going back to
`main` leaves that schema in place. To test cleanly, wipe with
`deploy/vm/dr.sh down -v` (deletes the database) and start again.

## 7. Update, logs, stop

```bash
git pull                                   # or checkout another branch
deploy/vm/dr.sh up -d --build              # rebuilds only what changed
deploy/vm/dr.sh logs -f api                # also: web, caddy, db
deploy/vm/dr.sh restart api                # after editing services.yaml
deploy/vm/dr.sh down                       # stop, keep data
deploy/vm/dr.sh down -v                    # stop and DELETE all data
```

`.env` changes need `deploy/vm/dr.sh up -d` (restart alone does not re-read it).

## 8. Back up and restore the database

```bash
deploy/vm/dr.sh exec -T db pg_dump -U downradar -Fc downradar > downradar-$(date +%F).dump

# restore into a running stack
deploy/vm/dr.sh exec -T db pg_restore -U downradar -d downradar --clean --if-exists < downradar-2026-01-01.dump
```

Use your `POSTGRES_USER`/`POSTGRES_DB` if you changed them. Keep `.env` in the
backup too: losing `APP_KEY` makes saved webhook secrets unreadable.

## Troubleshooting

- Frontend build killed or "exit 137": out of memory. Add swap.
- Sign in succeeds but you are not logged in: `SESSION_COOKIE_SECURE=true` over
  plain HTTP.
- Port 80 in use: stop the host's nginx/apache, or change the `ports` mapping.
- Caddy cannot get a certificate: DNS not pointing at the VM, or 80/443 blocked.
- Docker publishes ports around `ufw`; use the cloud provider's firewall to
  restrict access.
