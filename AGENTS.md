# AGENTS.md — laravel-go-ddd-boilerplate

Backend-only API boilerplate on Laravel for Go in a modular DDD structure: auth (register, login, Google login, password reset, refresh tokens), roles and permissions, catalog, orders, and DOKU payments (Virtual Account and QRIS). Port of `laravel-ddd-boilerplate` (PHP).

## How to work

1. **Think before coding.** State your assumptions. If there are several interpretations, name them instead of picking one silently. Ask only when the answer cannot be found in the code; if it can be inferred, proceed.
2. **Simplicity first.** Write the minimum code that solves the request. No features, abstractions, or configuration that were not asked for. If 200 lines could be 50, rewrite it.
3. **Surgical changes.** Touch only what the task needs. Don't "improve" adjacent code, comments, or formatting. Match the existing style. If you notice unrelated dead code, mention it; don't delete it. Remove only the imports/variables your own change made unused.
4. **Goal-driven execution.** Define a check for "done": for a bug, write a test that reproduces it, then make it pass. For multi-step work, state a short plan as `step -> verify: check`. If you cannot run the tests, say so; never claim they passed.

## Code structure

- Use the framework's own tools first: typed request bodies with `Rules()` (validation), `auth.Ability`/permissions (authorization), `model.Query` (data access), `services` (dependencies). Don't build replacement layers; there is no repository layer, so don't add one.
- Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks: read the docs of the installed version (`$(go env GOMODCACHE)/go.laravel.com@v0.4.0/docs/*.md`, see the `writing-laravel-go-apps` skill).
- Each business area is a module in `modules/<module>/` (`auth`, `catalog`, `order`, `payment`):
  - the root package (`modules/order/order.go`) is the module's public surface: permissions, messages, and the functions other modules may call, implemented right there (no wrappers around `domain`). It imports only its own `domain`.
  - `domain/` — models, statuses, domain errors and rules. No HTTP and no infrastructure.
  - `application/` — use cases (one function each, e.g. `PlaceOrder`, `ExpireOrders`), settings, listeners, message handlers, mail and queued jobs.
  - `client/`, `backoffice/`, `webhooks/` — handlers, request bodies, resources and routes per channel. Channels don't share code.
  - `console/` — the module's commands (`Commands`) and their schedule (`Schedule`).
  - provider packages for external services behind a domain interface (`auth/google`, `payment/doku`).
- Another module is used only through its root package (`app/modules/<other>`), never its subpackages. Dependencies between modules run one way with no cycle (payment → order → catalog, auth): a module calls the one it depends on directly and hears back only through messages. The one exception is the role table in `auth/domain`, which reads each module's permission names from its root. `shared/` (`api`, `publicid`, `rules`, `activity`, `smtp2go`, `messaging`) is the shared kernel every module may use; it imports no module. `tests/architecture/boundaries_test.go` enforces these rules. Fix the code, not the rule.
- Modules must stay movable to their own service in another language (the PHP and Rust ports): a root package's functions and types carry only plain data (strings, numbers, booleans, `time.Time`, public ids; never `domain` models), and no transaction spans two modules: never call another module inside your `db.Transaction`.
- Messages between modules go through the outbox (`shared/messaging`): a message is a struct in the publishing module's root with JSON tags and a versioned `MessageName()` (`order.paid.v1`); record it with `messaging.Record` inside the transaction that makes the change. Handlers are subscribed in `listeners/` (`listeners.Messages`, `messaging.Handle` with a stable consumer name `<module>.<action>`, e.g. `order.mark-paid`, the same in the PHP and Rust ports), so a message may go against the dependency arrow without a module importing one that depends on it. Handlers run from the queue at least once and are skipped on a repeat (`processed_messages`). A breaking payload change gets a new name (`.v2`), not a new shape.
- Wiring is explicit and lives outside the modules: routes in `routes/api.go` (under `/api`: `/v1`, `/backoffice/v1` with the `backoffice.access` permission, `/webhooks`), the command list and schedule in `commands/` (concatenating each module's), listeners and message handlers in `listeners/`, services and settings in `services/`, mailers and options in `bootstrap/app.go`.
- API versions live only in the URL prefix, not in folders; don't add `v1/` packages. Only a breaking change gets a new version: a `v2` package beside the channel with only the changed handlers, mounted under `/api/v2`; the domain and application layers are not copied.
- Put logic in `application/` only when it is a real use case or is used in 2+ places; a plain read stays in the handler.
- New interfaces only at module boundaries, at external services, or when there really are multiple implementations. Settings are looked up through an interface on the services (`laravel.ServicesOf[interface{ OrderSettings() Settings }](ctx)`), so modules never import `services`.
- Migrations, factories and seeders stay in `database/` (not in modules).
- Follow the patterns already present in the area you are changing. Don't create new base folders or add dependencies without approval.

## API responses

- Every response uses the envelope `{code, success, message, data?, meta?, server_time}` from `shared/api`. Lists use `api.Paginated` (`meta`: `current_page`, `last_page`, `per_page`, `total`; `page`/`per_page` 1–100, default 15). Creates answer 201.
- Errors are rendered once in `shared/api`: validation errors go under `data`; other errors answer the generic text of their status. To show the client a specific message, translate the domain error into a validation error or an `api` error in the handler.
- DOKU webhooks are the exception: they answer in DOKU's own format and skip `api.NormalizeInput`.
- Messages are Indonesian literals; every client-facing text and validation message is Indonesian (`shared/rules` holds the shared rule messages).
- Middleware: global security headers, trusted hosts (`APP_TRUSTED_HOSTS`) and CORS (`CORS_ALLOWED_ORIGINS`); the client's IP comes from `X-Forwarded-For` only through `TRUSTED_PROXIES`; `api.NormalizeInput` lowercases ULID route parameters and `id`/`*_id` fields and turns `is_*`/`has_*` fields into booleans. Client and backoffice channels require the `X-Api-Key` header (`API_KEY`); webhooks don't. `/up` skips global middleware.
- Signed-in routes use the access-token middleware of the auth module (access tokens only; refresh tokens work only on `/auth/refresh`).
- A `POST` that creates money-related records (orders, payments) uses `api.Idempotency{}`: the same `Idempotency-Key` with the same body replays the stored response with `Idempotent-Replayed: true`.
- IDs: a model the API shows has a lowercase ULID `public_id` (`shared/publicid`). Routes, request fields and resources use only `public_id` (output as `id`); the numeric `id` stays internal. A reference to another module's record stores that record's public id next to the foreign key on create (e.g. `order_items.product_public_id`), so no module reads another module's tables to show it.

## This project

- Laravel for Go v0.4.0 (`go.laravel.com`), Go 1.27. SQLite locally (`DATABASE_URL=sqlite:storage/database.sqlite`), MySQL in production; tests use the framework's test database.
- Tests: `go test ./...` (narrow with `go test ./tests/feature -run Orders`) · Vet: `go vet ./...` · Format: `gofmt -w .` · App commands: `go run . <command>` (e.g. `go run . route:list`, `go run . migrate`).
- Roles and permissions live in `modules/auth/domain`; `auth:sync-roles` writes them to the database and runs on every deploy (the Docker `web` entrypoint runs it after `migrate`) and in the seeder. The super admin holds every permission like an admin; only it may grant or remove the super admin role.
- Background work: the queue delivers module messages and sends mail (`order.paid.v1` → payment-success email) and the scheduler runs `messages:relay` (every minute, messages a commit could not hand over), `orders:expire` (every minute; `order.expired.v1` makes Catalog release the stock), `payments:check-pending` (every 5 minutes, asks DOKU) and the daily `auth:prune-tokens`, `activity:prune` and `messages:prune` (outbox and processed messages after 30 days). Both must run in production.
- Catalog changes and role changes are recorded in the activity log (`shared/activity`). Mail can go through SMTP2GO (`MAIL_MAILER=smtp2go`, `SMTP2GO_API_KEY`; HTTP API transport in `shared/smtp2go`); files through S3 (`FILESYSTEM_DISK=s3`).
- `.env.example`: the framework's own keys stay at the top as they ship; every key this project adds goes below them in a `# ===` section per category.
- Docker: one image (`Dockerfile`, `docker/`) runs `web`, `worker` or `scheduler` via `docker/entrypoint.sh`; `docker-compose.yml` starts all three. Only `web` migrates (`RUN_MIGRATIONS`).
- Database (production-safe): store enum values in string columns with a Go type and a `rules.In` rule, never a database enum; index every column a list or job filters or sorts on; add foreign keys for every relation. Money is whole rupiah in unsigned big integers.
- Go: expressive, direct and idiomatic; short cohesive functions; comments only for a non-obvious *why*.
- Tests: HTTP feature tests in `tests/feature` with factories (and their states) and subsystem fakes (`mailtest`, `queuetest`, `httpclienttest`); test jobs, listeners and commands directly. Don't delete tests without approval.

## Skills

Load the relevant skill under `.agents/skills/` before working in that area: `writing-laravel-go-apps`, `database-and-models`, `validation-and-input`, `auth-and-authorization`, `queues-and-workflows`, `testing-laravel-go-apps`, `upgrading-laravel-go`.

## Commits

- Conventional Commits; the summary and body are in Indonesian, the type and scope stay as below: `type(scope): ringkasan`. Types: `feat`, `fix`, `refactor`, `perf`, `test`, `docs`, `chore`, `build`, `ci`. The scope names the feature or area: a module (`auth`, `catalog`, `order`, `payment`) or a shared area (`shared`, `mail`, `docker`, `env`, `deps`).
- Summary as a short imperative phrase (`tambah`, `perbaiki`, `ubah`), lower case, no trailing period, at most ~72 characters, e.g. `feat(payment): tambah cek status pembayaran ke DOKU`.
- A body after a blank line explains why and what changes in behaviour (not a file list); wrap at ~100 characters. Only a trivial change (typo, formatting) may skip it. A breaking API change adds `BREAKING CHANGE: ...` in the footer.
- One commit per logical change; tests, migrations and docs for that change go in the same commit.
- Commit only when asked; never commit `.env`, keys or other secrets.
- No `Co-Authored-By` or other AI attribution trailers; the owner is the only author.

## Presentation PDFs

- Put presentation PDFs in `docs/presentations/`, never in `prd/`, `assets/`, or the repo root.
- File name: `<topic>-<YYYY-MM-DD>.pdf`, topic in lowercase kebab-case in the document's language (e.g. `alur-bisnis-progres-fitur-2026-12-07.pdf`). The date is when the content was current, not the export date.
- A new edition of the same topic replaces the old file (git history keeps old editions). Update its link in `docs/README.md` (or in `docs/presentations/README.md` when the repo keeps that index, linked from `docs/README.md`) in the same commit.
