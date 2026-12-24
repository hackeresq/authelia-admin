# authelia-admin

A web admin for [Authelia](https://www.authelia.com) that runs as a sidecar container. Authelia has no admin API, so
authelia-admin manages it through the files Authelia loads, on a volume both containers share, and through Authelia's
own command line.

- **Getting started**: a setup wizard that writes Authelia's first `configuration.yml` and creates the first
  administrator.
- **Users**: create, edit, disable, and delete the users in Authelia's users file, and set their passwords and groups.
- **Second factors**: see a user's one-time password and passkeys, and remove them after a lost device.
- **Clients**: manage OpenID Connect clients, as cards with their logos or as a table, then deploy them to Authelia
  with one click.
- **Access control**: edit the rules that decide what Authelia asks of a visitor to each site, checked by Authelia
  before they're saved, and try a request against them.
- **Activity**: recent sign-ins, and banning or unbanning users and IP addresses.
- **Notifications**: read the emails Authelia writes to a file while it has no mail server.
- **Settings**: point Authelia at a mail server, with a test email first, and sign in here through Authelia itself.

It's built with [Laravel for Go](https://laravel.com/go), Inertia, React, and Tailwind.

![The dashboard, with Authelia's health, user and client counts, and recent changes](docs/screenshots/dashboard.png)

> [!CAUTION]
> **Don't expose authelia-admin to the internet.** Whoever can sign in to it controls every account Authelia protects:
> they can create users, reset passwords and second factors, and change who may reach what. Keep it on your LAN or
> behind a VPN. See [Keeping it off the internet](#keeping-it-off-the-internet).

> [!WARNING]
> This is a hobby project built to tinker with Laravel for Go, which is itself in beta.

## Contents

- [Quick start](#quick-start)
- [Adding it to an existing Authelia](#adding-it-to-an-existing-authelia)
- [Updating](#updating)
- [Keeping it off the internet](#keeping-it-off-the-internet)
- [What each page does](#what-each-page-does)
- [How it works](#how-it-works)
- [Configuration](#configuration)
- [Files and backups](#files-and-backups)
- [Troubleshooting](#troubleshooting)
- [Not there yet](#not-there-yet)
- [Development](#development)

## Quick start

This sets up a **new** Authelia with authelia-admin beside it. If you already run Authelia, follow
[Adding it to an existing Authelia](#adding-it-to-an-existing-authelia) instead.

You need Docker with Compose, and a domain whose subdomains you'll protect with Authelia. You don't need to clone this
repository.

**1. Download the compose file into a new directory and start it.**

```bash
mkdir authelia && cd authelia
```

```bash
curl -fsSLO https://raw.githubusercontent.com/hackeresq/authelia-admin/main/compose.yaml
```

```bash
docker compose up -d
```

That starts three containers:

| Container | What it is |
| --- | --- |
| `authelia` | Authelia itself, with its configuration in `./authelia`. |
| `authelia-admin` | This application, published on `127.0.0.1:8000` only. |
| `docker-proxy` | A [socket proxy](#what-needs-access-to-authelias-container) that lets authelia-admin restart Authelia and run its command line, and nothing else. |

Authelia has no configuration yet, so it restarts in a loop. That's expected, and stops once you finish the wizard.

**2. Open <http://localhost:8000>** on the machine that runs Docker. From another machine, open an SSH tunnel first:

```bash
ssh -L 8000:127.0.0.1:8000 your-server
```

**3. Get the setup token.** The wizard asks for a token, to prove you control the server. authelia-admin prints it in
its logs when the page loads:

```bash
docker logs authelia-admin 2>&1 | grep "setup token"
```

**4. Fill in the wizard.**

![The setup wizard, asking for the setup token, domain, and first administrator](docs/screenshots/setup.png)

- **Root domain**, such as `example.com`. Authelia's session cookie covers it and every subdomain.
- **Authelia URL**, such as `https://auth.example.com`. It must use HTTPS and be on that domain.
- **Default policy**: one factor or two, for every subdomain. You can refine this later under **Access**.
- **First administrator**: a regular Authelia user in the `admins` group. You'll sign in to authelia-admin as this
  user.

The wizard writes Authelia's `configuration.yml`, restarts Authelia, and signs you in.

**5. Put a reverse proxy in front of Authelia**, at the Authelia URL you entered, as
[Authelia's proxy guides](https://www.authelia.com/integration/proxies/introduction/) describe. Don't put one in front
of authelia-admin unless it only listens on your LAN or VPN. See
[Keeping it off the internet](#keeping-it-off-the-internet).

The configuration the wizard writes uses a local SQLite database, in-memory sessions, and a file for outgoing email,
which you can read under **Notifications** until you set up a mail server under **Settings**. The file is yours to
edit afterwards.

## Adding it to an existing Authelia

These steps add authelia-admin to an Authelia you already run with Docker Compose. Nothing changes for your users
until step 6, and you can [back out](#backing-out) at any point.

### Before you start

- **Authelia must keep its users in a file**, not LDAP (`authentication_backend.file` in `configuration.yml`).
- **Back up Authelia's configuration directory.** authelia-admin edits files in it.

  ```bash
  cp -a /path/to/authelia/config /path/to/authelia/config.bak
  ```

- **Know which group your administrators are in.** authelia-admin lets members of the `admins` group sign in. If yours
  has another name, set `ADMIN_GROUP` in step 1. If no enabled user is in that group, authelia-admin shows a setup
  wizard that creates one. It leaves your `configuration.yml` alone.

### 1. Add two services to your compose file

Add these beside your `authelia` service, and change the three things marked `CHANGE`:

```yaml
services:
    authelia-admin:
        image: ghcr.io/hackeresq/authelia-admin:latest
        container_name: authelia-admin
        restart: unless-stopped
        environment:
            APP_URL: http://localhost:8000
            DOCKER_HOST: tcp://docker-proxy:2375
            # CHANGE if your Authelia container or service isn't named "authelia".
            AUTHELIA_CONTAINER: authelia
            AUTHELIA_URL: http://authelia:9091
            # CHANGE if your administrators aren't in a group named "admins".
            # ADMIN_GROUP: admins
        volumes:
            # CHANGE the left side to the directory you mount into Authelia at /config.
            - /path/to/authelia/config:/authelia
            - admin-data:/data
        ports:
            - '127.0.0.1:8000:8000'
        depends_on:
            - docker-proxy

    docker-proxy:
        image: wollomatic/socket-proxy:1
        restart: unless-stopped
        user: '0:0'
        read_only: true
        cap_drop:
            - ALL
        security_opt:
            - no-new-privileges
        command:
            - '-loglevel=info'
            - '-listenip=0.0.0.0'
            - '-allowfrom=authelia-admin'
            # If your Authelia container isn't named "authelia", change the name in both lines.
            - '-allowGET=/(v1\.[0-9]{1,2}/)?(containers/authelia/json|exec/[a-f0-9]+/json)'
            - '-allowPOST=/(v1\.[0-9]{1,2}/)?(containers/authelia/(restart|exec)|exec/[a-f0-9]+/start)'
        volumes:
            - /var/run/docker.sock:/var/run/docker.sock:ro

volumes:
    admin-data:
```

Three things to get right:

- **Mount the directory, not single files.** authelia-admin replaces files atomically, which a single-file mount
  doesn't allow.
- **Both containers must be on the same Docker network as Authelia**, which they are when they're in the same compose
  file.
- **If Authelia mounts that directory somewhere other than `/config`**, also set `AUTHELIA_INTERNAL_CONFIG_DIR` to
  that path.

### 2. Start the two new services

```bash
docker compose up -d authelia-admin docker-proxy
```

Authelia keeps running, untouched. authelia-admin writes one file into Authelia's directory: an empty `oidc.yml`,
which Authelia ignores for now.

### 3. Sign in

Open <http://localhost:8000> on the machine that runs Docker (or through an SSH tunnel, as in the
[quick start](#quick-start)). Sign in with the Authelia username and password of one of your administrators.

The dashboard lists what needs attention in your setup. Expect up to three notices, which the next steps clear:

| Notice | What it means |
| --- | --- |
| Authelia doesn't load `oidc.yml` | Clients you deploy wouldn't reach Authelia yet. Step 4 fixes it. |
| `configuration.yml` defines clients that aren't managed here | You have OpenID Connect clients of your own. Step 5 imports them. |
| User changes need a restart of Authelia | `authentication_backend.file.watch` is off. Set it to `true` in `configuration.yml`, or restart Authelia after each user change. |

You can already look around, and manage users. Don't create clients yet.

### 4. Tell Authelia to load `oidc.yml`

Add this to your `authelia` service. List your own configuration first and `oidc.yml` last:

```yaml
        environment:
            X_AUTHELIA_CONFIG: /config/configuration.yml,/config/oidc.yml
```

Then recreate Authelia, which restarts it:

```bash
docker compose up -d authelia
```

`oidc.yml` is still empty, so Authelia behaves exactly as before. Reload the dashboard: the first notice is gone.

### 5. Import your existing clients

**Skip this step only if `configuration.yml` defines no OpenID Connect clients.**

Authelia takes its clients from the last file that lists any. So once `oidc.yml` holds a single client, every client in
`configuration.yml` stops working. To prevent that, open **Clients** and press **Import clients**.

- Imported clients keep their IDs and secrets, so the applications that use them need no change.
- The notice names any settings authelia-admin can't manage, such as `audience`. An import drops those. If a client
  depends on one, leave your clients in `configuration.yml` for now and don't use the Clients page.
- authelia-admin refuses to deploy while unimported clients remain, so you can't drop them by accident.

Because your `configuration.yml` already sets up OpenID Connect, your secret and signing keys keep coming from it:
`oidc.yml` only holds clients.

### 6. Deploy

Press **Deploy changes** in the banner. This is the first step that changes what Authelia serves:

- It writes the clients to `oidc.yml` and restarts Authelia. Logins are interrupted for a few seconds, and Authelia's
  users are signed out if you use in-memory sessions.
- If Authelia doesn't come back healthy, authelia-admin restores the previous `oidc.yml` and restarts it again.

Then check that one of your applications still signs in through Authelia.

### 7. Tidy up (optional)

- Delete the `clients` list from `configuration.yml`. Authelia no longer reads it. Keep the rest of
  `identity_providers.oidc`.
- Read [Keeping it off the internet](#keeping-it-off-the-internet) before you make authelia-admin reachable from other
  machines.

### What authelia-admin changes, and what it leaves alone

| File | What happens to it |
| --- | --- |
| `oidc.yml` | Written by authelia-admin on every deploy. Don't edit it by hand. |
| Your users file | Edited when you change a user. Comments, extra fields, and existing password hashes are kept. The file's indentation is normalized on the first change. |
| `configuration.yml` | Left alone, unless you save the **Access** or **Email** pages. Those rewrite their own section, keep your comments, and normalize indentation. |
| `.authelia-admin/` | Created only if you turn on signing in through Authelia, or have no OpenID Connect configuration of your own. |

authelia-admin finds your users file where `authentication_backend.file.path` puts it, as long as that's inside the
shared directory.

### Backing out

1. Remove `X_AUTHELIA_CONFIG` from your `authelia` service, then recreate Authelia:

   ```bash
   docker compose up -d authelia
   ```

2. Remove the `authelia-admin` and `docker-proxy` services, and the `admin-data` volume, from your compose file. Then
   remove their containers:

   ```bash
   docker compose up -d --remove-orphans
   ```

3. Delete authelia-admin's own data. Compose prefixes the volume's name with your project's name, which
   `docker volume ls` shows:

   ```bash
   docker volume rm <project>_admin-data
   ```

   If you skip this and add authelia-admin again later, it still has the clients from this attempt.

4. Delete `oidc.yml` and `.authelia-admin/` from Authelia's directory.

Authelia then reads only your own configuration again. If you deleted the `clients` list in step 7, or saved the Access
or Email pages, restore `configuration.yml` from your backup. Users you changed stay changed unless you restore the
users file too.

### Configurations authelia-admin can't read

A `configuration.yml` that uses Authelia's template filter isn't plain YAML, and settings that only come from
environment variables aren't in the file at all. Users and clients still work, with these differences:

- The dashboard says that `configuration.yml` couldn't be read, and can't check it for clients or for `watch`.
- The **Access** and **Email** pages are read-only, because they edit `configuration.yml`.
- If your configuration sets up OpenID Connect itself, set `OIDC_EXTERNAL_PROVIDER=true`, so `oidc.yml` only holds
  clients.
- If the users file isn't `users_database.yml` in the shared directory, set `AUTHELIA_USERS_FILE`.
- To use [signing in through Authelia](#signing-in), set `AUTHELIA_PORTAL_URL`.

### Setups that aren't supported

In these cases authelia-admin says so on every page, instead of failing:

- Authelia keeps its users in LDAP.
- The users file is outside the directory shared with authelia-admin.

## Updating

Compose pulls the pre-built image for `linux/amd64` and `linux/arm64`. Nothing is built on your machine. To update to
the newest release:

```bash
docker compose pull && docker compose up -d
```

The `image:` line in your compose file chooses which version you run:

| Image tag | What it is |
| --- | --- |
| `latest` | The latest release. |
| `1.2.3`, `1.2` | A specific release, or the newest patch of a minor version. Pin one of these to update on your own schedule. |
| `edge` | The newest commit on `main`, once its tests pass. May break. |

The footer of every page shows which version is running. The dashboard also says when a newer **Authelia** is
available. authelia-admin never updates Authelia for you.

## Keeping it off the internet

authelia-admin is an admin tool for the thing that guards everything else, so treat its login page like a root shell.

- **The compose file only publishes it on `127.0.0.1`.** Reach it from another machine through a VPN or an SSH tunnel
  (`ssh -L 8000:127.0.0.1:8000 your-server`), or publish it on a LAN address such as `192.168.1.10:8000:8000`. Don't
  change the mapping to `8000:8000`: Docker publishes on every interface and bypasses most host firewalls.
- **Don't add it to an internet-facing reverse proxy**, and don't port-forward to it. If you want it on a hostname,
  use a proxy entry point that only listens on your LAN or VPN.
- **It refuses requests from public addresses.** As a safety net for mistakes, authelia-admin answers `403` unless
  a request comes from a private network: loopback, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, the
  `100.64.0.0/10` range VPNs such as Tailscale use, and their IPv6 counterparts. It checks the connecting address and
  every address a reverse proxy says it forwarded for.

That last check can't see everything, so don't rely on it alone:

- A reverse proxy that doesn't pass the visitor's address on (`X-Forwarded-For`) makes every visitor look local.
- So does rootless Docker, and Docker's userland proxy, which replace the visitor's address with a local one.
- A tunnel such as Cloudflare Tunnel is covered only as far as it sends the visitor's address in a header.

To let a public network in, such as an office, list it in `ALLOWED_NETWORKS`. To expose authelia-admin on purpose,
behind protection of your own, set `ALLOW_PUBLIC_ACCESS=true`. If you do, at least turn on
[signing in through Authelia](#signing-in) and turn the password form off.

### Serving it on a hostname inside your network

To reach authelia-admin as, say, `https://authelia-admin.example.com` on your LAN or VPN:

1. Point a reverse proxy at `authelia-admin:8000`. Use a proxy, or a proxy entry point, that only listens on your LAN
   or VPN.
2. Set `APP_URL` on the `authelia-admin` service to that address, and run `docker compose up -d authelia-admin`.
   authelia-admin answers `400 Bad Request` for any other hostname.
3. If your proxy runs on the same Docker network or machine, you can now remove the `ports:` mapping.

Reverse proxies on private networks are trusted by default, so authelia-admin detects HTTPS without more
configuration. Set `TRUSTED_PROXIES` only if your proxy has a public address.

## What each page does

### Dashboard

Shows whether Authelia answers its health check and which version it runs, how many users and clients there are, anything in your setup that
[needs attention](#adding-it-to-an-existing-authelia), and the last 15 changes made through authelia-admin with who
made them.

**Update check.** When a newer Authelia has been released, the Authelia card says so and links to its release notes.
authelia-admin never updates Authelia itself: change the image tag in your compose file when you're ready. The running
version comes from Authelia's own command line, so it needs
[access to Authelia's container](#what-needs-access-to-authelias-container). The latest version comes from GitHub's
public API, asked at most twice a day, and it sends nothing about your installation. Set `UPDATE_CHECK=false` to turn
it off. Besides the [icon search](#clients), it's the only request authelia-admin makes to the internet.

### Users

Lists everyone in Authelia's users file. For each user you can set the display name, email, groups, and a new
password, or disable them. Changes apply right away, without a restart.

![The users list, with each user's email and groups](docs/screenshots/users.png)

- Usernames are lowercase and can't be changed afterwards.
- Members of the `admins` group may sign in to authelia-admin. Change the group's name with `ADMIN_GROUP`.
- You can't disable or delete yourself, or remove yourself from the `admins` group, so there's always an administrator
  left.
- An administrator who is disabled or leaves the `admins` group is signed out of authelia-admin on their next request.

A user's page also shows their **second factors**: whether they've registered a one-time password, and each passkey or
security key with when it was registered and last used. **Remove** deletes them, so the user can register again after
losing a device. Removing needs [access to Authelia's container](#what-needs-access-to-authelias-container). Without
it, the page shows the command to run instead.

![A user's page, with their profile, groups, password, and registered second factors](docs/screenshots/user.png)

### Clients

OpenID Connect clients: the applications that offer "sign in with Authelia". The list shows them as cards, or as a
table if you switch with the **Cards** and **Table** buttons. Your browser remembers the choice.

Each client has:

![The clients list as cards, each with its logo, policy, scopes, and redirect URIs](docs/screenshots/clients.png)


| Setting | What it's for |
| --- | --- |
| Client ID and name | The ID the application sends, and the name users see. The ID can't be changed afterwards. |
| Redirect URIs | Where Authelia may send users back to. Copy these from the application's documentation. |
| Authorization policy | One factor, two factors, or a custom policy your `configuration.yml` defines. |
| Allowed groups | Only members of these groups may use the application. Leave empty for every user. |
| Scopes | What the application may read: `openid`, `profile`, `email`, `groups`, `offline_access`, `address`, `phone`. |
| Public client | For single-page and native apps that can't keep a secret. No secret, and always PKCE. |
| Require PKCE | For applications that support PKCE (S256). |
| Token endpoint authentication | HTTP Basic, a form field, or any method Authelia accepts. |
| Consent | Ask every time, ask once and remember (for a duration you choose), or never ask. |
| Token lifespans | How long access, ID, and refresh tokens last, or a named lifespan from `configuration.yml`. |

A confidential client's **secret is shown once**, when the client is created or its secret is regenerated. Only its
PBKDF2-SHA512 hash is stored, so copy it then.

![A new client's page, showing its secret once above its settings](docs/screenshots/client.png)

**Logos.** A client's page lets you give it a logo: upload a PNG, JPEG, GIF, or WebP image of at most 512 KB, or search
the [selfh.st icon collection](https://selfh.st/icons) by the application's name and pick one. A picked icon is
downloaded once and stored with the client, so nothing is loaded from elsewhere afterwards. Logos only make clients
easier to tell apart here: Authelia doesn't use them, so changing one needs no deploy. Searching downloads the
collection's index from GitHub, at most once a day. Set `ICON_LOOKUP=false` to turn the search off and keep uploads.

![The logo card on a client's page, with a search of the selfh.st icons](docs/screenshots/client-logo.png)

Changes to clients aren't live until you press **Deploy changes** in the banner that appears. See
[Deploying](#deploying).

### Access

The rules that decide what Authelia asks of a visitor to each site it protects. Authelia uses the first rule that
matches a request, from top to bottom, and the default policy when none does.

![The access control editor, with three rules and the result of trying a request](docs/screenshots/access-control.png)

- Each rule has domains (`*.example.com` covers every subdomain), a policy (two factors, one factor, bypass, or deny),
  and optionally the users or groups it applies to. Networks, paths, and methods are under "Narrow by network, path, or
  method".
- **Move up** and **Move down** change the order, which matters.
- Rules that use settings the form can't show, such as `domain_regex` or subjects that must all match, are marked
  "Written by hand". They stay exactly as you wrote them, and can still be moved or deleted.
- **Save and restart Authelia** applies everything at once. Where authelia-admin can reach Authelia's container,
  Authelia checks the rules first, and a mistake is reported in Authelia's own words without a restart.
- **Try a request** asks Authelia which saved rule a URL would match, optionally as a given user, method, and IP
  address. It needs access to Authelia's container.

### Activity

The last 100 sign-in attempts at Authelia, with the user, result, step (password or second factor), and address, and
the bans in effect. You can ban a user or an IP address for an hour, a day, a week, or until lifted, and lift any ban,
including the ones Authelia sets after too many failed sign-ins.

![The activity page, with a banned address and recent sign-ins](docs/screenshots/activity.png)

Reading needs Authelia's database to be [SQLite in the shared directory](#what-needs-access-to-authelias-container).
Banning and lifting bans needs access to Authelia's container.

### Notifications

Authelia emails users a code or link when they register a second factor or reset their password. Without a mail
server, it writes the latest email to a file instead. This page shows that file, so you can pass the code on. Each new
email replaces the last one.

![The notifications page, showing a password reset email Authelia wrote to its file](docs/screenshots/notifications.png)

### Settings

**Email** switches Authelia between writing emails to a file and sending them through a mail server. Enter the server,
port, encryption (STARTTLS, TLS, or none), optional username and password, and the sender. **Send a test email to
yourself** tries the settings from authelia-admin before anything is saved. Saving restarts Authelia, which checks the
mail server as it starts. If it can't connect, the previous settings come back.

![The email settings, set to send through a mail server](docs/screenshots/settings-email.png)

**Sign-in** chooses how administrators sign in to authelia-admin. See [Signing in](#signing-in).

## How it works

| What | Where it lives | When changes apply |
| --- | --- | --- |
| Users | The users file, edited in place. | Right away. Authelia watches the file. |
| Clients | authelia-admin's own SQLite database, rendered to `oidc.yml`. Don't edit `oidc.yml` by hand. | When you press **Deploy changes**, which restarts Authelia. |
| OIDC secrets | The HMAC secret and signing key, in `.authelia-admin/` inside Authelia's directory. | Generated when the first client is deployed. |
| Email settings | The `notifier` section of `configuration.yml`, edited in place. | On save, which restarts Authelia. |
| Access control | The `access_control` section of `configuration.yml`, edited in place. | On save, which restarts Authelia. |
| Second factors and bans | Authelia's own database. authelia-admin reads it, and changes it through Authelia's command line. | Right away. |

### Deploying

Authelia only reads its configuration when it starts. So deploying clients, saving access control rules, and saving
email settings all work the same way:

1. authelia-admin writes the file.
2. It restarts Authelia's container through the Docker API, and waits for Authelia's health check.
3. If Authelia doesn't become healthy within `AUTHELIA_RESTART_TIMEOUT`, it restores the previous file and restarts
   Authelia once more.

A restart interrupts logins for a few seconds. With Authelia's default in-memory sessions, which the wizard's
configuration uses, it also signs Authelia's users out.

Without `DOCKER_HOST`, authelia-admin only writes the files and tells you to restart Authelia yourself.

**Allowed groups and lifespans.** A client's allowed groups become an authorization policy in `oidc.yml` that denies
everyone else. Token lifespans you set on a client become a custom lifespan there.

### Signing in

**With a password (the default).** Any enabled Authelia user in the `admins` group can sign in with their Authelia
password. authelia-admin checks the password against the users file itself, so it keeps working when Authelia is down.
That also means it has no second factor of its own. Sign-in attempts are limited to five a minute per address.

**Through Authelia, for a second factor.** authelia-admin can send you to Authelia to sign in, which asks for your
second factor. To set it up:

1. Serve authelia-admin over HTTPS and set `APP_URL` to that address, as in
   [Serving it on a hostname inside your network](#serving-it-on-a-hostname-inside-your-network). Authelia sends you
   back to this address after you sign in.
2. Open **Settings**, then **Sign-in**, tick **Sign in through Authelia**, and save. authelia-admin registers itself
   at Authelia as an OpenID Connect client named `authelia-admin`, limited to the admin group and to two factors, and
   restarts Authelia.
3. Sign out. The login page now offers **Sign in through Authelia**. Use it once to confirm it works.
4. Optionally, go back to **Settings**, **Sign-in** and tick **Turn the password form off**. You can only tick it
   after step 3. Passwords then only work while Authelia is down, so you can still repair a broken Authelia.

**If you lock yourself out,** delete `.authelia-admin/sign_in.json` from Authelia's directory. That turns signing in
through Authelia off, and the password form comes back.

![The sign-in settings](docs/screenshots/settings-sign-in.png)

![The login page, offering to sign in through Authelia or with a password](docs/screenshots/login.png)

### What needs access to Authelia's container

Some features go through the Docker API:

| Feature | Without `DOCKER_HOST` |
| --- | --- |
| Restarting Authelia after a deploy or a save | You restart Authelia yourself. Nothing is rolled back if it fails. |
| Removing second factors | The user's page shows the command to run. |
| Banning and lifting bans | Use `authelia storage bans` yourself. |
| Checking access control rules before saving | Rules are saved unchecked. |
| Try a request | Not shown. |
| Warning that Authelia doesn't load `oidc.yml` | Not checked. |
| Showing Authelia's version and whether an update is available | Not shown. |

The compose file doesn't hand authelia-admin the Docker socket. It uses a
[socket proxy](https://github.com/wollomatic/socket-proxy) that only lets through four calls, all for the `authelia`
container: inspect it, restart it, and create and start a command in it. The commands are Authelia's own, such as
`authelia storage user totp delete`, so they always match the Authelia version you run. If you rename the container,
change the name in the proxy's two `-allow` lines too.

Registered second factors, sign-ins, and bans are read from Authelia's SQLite database, read-only. An Authelia that
stores its data in PostgreSQL or MySQL shows none of them, but removing second factors and banning still work.

## Configuration

Set these as environment variables on the `authelia-admin` container.

| Variable | Default | What it sets |
| --- | --- | --- |
| `APP_URL` | | The URL you reach authelia-admin at. Requests for any other host get a `400 Bad Request`. |
| `APP_KEY` | generated into `/data/app.key` | The key that encrypts sessions and cookies. |
| `AUTHELIA_CONFIG_DIR` | `/authelia` | Authelia's configuration directory, as authelia-admin sees it. |
| `AUTHELIA_INTERNAL_CONFIG_DIR` | `/config` | The same directory, as Authelia sees it. |
| `AUTHELIA_URL` | `http://authelia:9091` | Where authelia-admin reaches Authelia itself, for health checks and sign-ins. |
| `AUTHELIA_PORTAL_URL` | from `configuration.yml` | Where browsers reach Authelia, when it can't be read from the configuration. |
| `AUTHELIA_USERS_FILE` | from `configuration.yml` | The users file as authelia-admin sees it, when it can't be read from the configuration. |
| `ADMIN_GROUP` | `admins` | The group whose members may sign in. |
| `SETUP_TOKEN` | generated, printed in the logs | A setup token of your own. |
| `UPDATE_CHECK` | `true` | Ask GitHub for Authelia's latest release, to say when an update is available. |
| `ICON_LOOKUP` | `true` | Let clients take their logo from the selfh.st icon collection, downloaded from GitHub. |
| `DOCKER_HOST` | | The Docker endpoint used to reach Authelia's container, such as `tcp://docker-proxy:2375`. |
| `AUTHELIA_CONTAINER` | `authelia` | The name of Authelia's container. |
| `AUTHELIA_RESTART_TIMEOUT` | `60` | How many seconds Authelia may take to become healthy after a restart. |
| `OIDC_EXTERNAL_PROVIDER` | `false` | Keep the OpenID Connect secrets and keys out of `oidc.yml`, for an Authelia that configures them itself. |
| `TRUSTED_PROXIES` | private networks | The reverse proxies whose forwarded headers to believe, as addresses or networks. |
| `ALLOWED_NETWORKS` | | Public networks or addresses that may reach authelia-admin, besides private ones. |
| `ALLOW_PUBLIC_ACCESS` | `false` | Answer requests from any address. Only for an installation you expose on purpose. |

## Files and backups

Everything authelia-admin writes is in two places.

**Authelia's configuration directory** (`./authelia` in the compose file):

| File | What it holds |
| --- | --- |
| `configuration.yml` | Authelia's configuration. Written by the wizard on a fresh install, then yours. |
| `users_database.yml` | Authelia's users, with their password hashes. |
| `oidc.yml` | The deployed clients. Rewritten on every deploy. |
| `.authelia-admin/oidc_hmac_secret`, `oidc_signing_key.pem` | The OpenID Connect secrets, unless your own configuration provides them. |
| `.authelia-admin/sign_in.json` | The sign-in settings, with authelia-admin's own client secret. |
| `db.sqlite3`, `notification.txt` | Authelia's own database and notification file. |

**The `admin-data` volume** (`/data` in the container):

| File | What it holds |
| --- | --- |
| `database.sqlite` | The clients as you edit them and their logos, the audit log, and sessions. |
| `app.key` | The key that encrypts sessions, generated on first start unless you set `APP_KEY`. |

Back up both. If you lose the `admin-data` volume, Authelia keeps serving the clients in `oidc.yml`, but
authelia-admin no longer knows them, and its next deploy would remove them.

Several of these files hold secrets in plain text: the session, storage, and reset secrets in `configuration.yml`, a
mail server's password if you set one, and the files in `.authelia-admin/`. authelia-admin writes them readable by
their owner only. It runs as root so the files it writes can keep the owner Authelia reads them as.

## Troubleshooting

**Authelia keeps restarting on a fresh install.** That's expected until the setup wizard has run.

**The setup token doesn't work.** The token changes each time the authelia-admin container starts. Read the newest one
from `docker logs authelia-admin`, or set `SETUP_TOKEN` yourself.

**`400 Bad Request` on every page.** The address in your browser isn't the host in `APP_URL`. Set `APP_URL` to the
address you use.

**`403`, "isn't available from the internet".** Your request came from, or was forwarded for, a public address. See
[Keeping it off the internet](#keeping-it-off-the-internet).

**A deploy or save fails with "did not become healthy".** Authelia didn't accept the new configuration, or took longer
than `AUTHELIA_RESTART_TIMEOUT` to start. The previous configuration is back. `docker logs authelia` says what Authelia
objected to.

**A deploy fails with "Docker answered 403" or "404".** The socket proxy refused the call, usually because Authelia's
container isn't named `authelia`. Set `AUTHELIA_CONTAINER`, and change the name in the proxy's `-allow` lines.

**A deploy says "Nothing was deployed".** Your `configuration.yml` still defines clients that authelia-admin doesn't
manage, and deploying would stop them working. Press **Import clients** on the Clients page, or delete them from
`configuration.yml` if you no longer want them.

**Deployed clients don't work.** Authelia may not load `oidc.yml`. The dashboard says so when it can check. Set
`X_AUTHELIA_CONFIG=/config/configuration.yml,/config/oidc.yml` on Authelia's container.

**New users can't sign in to Authelia until it restarts.** Turn on `authentication_backend.file.watch` in
`configuration.yml`.

**"Sign in through Authelia" fails.** `APP_URL` must be the HTTPS address in your browser, and Authelia must have been
restarted since you turned it on. To get back in, stop Authelia, sign in with your password, or delete
`.authelia-admin/sign_in.json`.

**The Access or Email page says the configuration can't be edited.** See
[Configurations authelia-admin can't read](#configurations-authelia-admin-cant-read).

## Not there yet

- LDAP users. Only the file backend is supported.
- Editing the other sections of `configuration.yml` after setup, such as session and regulation settings.
- Sign-ins, bans, and registered second factors for an Authelia that uses PostgreSQL or MySQL.
- A second factor on authelia-admin's own password form. Use [signing in through Authelia](#signing-in) for that.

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

To run your checkout as the container image instead, with Authelia and the socket proxy beside it:

```bash
docker compose -f compose.yaml -f compose.build.yaml up -d --build
```

```bash
go test ./...
```

```bash
npm run check && npm run types:check
```

The same checks run in GitHub Actions on every push and pull request, and every push to `main` publishes the `edge`
image. [AGENTS.md](AGENTS.md) describes the project's layout and conventions.

### Releasing

A release is made by the **Release** workflow, from `main`:

1. On GitHub, open **Actions**, choose **Release**, and press **Run workflow**.
2. Enter the version, such as `1.2.3`, and run it on the `main` branch.

The workflow runs the tests, publishes the image as `1.2.3`, `1.2`, and `latest`, then creates the `v1.2.3` tag and a
GitHub release whose notes list the changes since the last one. If the tests or the image build fail, no tag or
release is made.

- Pushing a tag such as `v1.2.3` yourself starts the same workflow.
- A version with a suffix, such as `1.3.0-rc.1`, is a pre-release. It's published under that exact tag only and
  doesn't move `latest`.

## License

authelia-admin is licensed under the [Apache License 2.0](LICENSE), the same license as Authelia. It's built on the
Laravel for Go starter, which is MIT licensed; see [NOTICE](NOTICE).
