# Install and run phpscript

phpscript is one binary: a PHP interpreter, a web server, a formatter, a linter and a test runner. The same binary runs a script, serves a site and lists the names it registers. The steps below take an empty directory to a site on port 8080.

## Install

With Go 1.27 or newer:

```sh
go install github.com/titpetric/phpscript@latest
phpscript version
```

The module is `github.com/titpetric/phpscript`. The binary is `phpscript`.

With Docker:

```sh
docker run --rm -p 8080:8080 -v "$PWD:/app" titpetric/phpscript:latest server
```

The image is `titpetric/phpscript:latest`. It holds the binary. The volume is the site.

## Run a script

```sh
printf '<?php echo "hello\n";' > hello.php
phpscript run hello.php
phpscript hello.php
```

`run` is the default command. The two lines are the same. `phpscript --help` prints every command. `phpscript list --bindings` prints the functions, classes, methods and constants this build registers.

## Put a site

A site is a directory with a `public/` document root. That is the default and the server does not look for a second name.

```text
my-site/
├── phpscript.yml      # optional: overrides the embedded defaults
├── public/
│   ├── index.php      # the page / answers
│   ├── assets/
│   │   └── app.css
│   └── 404.php        # optional
└── .htpasswd          # optional: read by Auth\Storage\PasswordFile
```

The server runs `public/index.php` for `/`. It serves `public/index.html` as bytes when no `index.php` is present. A directory holding neither file answers 404, and `autoindex: true` lists it instead. The server publishes everything below `public/` and nothing above it.

```sh
phpscript server ./my-site
curl http://127.0.0.1:8080/
phpscript -t ./my-site
```

`phpscript -t` runs the checks that would stop the server starting. It binds no socket, opens no connection and leaves nothing behind.

## More than one site

The convention is a root `phpscript.yml` beside `sites/`, one directory per site, each with its own `phpscript.yml` and document root:

```text
phpscript.yml
sites/
├── shop/
│   ├── phpscript.yml
│   └── public/
└── blog/
    ├── phpscript.yml
    └── web/
```

The root file names the operator's listen address and the providers the sites share. It holds no site:

```yaml
# phpscript.yml
server:
  addr: "127.0.0.1:8080"
```

Each site file declares its own domain:

```yaml
# sites/shop/phpscript.yml
domain: shop.example.com
```

```sh
phpscript -f phpscript.yml server
```

`document_root` is `public` by default. `blog` sets `document_root: web`. A site's `phpscript.yml` may not set `server` or `virtualhost`. Those belong to the operator. [Naming conventions](naming-conventions.md) names the rest of the tree and [Virtual hosting](virtual-hosting.md) walks through the isolation between the sites.

## Accounts

`Auth\Storage\PasswordFile` reads an apache-format `username:hash` file from the application root. With no path it reads `.htpasswd`. Write it with `htpasswd -B`:

```sh
htpasswd -B -C 10 .htpasswd admin
```

Bcrypt and argon2 lines verify. The reader refuses plain text and crypt DES lines. `new Session\Manager` takes the same store and is a working login.

## Verify

```sh
phpscript version
phpscript list --areas
phpscript list --bindings
phpscript -t ./my-site
curl -sS http://127.0.0.1:8080/
```

The last two answer `ok` and the page the site returned. The same `list` output generates the reference at https://phpscript.eu/reference/.
