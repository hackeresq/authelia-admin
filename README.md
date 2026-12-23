# authelia-admin

A web admin for [Authelia](https://www.authelia.com) that runs as a sidecar container. Authelia has no admin API, so
authelia-admin manages it through the files Authelia loads, on a volume both containers share.

- **Getting started**: a setup wizard that writes Authelia's first `configuration.yml` and creates the first
  administrator.
- **Users**: create, edit, disable, and delete the users in Authelia's users file, and set their passwords and groups.
- **Clients**: manage OpenID Connect clients, then deploy them to Authelia with one click.

It's built with [Laravel for Go](https://laravel.com/go), Inertia, React, and Tailwind.

> [!WARNING]
> This is a hobby project built to tinker with Laravel for Go, which is itself in beta. Whoever can sign in to it
> controls every account Authelia protects, so don't expose it to the internet.

## Quick start

```bash
git clone https://github.com/hackeresq/authelia-admin.git
```

```bash
cd authelia-admin && docker compose up -d
```

That pulls `ghcr.io/hackeresq/authelia-admin:latest`, which a GitHub Action publishes, once the tests pass, for `linux/amd64` and
`linux/arm64` on every push to `main` (version tags like `v1.2.3` also publish `1.2.3` and `1.2`). To build your own
checkout instead, add `--build`.

Then open <http://localhost:8000>. The wizard asks for a setup token, which authelia-admin prints in its logs when the
page loads:

```bash
docker logs authelia-admin 2>&1 | grep "setup token"
```

Until the wizard has run, Authelia has no configuration and restarts in a loop. That's expected: the wizard writes the
configuration and restarts Authelia once more.

The wizard configures Authelia for one root domain, with a local SQLite database and the filesystem notifier (Authelia
writes its emails to `notification.txt`). The `configuration.yml` it writes is yours to edit afterwards. You still need
a reverse proxy in front of Authelia, as [Authelia's proxy guides](https://www.authelia.com/integration/proxies/introduction/)
describe.

### Adding it to an existing Authelia

authelia-admin works with an Authelia you already run, as long as Authelia uses the file backend for its users:

1. Mount Authelia's configuration directory into authelia-admin at `/authelia`.
2. Turn on `authentication_backend.file.watch`, so Authelia picks up user changes without a restart.
3. Load `oidc.yml` next to your configuration by setting `X_AUTHELIA_CONFIG=/config/configuration.yml,/config/oidc.yml`
   on Authelia. If your configuration already defines OpenID Connect clients, recreate them in authelia-admin and remove
   `identity_providers.oidc` from `configuration.yml`.

The wizard then only asks for the first administrator. If a user in the `admins` group already exists, there's no
wizard at all: sign in as that user.

## How it works

| What | Where it lives | When changes apply |
| --- | --- | --- |
| Users | `users_database.yml`, edited in place. Comments and fields authelia-admin doesn't manage are kept. | Right away. Authelia watches the file. |
| Clients | authelia-admin's own SQLite database, rendered to `oidc.yml`. Don't edit `oidc.yml` by hand. | When you press **Deploy changes**, which restarts Authelia. |
| OIDC secrets | The HMAC secret and signing key, in `.authelia-admin/` inside Authelia's directory. | Generated when the first client is deployed. |

**Signing in.** Any enabled Authelia user in the `admins` group can sign in with their Authelia password.
authelia-admin checks the password against the users file itself, so it keeps working when Authelia is down. That also
means it has no second factor of its own.

**Deploying.** Authelia only reads its clients when it starts, so a deploy writes `oidc.yml` and restarts Authelia's
container through the Docker API. If Authelia doesn't become healthy again, authelia-admin restores the previous
`oidc.yml` and restarts it once more. The compose file gives authelia-admin a
[socket proxy](https://github.com/Tecnativa/docker-socket-proxy) that only allows restarts, rather than the Docker
socket itself. Without `DOCKER_HOST`, a deploy only writes the file, and you restart Authelia yourself.

**Client secrets.** A confidential client's secret is shown once, when it's created or regenerated. Only its
PBKDF2-SHA512 hash is stored.

## Configuration

| Variable | Default | What it sets |
| --- | --- | --- |
| `APP_URL` | | The URL you reach authelia-admin at. |
| `APP_KEY` | generated into `/data/app.key` | The key that encrypts sessions and cookies. |
| `AUTHELIA_CONFIG_DIR` | `/authelia` | Authelia's configuration directory, as authelia-admin sees it. |
| `AUTHELIA_INTERNAL_CONFIG_DIR` | `/config` | The same directory, as Authelia sees it. |
| `AUTHELIA_URL` | `http://authelia:9091` | Where authelia-admin reaches Authelia for health checks. |
| `ADMIN_GROUP` | `admins` | The group whose members may sign in. |
| `DOCKER_HOST` | | The Docker endpoint used to restart Authelia, such as `tcp://docker-proxy:2375`. |
| `AUTHELIA_CONTAINER` | `authelia` | The name of Authelia's container. |
| `AUTHELIA_RESTART_TIMEOUT` | `60` | How many seconds Authelia may take to become healthy after a restart. |
| `SETUP_TOKEN` | generated, printed in the logs | A setup token of your own. |
| `TRUSTED_PROXIES` | | The reverse proxy in front of authelia-admin, as addresses or networks, or `*`. |

## Not there yet

- Resetting a user's TOTP or WebAuthn devices. Those live in Authelia's own database, so use
  `authelia storage user totp delete` for now.
- LDAP users. Only the file backend is supported.
- Editing access control rules, or anything else in `configuration.yml`, after setup.

## Development

You need Go 1.27 or later and Node.js 22.18 or later.

```bash
cp .env.example .env && npm install && go run . key:generate && go run . migrate
```

```bash
npm run dev
```

`.env.example` points `AUTHELIA_CONFIG_DIR` at `storage/authelia`, so you can try the wizard without Authelia running.
The dashboard reports Authelia as not responding, and a deploy only writes `oidc.yml`.

```bash
go test ./...
```

```bash
npm run check && npm run types:check
```

## License

authelia-admin is licensed under the [Apache License 2.0](LICENSE), the same license as Authelia. It's built on the
Laravel for Go starter, which is MIT licensed; see [NOTICE](NOTICE).
