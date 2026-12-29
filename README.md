# Go Template

A starting point for server-rendered Go web apps, with the parts every one of them needs already built: registration, login with remember me, email verification, password reset, two-factor authentication, a job queue with a worker, mail, websockets that push page fragments, and a production image. The pages are [templ](https://templ.guide) views, enhanced with htmx and Alpine, on Postgres and Valkey.

## Prerequisites

- Go, Docker and git, on macOS or Linux. Windows works through WSL2 only.
- GNU Make 3.81 or newer. macOS ships 3.81.
- `curl`, which downloads the pinned binaries, and `openssl`, which generates the app key. Both are on macOS and most Linux distributions.
- Nothing else. Any Go from 1.21 on reads the `toolchain` line of `go.mod` and downloads the exact version, and `make setup` fetches the pinned frontend toolchain, Node included, into the checkout.
- `jq` for `make test`, whose tooling tests fake the `gh` CLI with it, and `gh` for `make github-setup`.

## Quickstart

```sh
cp .env.example .env
```

Put the output of `openssl rand -base64 32` after `APP_KEY=` in `.env`, then:

```sh
make setup   # downloads the Go and JS dependencies and installs the git hooks
make dev     # starts the services, migrates, then rebuilds and reloads on every change
```

`make dev` runs until you press Ctrl-C, which leaves the containers running. Open the app through the templ proxy at <http://127.0.0.1:7331>, and read the mail it sends in Mailpit at <http://localhost:8025>. `make seed` adds the verified user `test@example.com` with the password `password`.

`make help` lists every target. The commands you will use most:

| Command | Does |
| --- | --- |
| `make check` | Formats, lints, checks the architecture and runs the tests that need no Docker |
| `make services vite-build test-all` | Runs every test kind. Run `make e2e-install` once first for the browser. |
| `make migrate-create NAME=<name>` | Creates the next migration |
| `make down`, `make reset` | Stops the services, or also deletes their data |

## Documentation

- [docs/toolchain.md](docs/toolchain.md): every tool and every feature's pitfalls, per section, including the hooks and CI.
- [docs/production.md](docs/production.md): processes, configuration, migrations and what to put in front of the app.
- [docs/upgrading.md](docs/upgrading.md): how to bump each pinned tool and dependency, and `make upgrade`.
- [docs/modules/realtime.md](docs/modules/realtime.md): the optional Realtime module and how to remove it.
- [docs/adr/](docs/adr/): why the architecture and the tools are the way they are.
- [GLOSSARY.md](GLOSSARY.md): the domain terms.
- [AGENTS.md](AGENTS.md): how coding agents work in the repo.

## After cloning

This is a GitHub template repository. Create your repository from it, clone it, then:

1. **Rename it.** `make rename MODULE=github.com/acme/shop NAME="Shop"` replaces the template's module path, its slug, the slug's database form and its display name in every tracked file. `NAME` defaults to the slug's words capitalised, and the slug is the last segment of `MODULE`. It edits the working tree only, and refuses to run a second time.
2. **Set up.** `make setup` downloads the dependencies and installs the git hooks.
3. **Protect `main`.** `make github-setup` applies the ruleset and the merge settings with `gh`, which needs admin rights on the repository. What it sets is described in [docs/toolchain.md](docs/toolchain.md#github-settings).
4. **Commit the result.**

What is left to do by hand:

- **`LICENSE`**: the template ships none. Add one with your own holder.
- **`MAIL_FROM_ADDRESS`**: the default is `hello@example.com`. Set one your domain may send from, in `.env.example` and in your environments.
- **`APP_URL`**: `.env.example` has the development URL. Production needs the public `https` URL.
- **Secrets**: `APP_KEY` and the passwords of Postgres, Valkey and the mail server are set per environment and never committed. [docs/production.md](docs/production.md) lists them.
- **This README**: it describes the template, so replace it with your own.
