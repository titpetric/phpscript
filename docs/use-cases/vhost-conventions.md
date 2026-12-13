# Virtual host conventions

One `phpscript server` answers for a set of virtual hosts. A virtual host is one site. A root `phpscript.yml` describes the set. Each site under `sites/` describes itself.

## What a virtual host is

A virtual host is a domain set, one application root, one document root, one `phpscript.yml`, one runtime and session pool, one router, one telemetry recorder, one upload folder. The `Host` header selects it. The site is the unit of isolation.

A virtual host is not the process, the listener, the set's shared providers, the request-policy engine, the static asset pipeline, or the secret store.

## Responsibilities

The root file lists no sites. It owns what they share. Each site owns its tree and its application settings.

| Responsibility                                         | Owner                                | Where it lives                                  |
|--------------------------------------------------------|--------------------------------------|-------------------------------------------------|
| Process, listener, pid file                            | operator                             | root `phpscript.yml`                            |
| Shared database and mail providers                     | operator or external system          | root `phpscript.yml` or the process environment |
| Credentials and API keys                               | host or external secret store        | outside a site file                             |
| Site identity: domain, application root                | site author                          | `sites/<name>/phpscript.yml` and its folder     |
| Application behaviour                                  | site author                          | `sites/<name>/phpscript.yml`                    |
| Routes, startup and scheduled jobs                     | site author                          | `sites/<name>/` outside the document root       |
| Document root, index and error pages                   | site author                          | `sites/<name>/<document_root>/`                 |
| Uploaded data                                          | site application                     | `sites/<name>/upload/`                          |
| Static assets                                          | site application                     | `sites/<name>/<document_root>/assets/`          |
| Request policy: path match, TTL, limits, client access | site author, evaluated by the server | `<document_root>/.htaccess`                     |
| Telemetry dashboard and traces                         | site author                          | the site's `phpscript.yml` and its router       |

## The tree

```text
phpscript.yml                   # set-level: listener, shared providers, env
sites/
├── shop/
│   ├── phpscript.yml           # site-level: domain, runner, routes, tracing
│   ├── public/
│   │   ├── index.php
│   │   ├── assets/             # static files, content-hashed names
│   │   └── .htaccess           # request policy for this site
│   ├── upload/                 # uploaded data, outside the document root
│   └── routes/
│       └── hello.php
└── blog/
    ├── phpscript.yml
    ├── web/
    │   └── index.php
    └── upload/
```

The root `phpscript.yml` and `sites/` share a directory. One folder under `sites/` holds one site. The folder is the site's application root. Its `phpscript.yml` declares the domain.

Wowza uses the same shape. `conf/VHosts.xml` names a `ConfigDir` per host. Each `ConfigDir` holds that host's `conf`, `applications`, `content`, `keys` and `logs`. In phpscript, the root `phpscript.yml` names the set. Each site's `phpscript.yml` and `upload/` take the place of Wowza's per-host `conf/` and `content/`.

## Rules

1. **The root file owns the set.** The listener, the shared database and mail providers, and the shared environment belong to `phpscript.yml` or to an external system that supplies them. The root file declares no site: no `virtualhost` list and no `domain`.
2. **Each site folder owns one site.** `sites/<name>/phpscript.yml` declares `domain`. The folder is the application root. The file names no root.
3. **A site names a resource. The host holds a shared credential.** The DSN and the password belong to the host block, a `PLATFORM_*` variable the script cannot read, or an external secret store. A site file does not repeat a credential the host already holds. A site that owns a private connection declares it in its own file.
4. **Request policy is separate from both configuration layers.** `<document_root>/.htaccess` is the per-site request layer: it matches paths, sets TTLs, applies limits and configures client access. Neither configuration file holds the policy.
5. **Uploaded data is separate from the document root.** `upload/` has no static URL. The application serves a file through a route that checks the session or a signed token before reading it.
6. **Static assets are separate from uploads.** `<document_root>/assets/` holds files a build emits. A content-hashed name is the cache-busting convention. TTLs for those paths belong to the request-policy layer.
7. **Secrets may live outside phpscript.** An external system may inject `PLATFORM_DB_*` or a provider handle. No phpscript file holds a credential.

## Current behaviour

- `phpscript server` reads `phpscript.yml` in the root directory, or the `-f` file, and loads every `sites/<name>/phpscript.yml`. A site without `domain` fails startup. A root file that sets `virtualhost` or `domain` fails.
- A site that omits `database` and `env` inherits every connection the operator configured. `database: {}` declares none. A subset grant by name without the DSN is not supported today.
- `phpscript server` does not read `.htaccess` today. This page names the layer and leaves that decision to a separate component.
- The static handler does not serve `upload/` because the directory is outside the document root. Serving an upload needs an application route.
- A `secrets:` block and `get_secret()` are not implemented. The external store supplies the same values through the process environment.

## What the web servers do

In phpscript the root `phpscript.yml` is the set-level file. Each `sites/<name>/phpscript.yml` is the per-site block. The other servers split the same two jobs differently.

| Server   | Per-site configuration                                              | Document root              | Fallback                                | Upload or content       |
|----------|---------------------------------------------------------------------|----------------------------|-----------------------------------------|-------------------------|
| Apache   | `/etc/apache2/sites-available/<site>.conf`, enabled with `a2ensite` | `DocumentRoot`             | `000-default`, the first matching block | an application path     |
| nginx    | `sites-available` or `conf.d`                                       | `root`                     | `default_server` or `server_name _`     | an application path     |
| lighttpd | `conf-available/10-*.conf` or upstream `vhosts.d`                   | `server.document-root`     | the base configuration                  | an application path     |
| Wowza    | `conf/VHosts.xml` names a `ConfigDir`                               | `content/` under the vhost | none, binding is by IP and port         | `content/<application>` |

The three web servers map a URL prefix to a filesystem path. None of them decides what a site stores or who may read it. The decision belongs to the application and its request policy.

## Where to go next

- [Configuration](../configuration.md#virtual-hosts) - the keys the root and the site may set
- [Virtual hosting](virtual-hosting.md) - a two-site server worked through
- [Serving static files](static-files.md) - what the document root publishes
- [Security](../security.md) - the credential and filesystem boundaries
