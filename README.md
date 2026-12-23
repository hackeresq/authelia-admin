# authelia-admin

A web admin for [Authelia](https://www.authelia.com) that runs as a sidecar container. Authelia has no admin API, so
authelia-admin manages it through the files Authelia loads, on a volume both containers share.

- **Getting started**: a setup wizard that writes Authelia's first `configuration.yml` and creates the first
  administrator.
- **Users**: create, edit, disable, and delete the users in Authelia's users file, and set their passwords and groups.
- **Clients**: manage OpenID Connect clients, then deploy them to Authelia with one click.
- **Second factors**: see a user's one-time password and passkeys, and remove them after a lost device.
- **Activity**: recent sign-ins, and banning or unbanning users and IP addresses.
- **Notifications**: read the emails Authelia writes to a file while it has no mail server.
- **Settings**: point Authelia at a mail server, with a test email first, and sign in here through Authelia itself.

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

authelia-admin works with an Authelia you already run, as long as Authelia keeps its users in a file (not LDAP).

1. Mount Authelia's configuration directory into authelia-admin at `/authelia`, and start authelia-admin. Mount the
   directory, not single files: authelia-admin replaces files atomically, which a single-file mount doesn't allow. If
   Authelia sees that directory somewhere other than `/config`, set `AUTHELIA_INTERNAL_CONFIG_DIR`.
2. authelia-admin writes an empty `oidc.yml` when it starts. Once it exists, tell Authelia to load it after your own
   configuration, and recreate Authelia's container:
   `X_AUTHELIA_CONFIG=/config/configuration.yml,/config/oidc.yml`
3. Sign in. If a user in the `admins` group exists, there's no wizard: sign in as that user. Otherwise the wizard only
   asks for the first administrator, and leaves your `configuration.yml` alone.

The dashboard then lists anything in your setup that needs attention:

- **Clients in `configuration.yml`.** Authelia takes its clients from the last file that lists any, so the first client
  you deploy from authelia-admin would replace all of yours. Press **Import clients** first: they keep their IDs and
  secrets, and the notice names any settings authelia-admin can't manage (such as `consent_mode`), which an import
  drops. After the next deploy you may delete the `clients` list from `configuration.yml`.
- **Your OpenID Connect secrets stay yours.** When `configuration.yml` has an `identity_providers.oidc` section,
  `oidc.yml` only holds clients, and your HMAC secret and signing keys keep coming from your own configuration. If your
  configuration is templated or sets everything through environment variables, set `OIDC_EXTERNAL_PROVIDER=true` to
  get the same behavior.
- **`authentication_backend.file.watch` is off.** User changes then only apply when Authelia restarts.
- **Authelia doesn't load `oidc.yml`**, or loads it before `configuration.yml`. This check needs `DOCKER_HOST`.

authelia-admin finds the users file where `authentication_backend.file.path` puts it, as long as that's inside the
shared directory. Existing password hashes in any format Authelia accepts keep working, and comments and extra fields
in the users file are kept, though the file's indentation is normalized on the first change.

## How it works

| What | Where it lives | When changes apply |
| --- | --- | --- |
| Users | `users_database.yml`, edited in place. Comments and fields authelia-admin doesn't manage are kept. | Right away. Authelia watches the file. |
| Clients | authelia-admin's own SQLite database, rendered to `oidc.yml`. Don't edit `oidc.yml` by hand. | When you press **Deploy changes**, which restarts Authelia. |
| OIDC secrets | The HMAC secret and signing key, in `.authelia-admin/` inside Authelia's directory. | Generated when the first client is deployed. |
| Email settings | The `notifier` section of `configuration.yml`, edited in place. | On save, which restarts Authelia. |
| Second factors and bans | Authelia's own database. authelia-admin reads it, and changes it through Authelia's command line. | Right away. |

**Deploying.** Authelia only reads its clients when it starts, so a deploy writes `oidc.yml` and restarts Authelia's
container through the Docker API. If Authelia doesn't become healthy again, authelia-admin restores the previous file
and restarts it once more. Saving the email settings works the same way. Without `DOCKER_HOST`, authelia-admin only
writes the files, and you restart Authelia yourself.

**Client secrets.** A confidential client's secret is shown once, when it's created or regenerated. Only its
PBKDF2-SHA512 hash is stored.

**Limiting a client to groups.** A client's allowed groups become an authorization policy in `oidc.yml` that denies
everyone else. Token lifespans you set on a client become a custom lifespan there. Policies and lifespans your own
`configuration.yml` defines can be chosen by name.

### Signing in

Any enabled Authelia user in the `admins` group can sign in with their Authelia password. authelia-admin checks the
password against the users file itself, so it keeps working when Authelia is down. That also means it has no second
factor of its own.

For a second factor, turn on **Settings, Sign-in, Sign in through Authelia**. authelia-admin then registers itself as
an OpenID Connect client at Authelia, limited to the admin group and to two factors, and the login page offers "Sign in
through Authelia". This needs `APP_URL` to be the HTTPS address you use for authelia-admin.

Once you've signed in that way, you can turn the password form off. Passwords then only work while Authelia is down,
so you can still repair a broken Authelia. If you ever lock yourself out, delete
`.authelia-admin/sign_in.json` from Authelia's directory, which turns signing in through Authelia off.

### What needs access to Authelia's container

Restarting Authelia, removing second factors, and bans go through the Docker API. The compose file doesn't hand
authelia-admin the Docker socket. It uses a [socket proxy](https://github.com/wollomatic/socket-proxy) that only lets
through four calls, all for the `authelia` container: inspect it, restart it, and create and start a command in it. The
commands are Authelia's own, such as `authelia storage user totp delete`, so they always match the Authelia version you
run. If you rename the container, change the name in the proxy's two `-allow` lines too.

Second factors, sign-ins, and bans are read from Authelia's SQLite database, read-only. An Authelia that stores its
data in PostgreSQL or MySQL shows none of them, but removing second factors and banning still work.

## Configuration

| Variable | Default | What it sets |
| --- | --- | --- |
| `APP_URL` | | The URL you reach authelia-admin at. Requests for any other host get a `400 Bad Request`. |
| `APP_KEY` | generated into `/data/app.key` | The key that encrypts sessions and cookies. |
| `AUTHELIA_CONFIG_DIR` | `/authelia` | Authelia's configuration directory, as authelia-admin sees it. |
| `AUTHELIA_INTERNAL_CONFIG_DIR` | `/config` | The same directory, as Authelia sees it. |
| `AUTHELIA_URL` | `http://authelia:9091` | Where authelia-admin reaches Authelia itself, for health checks and sign-ins. |
| `AUTHELIA_PORTAL_URL` | from `configuration.yml` | Where browsers reach Authelia, when it can't be read from the configuration. |
| `ADMIN_GROUP` | `admins` | The group whose members may sign in. |
| `DOCKER_HOST` | | The Docker endpoint used to restart Authelia, such as `tcp://docker-proxy:2375`. |
| `AUTHELIA_CONTAINER` | `authelia` | The name of Authelia's container. |
| `AUTHELIA_RESTART_TIMEOUT` | `60` | How many seconds Authelia may take to become healthy after a restart. |
| `AUTHELIA_USERS_FILE` | from `configuration.yml` | The users file as authelia-admin sees it, when it can't be read from the configuration. |
| `OIDC_EXTERNAL_PROVIDER` | `false` | Keep the OpenID Connect secrets and keys out of `oidc.yml`, for an Authelia that configures them itself. |
| `SETUP_TOKEN` | generated, printed in the logs | A setup token of your own. |
| `TRUSTED_PROXIES` | | The reverse proxy in front of authelia-admin, as addresses or networks, or `*`. |

## Not there yet

- LDAP users. Only the file backend is supported.
- Editing access control rules, or the other sections of `configuration.yml`, after setup.
- Sign-ins, bans, and registered second factors for an Authelia that uses PostgreSQL or MySQL.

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
