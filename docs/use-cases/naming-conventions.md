# Naming conventions

Two naming systems meet in a phpscript tree. The runtime reads a small set of names at fixed positions: the document root, the site configuration, the password file. A site may put anything else wherever it likes. The Go and PHP names the runtime registers are a separate contract, recorded in [Naming conventions](../naming-conventions.md).

## The three names a site relies on

These are the names an operator or a site author meets first. Each is a default in the implementation. No template invented it.

| Name        | Position                        | What reads it                                                                          |
|-------------|---------------------------------|----------------------------------------------------------------------------------------|
| `public/`   | below the application root      | `document_root: public` in `config/config.yml`, and the fallback in `VirtualHost.load` |
| `.htpasswd` | in the application root         | `Auth\Storage\PasswordFile`, whose `DefaultPasswordFile` is `.htpasswd`                |
| `sites/`    | beside the root `phpscript.yml` | the server loads every `sites/<name>/phpscript.yml` and reads its `domain`             |

`public/` and `.htpasswd` are defaults in code. `sites/` is a convention this repository uses in its examples. The server loads every folder under `sites/` when a root `phpscript.yml` runs it. The directory above `sites/` takes any name.

## The document root: `public/`

`document_root` is the directory below the application root that the server publishes. The embedded default is `public`:

```yaml
# config/config.yml
document_root: public
```

The server answers a request that names a directory with that directory's `index.php`, then its `index.html` when no `index.php` is present. `/` is `public/index.php` or `public/index.html`. A site without either is a 404, unless `autoindex: true` turns the listing on.

A site that already calls its web root `web` sets the key and leaves the tree alone:

```yaml
# blog/phpscript.yml
document_root: web
```

Nothing above `public/` has a URL. `phpscript.yml`, `routes/`, `templates/`, `vendor/` and `tests/` are outside the document root. The server keeps all five unpublished. A site that stores uploads below `public/upload` names it in `runner.writable_paths`. The server then serves a `.php` file in that directory as bytes and never executes it.

## The password file: `.htpasswd`

`Auth\Storage\PasswordFile` is the user database a login reads. It holds apache's format: one `username:hash` line per account. The constructor resolves a relative path inside the application root. With no argument it reads `.htpasswd` there:

```php
$users = new Auth\Storage\PasswordFile();
$manager = new Session\Manager();          // the same store, by default
```

`Session\Manager` defaults to `Auth\Storage\PasswordFile` and `Session\Storage\Disk`. The file belongs to the application. Each site with its own root reads its own accounts. Write it with `htpasswd -B`:

```sh
htpasswd -B -C 10 .htpasswd admin
```

Bcrypt and argon2 lines verify. The reader accepts `$apr1$` and `{SHA}` for compatibility with files that already exist. It refuses plain text and crypt DES lines. The refusal is a decision: a line no format claims also resembles a truncated hash, and accepting it would make a damaged file authenticate.

## A tree of sites: `sites/`

One `phpscript server` answers for more than one site when a root `phpscript.yml` names the process and a folder under `sites/` holds each site:

```text
phpscript.yml
sites/
├── shop/
│   ├── phpscript.yml
│   ├── public/
│   └── .htpasswd
└── blog/
    ├── phpscript.yml
    └── web/
```

```yaml
# phpscript.yml
server:
  addr: "127.0.0.1:8080"
```

Each site's `phpscript.yml` declares its `domain`:

```yaml
# sites/shop/phpscript.yml
domain: shop.example.com
```

```sh
phpscript -f phpscript.yml server
```

The root file and the folders share a directory. It names the listener plus the providers the sites share. It holds no site entry. Each folder under `sites/` is one application root. Its `phpscript.yml` is inside the folder, next to its document root and its `upload/` folder.

Each site root holds its own `phpscript.yml`. The file declares the `domain`. It may set the document root, the runner, the routes, the telemetry, the environment and the mail servers. It may not set `server` or `virtualhost`: the listen address and the site list belong to the operator. The server refuses a file that tries.

The runtime lowercases a domain name, drops the port and a trailing dot, then matches exactly. One entry may list more than one name, `example.com www.example.com`, and every one reaches the same site. The first name is the one errors and module names report.

## What a site may contain

The names below are conventions, not requirements. A site needs only a document root. The rest are the names the examples use.

| Name               | What it holds                                                                      |
|--------------------|------------------------------------------------------------------------------------|
| `phpscript.yml`    | the site's configuration, read over the operator's defaults                        |
| `public/`          | the document root, `document_root` when the site changes the default               |
| `.htpasswd`        | the accounts `Auth\Storage\PasswordFile` reads by default                          |
| `routes/`          | PHP files with `@route` annotations, scanned outside the document root             |
| `templates/`       | templates the application includes                                                 |
| `vendor/`          | composer packages, loaded with `--include vendor/autoload.php` or `runner.include` |
| `tests/`           | `.phpt` fixtures and the scripts `phpscript test ./...` runs                       |
| `migrations/`      | SQL or PHP a `@startup` job applies                                                |
| `upload/`          | uploaded data, outside the document root; the application serves it                |
| `public/assets/`   | static files a build emits, with content-hashed names                              |
| `public/.htaccess` | request policy for the site: path match, TTL, limits, client access                |

[Virtual host conventions](vhost-conventions.md) places each of these in the layer that owns it.

`@route`, `@startup` and `@schedule` are comments, not files. The scanner reads them in PHP files outside `public/`. A route file may be anywhere the scan reaches. The scanner skips a directory named in `runner.writable_paths`, because a visitor can write there.

## Names the runtime registers

The names a script calls are a compatibility surface, and the rules that settle them are in the [naming conventions](../naming-conventions.md) for the Go and PHP surface. A name PHP already defines keeps PHP's spelling and behaviour. Everything else is a class named for the subject a script works with, such as `Database`, `Session\Manager` or `SharedMemory`. A single call registers a function, not a class, and takes PHP's lowercase spelling whether PHP defines it or not.
