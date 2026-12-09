<p align="center">
  <img src="public/media/brand/paan-lockup.png" alt="PAAN — Primeasia Alumni Network" width="420">
</p>

<h1 align="center">PAAN Platform</h1>

<p align="center">
  The member platform of the <strong>Primeasia Alumni Network</strong> — directory, chapters, careers,
  mentorship, events and association governance in one place.
</p>

---

## Overview

PAAN is an association-owned, member-governed web application for Primeasia University alumni.
It brings the alumni directory, chapter activity, career opportunities, mentorship, events and
member registration, association governance, and an audited admin workspace together behind a
single verified-member account.

## Tech stack

| Layer | Technology |
| --- | --- |
| Backend | [Laravel for Go](https://laravel.com/go) `v0.2.0` (Go 1.27) |
| Frontend | Inertia v3 · React 19 · TypeScript · Tailwind CSS 4 |
| Database | PostgreSQL |
| Assets | Vite Plus (`vp`) |
| Queue / mail | Database queue · Laravel mail views |

## Requirements

- Go 1.27+
- Node.js `^22.18` or `>=24.11`
- PostgreSQL 15+
- The `laravel` CLI (`go install go.laravel.com/cmd/laravel@latest`) — or use `go run .`

## Getting started

```bash
# 1. Install dependencies
go mod download
npm ci

# 2. Configure the environment
cp .env.example .env
#    set APP_KEY, APP_URL, DATABASE_URL, and mail credentials

# 3. Create the schema and seed reference data
go run . migrate
go run . db:seed

# 4. Run the app (server, queue worker and Vite together)
npm run dev
```

The application is served at `http://localhost:8000` by default.

### Email

Local development uses the `log` mailer, so every message is written to the
application log instead of being delivered. To send verification, password
reset, event confirmation and waitlist promotion mail for real, add a provider
key and switch the mailer:

```ini
MAIL_MAILER=resend
RESEND_API_KEY=re_...
MAIL_FROM_ADDRESS=noreply@your-domain
```

The sender address must belong to a domain verified with the provider. Amazon
SES works the same way through `MAIL_MAILER=ses` and the `AWS_*` variables. Run
the queue worker (`laravel queue:work`, or `npm run dev` which starts it) so
queued mail is actually sent.

## Common commands

| Task | Command |
| --- | --- |
| Run the full test suite | `go test ./...` |
| Run feature tests only | `go test ./tests/feature` |
| Vet / format Go | `go vet ./...` · `gofmt -w .` |
| Typecheck the frontend | `npm run types:check` |
| Lint and format the frontend | `npm run check` · `npm run check:fix` |
| Build production assets | `npm run build` |
| List routes | `laravel route:list` |
| Run migrations / seeders | `laravel migrate` · `laravel db:seed` |

## Project layout

```
bootstrap/    application options: routes, middleware, drivers, migrations, seeders, jobs
routes/       web, API and broadcast channel definitions
handlers/     resource-oriented request handlers (pages, admin, auth, events, …)
models/       database models, including CurrentUser and policies
services/     application services built in services.New
database/     forward-only migrations, seeders and factories
resources/js/ Inertia + React pages and components
resources/views/ HTML views, including transactional mail templates
tests/feature/ HTTP feature and component tests
docs/         product, architecture, security, API and UX specifications
```

## Branding

Brand assets live in `public/media/brand/`:

| File | Use |
| --- | --- |
| `paan-lockup.png` | Full logo lockup (transparent background) |
| `paan-mark.png` | Shield mark for navigation, passes and avatar-sized use |
| `paan-mail-logo.png` | 64px-tall logo referenced by `MAIL_LOGO_URL` for email headers |

The shield mark is also used for the browser favicon and the iOS touch icon.
The original supplied artwork is kept at `public/paan-logo.jpg`.

## Documentation

- `docs/01-product` — vision, PRD, functional requirements
- `docs/02-architecture` — system architecture and domain model
- `docs/05-api` — OpenAPI specification and authentication notes
- `docs/06-ux` — sitemap, screen specifications and design system
- `docs/07-security` — threat model, access control and privacy requirements

## License

Released under the [MIT license](LICENSE.md).
