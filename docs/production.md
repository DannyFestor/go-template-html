# Production

What to run, configure and put in front of the app. Where you run it is up to you: the template ships an image and no deploy for any host. [toolchain.md](toolchain.md#production-image) describes how the image is built, and [upgrading.md](upgrading.md) how to bump what it is built from.

## Processes

One image holds three binaries, so the three processes can never run different builds. The image runs `/app/web` by default, and the platform overrides the command for the others.

| Process | Command | How many | Stops on |
| --- | --- | --- | --- |
| web | `/app/web` | N, interchangeable | SIGINT or SIGTERM |
| worker | `/app/worker` | N, interchangeable | SIGINT or SIGTERM |
| migrate | `/app/migrate up` | one run per release, to completion | when it is done |

- **web** serves the pages and `/ws`. Sessions live in Valkey, and each instance subscribes to the Valkey channels that the Realtime module publishes on, so any instance can serve any request and any socket ([docs/modules/realtime.md](modules/realtime.md)).
- **worker** performs the [jobs](toolchain.md#job-queue-and-worker): the mails and the periodic clean-up. Workers claim jobs with `FOR UPDATE SKIP LOCKED`, and every worker schedules the periodic jobs without a leader, so you can run as many as you like.
- **migrate** applies the pending migrations and exits. `/app/migrate status` lists them. The image has no `seed`: `make seed` is for development.

The image has no `HEALTHCHECK`, because distroless has no shell or curl. Orchestrators probe the web process over HTTP instead:

| Probe | Path | Answers |
| --- | --- | --- |
| liveness | `/healthz` | 200 `ok` whenever the process serves requests |
| readiness | `/readyz` | 200 `ok` once a ping to Postgres and Valkey succeeds, 503 `unavailable` otherwise. The result is cached for `READINESS_CACHE_TTL`, so probing often costs no extra pings. |

Both paths are logged at `debug`. The worker has no health endpoint: it relies on its exit and the platform's restart policy, and a job held by a hung worker is made available again when its lease runs out.

## Build the image

`make image` builds the image for the host platform, tagged `<IMAGE_NAME>:<VERSION>` and `<IMAGE_NAME>:latest`. `IMAGE_NAME` is the slug that [`make rename`](../README.md#after-cloning) wrote into the Makefile, and `VERSION` defaults to `git describe --always --dirty`. `web` and `worker` log the version at startup. Nothing is pushed, so add your own publish step.

For more than one architecture, call buildx yourself. The Dockerfile does not pin its build stage to the build host, so each architecture's build stage runs on its own platform, which is emulated, and slow, on a host of another architecture. The Dockerfile refuses to build without `VERSION`, because `.git` is not in its build context:

```sh
docker buildx build --platform linux/amd64,linux/arm64 \
  --build-arg VERSION="$(git describe --always --dirty)" --tag <registry>/<image>:<version> .
```

## Configuration

Every process reads the same configuration from the environment, and reads a `.env` file in its working directory as well if there is one. The image has none, and a variable in the environment wins over the file. A process stops at startup and names every value that is missing or malformed. `.env.example` lists each variable with its development value.

### Required

These have no default, so the platform has to set them for every process, `migrate` included.

| Variable | Value in production |
| --- | --- |
| `APP_ENV` | `production`. It switches the logs to JSON and makes `web` serve the frontend build embedded in the binary instead of reading `internal/asset/dist` from disk. The other value, `local`, is for development. |
| `APP_URL` | The public URL, such as `https://app.example.com`. Mailed links, signed URLs and the websocket origin check are built on it, and an `https` scheme switches on the cookie and header hardening [below](#tls-and-proxies). |
| `APP_KEY` | 32 random bytes in standard base64: `openssl rand -base64 32`. See [APP_KEY](#app_key). |
| `DB_HOST`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` | The Postgres connection. `DB_PORT` defaults to `5432`. |
| `VALKEY_HOST` | The Valkey host. `VALKEY_PORT` defaults to `6379`, and `VALKEY_PASSWORD` to none. |

Neither connection has a TLS setting of its own. The Valkey client does not use TLS, so keep it on a private network. The Postgres connection string names no `sslmode`, so pgx's default of `prefer` applies, and its `PGSSLMODE` environment variable (and the other `PG*` ones it reads) changes that.

### Settings you will probably change

| Variable | Default | Meaning |
| --- | --- | --- |
| `APP_NAME` | `Go Template` | The display name: the page title, the mail From name and the two-factor issuer. `make rename` sets it. |
| `MAIL_HOST`, `MAIL_PORT` | `localhost`, `1025` | The SMTP server. The default is the development Mailpit. |
| `MAIL_USERNAME`, `MAIL_PASSWORD` | none | SMTP credentials. Without them the sender skips `AUTH`. |
| `MAIL_ENCRYPTION` | `none` | `starttls`, which fails when the server offers no STARTTLS, or `tls` for implicit TLS. `AUTH PLAIN` needs TLS unless the host is `localhost`. |
| `MAIL_FROM_ADDRESS` | `hello@example.com` | The From address. Set it to an address your domain may send from. |
| `TRUSTED_PROXIES` | none | See [TLS and proxies](#tls-and-proxies). |
| `CSRF_TRUSTED_ORIGINS` | none | See [TLS and proxies](#tls-and-proxies). |
| `SHUTDOWN_TIMEOUT` | `15s` | See [Shutdown](#shutdown). |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error`. Logs go to stdout, as JSON in production. |

### Tuning

| Variable | Default | Meaning |
| --- | --- | --- |
| `HTTP_ADDR` | `:8080` | The address `web` listens on. |
| `HTTP_READ_HEADER_TIMEOUT` | `5s` | How long a client has to send its request headers. |
| `HTTP_READ_TIMEOUT` | `15s` | How long a client has to send the whole request. |
| `HTTP_WRITE_TIMEOUT` | `30s` | How long a response may take to write. |
| `HTTP_IDLE_TIMEOUT` | `120s` | How long an idle keep-alive connection stays open. |
| `HTTP_MAX_BODY_BYTES` | `1048576` | The largest request body accepted, 1 MiB. |
| `READINESS_CACHE_TTL` | `5s` | How long `/readyz` reuses its last result. |
| `DB_SCHEMA` | `public` | The schema every connection works in, and where goose keeps its version table. |
| `DB_CONNECT_TIMEOUT` | `5s` | How long a connection attempt may take. |
| `DB_MAX_CONN_LIFETIME`, `DB_MAX_CONN_LIFETIME_JITTER` | `1h`, `5m` | A pooled connection is closed after its lifetime plus up to the jitter, so the pool does not reconnect all at once. |
| `DB_MAX_CONN_IDLE_TIME` | `30m` | An idle pooled connection is closed after this long. |
| `DB_IDLE_IN_TRANSACTION_TIMEOUT` | `60s` | Postgres ends a session that sits idle inside a transaction. |
| `WEB_DB_MAX_CONNS`, `WEB_DB_MIN_CONNS` | `10`, `0` | The size of the web pool. |
| `WEB_DB_STATEMENT_TIMEOUT` | `10s` | Postgres cancels a web query that runs longer. The worker has none, because the job's lease bounds it. |
| `WORKER_DB_MAX_CONNS` | `12` | The size of the worker pool. Startup fails when it is below `QUEUE_CONCURRENCY` plus 2. |
| `QUEUE_CONCURRENCY`, `QUEUE_POLL_INTERVAL`, `QUEUE_FAILED_RETENTION` | `10`, `1s`, `168h` | How many jobs run at once, how often the worker looks for due ones, and how long failed jobs are kept. |
| `VALKEY_KEY_PREFIX` | `go-template-html:` | In front of every Valkey key, so several apps can share one Valkey. `make rename` sets it to the slug. |

The security settings keep their own sections of [toolchain.md](toolchain.md#valkey-sessions-and-request-security): the session and remember lifetimes (`SESSION_IDLE_LIFETIME`, `SESSION_ABSOLUTE_LIFETIME`, `REMEMBER_LIFETIME`), `PASSWORD_CONFIRMATION_TIMEOUT`, `TWO_FACTOR_CHALLENGE_TIMEOUT`, `SIGNED_URL_TTL`, `EMAIL_VERIFICATION_TTL`, `PASSWORD_RESET_TTL` and the `RATE_LIMIT_*` settings, plus [password hashing](toolchain.md#password-hashing) (`PASSWORD_HASH_MEMORY_KIB`, `PASSWORD_HASH_ITERATIONS`, `PASSWORD_HASH_PARALLELISM`). Their defaults are production values.

Postgres has to allow every connection the pools can open. Add `WEB_DB_MAX_CONNS` for each web process and `WORKER_DB_MAX_CONNS` for each worker, plus the migrate step's, and keep the sum below `max_connections`.

### APP_KEY

The one key that every encryption, signature and digest in the app is derived from ([ADR-0008](adr/0008-stdlib-built-security-primitives-on-hkdf-derived-keys.md)). Generate it once per environment and keep it in your secret store. There is no way to read data sealed under an earlier key: changing it signs every user out, breaks the signed and mailed links already out, and makes the stored two-factor secrets and recovery codes unreadable, which locks those users out.

## Migrations

Run `/app/migrate up` once per release, as a release command or an init container, and let it finish before the new web and worker processes start. goose holds a Postgres session-level advisory lock while it applies migrations, so two runs at once cannot apply one twice. Every process reads the same `DB_` settings, so give `migrate` the ones the others have.

- Migrations only go forward and have no down section ([ADR-0005](adr/0005-forward-only-goose-migrations-with-sum-file.md)). The migrations are embedded in the binary together with `migrations.sum`, which `migrate` checks before it connects.
- The release that is still running keeps serving while the migration runs, and the new one starts after it. Write each migration to stay compatible with both, by expanding and contracting: add a column or table in one release, move the code over in the next, and drop the old one in a third.
- `migrate` sends neither `statement_timeout` nor `idle_in_transaction_session_timeout`, so a long migration is never cut off.
- The session lock lives on one Postgres connection. Behind a pooler in transaction mode, later statements may reach another connection, so point `migrate` at Postgres directly.

## TLS and proxies

`web` speaks plain HTTP. TLS terminates at the proxy or load balancer in front of it, which forwards to `HTTP_ADDR`.

- **`APP_URL`** has to be the public `https` URL. That turns the `session`, `remember` and `theme` cookies into `Secure` `__Host-` cookies and adds `Strict-Transport-Security: max-age=31536000`, without `includeSubDomains` or `preload`. With an `http` `APP_URL` the cookies are plain and no HSTS header is sent, so production belongs on `https`.
- **`TRUSTED_PROXIES`** is a comma-separated list of CIDRs, such as `10.0.0.0/8,172.16.0.0/12`. A request from one of them has its client IP taken from the rightmost `X-Forwarded-For` entry outside the list. Without it the client IP is the peer's address, which behind a proxy is the proxy, so every user shares one rate-limit counter. The list must name every hop between the internet and `web`, and nothing else.
- **`CSRF_TRUSTED_ORIGINS`** is a comma-separated list of origins, such as `https://app.example.com`. Cross-origin protection compares a request's `Origin` with its `Host`, so a proxy that rewrites `Host` makes every form post fail with 403 until the public origin is listed here.
- **Websockets**: the proxy must forward the `Upgrade` and `Connection` headers for `/ws`, or the upgrade fails. The socket pings the browser every 30 seconds, so the proxy's idle timeout for it has to be longer than that. The upgrade accepts an `Origin` equal to the request's host or to `APP_URL`'s scheme and host.

## PgBouncer

The pools send Postgres settings as startup parameters, never in the DSN: `statement_timeout` (web only, from `WEB_DB_STATEMENT_TIMEOUT`) and `idle_in_transaction_session_timeout` (from `DB_IDLE_IN_TRANSACTION_TIMEOUT`). PgBouncer rejects a client that sends a startup parameter it neither tracks nor ignores, so list both in `ignore_startup_parameters`:

```ini
ignore_startup_parameters = statement_timeout,idle_in_transaction_session_timeout
```

Two consequences follow:

- An ignored parameter never reaches Postgres, so the timeouts are no longer applied. If `web` connects as a role of its own, set them on it with `ALTER ROLE <role> SET statement_timeout = '10s'`. The worker and `migrate` run without a `statement_timeout` on purpose, so never set it on a role they share.
- Every connection also sends `search_path` for `DB_SCHEMA`. PgBouncer 1.26 and later track it by default. An older one rejects it, so it needs `search_path` in the list as well, and then `DB_SCHEMA` no longer takes effect: use `public` or set the role's `search_path`.

## Shutdown

On SIGTERM, `web` stops accepting connections and drains requests for up to `SHUTDOWN_TIMEOUT`, and closes every websocket with 1001 so that htmx reconnects to another instance. The worker stops claiming and gives running jobs the same time to finish, then cancels them and puts them back without using up an attempt. Set the orchestrator's termination grace period longer than `SHUTDOWN_TIMEOUT`, or it kills the process mid-drain.
