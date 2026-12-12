# ODS Quiz Auth API

Authentication API for ODS Quiz. It uses Go, Fiber, GORM, and PostgreSQL.

## Run locally

Prerequisites:

- Go version declared in `go.mod`.
- PostgreSQL listening on `127.0.0.1:5432`.
- A local database and role that match your `.env.local` credentials.

Check that PostgreSQL is available:

```bash
pg_isready -h 127.0.0.1 -p 5432
```

Create the local configuration once:

```bash
cp .env.example .env.local
```

Set the values in `.env.local` without committing it:

```dotenv
PORT=8080
JWTSecret=local-development-secret
DB_HOST=127.0.0.1
DB_PORT=5432
DB_USER=your_local_user
DB_PASSWORD=your_local_password
DB_NAME=odsquiz
DB_SSLMODE=disable
```

Run the API:

```bash
go run ./cmd/api
```

At startup, the API checks the database connection, retries transient failures
with exponential backoff, and runs its GORM migration. Verify it in another
terminal:

```bash
curl --fail-with-body http://127.0.0.1:8080/health
```

Expected response:

```text
ok
```

## Validation

```bash
go test ./...
go vet ./...
docker build -t odsquiz-auth .
```

## API paths

- `POST /api/auth/signup` (legacy alias `POST /signup`)
- `POST /api/auth/login` (legacy alias `POST /login`)
- `GET /api/auth/me`
- `PATCH /api/auth/me`
- `GET /health`

The public load balancer exposes this service through `/api/auth/*`.

Signup accepts only `name`, `email`, `password`, `cep`, `city`, `state`, and
`terms_version`; every new account gets the `user` role. `terms_version` is the
version of the terms of use and privacy policy the user accepted; without it,
signup answers `400 {"code":"terms_not_accepted"}`. The service stores it with
the acceptance time.

Signup and profile updates validate each field and answer `400` with a field
code: `invalid_name` (letters joined by spaces, hyphens, apostrophes or periods;
2 to 100 characters), `invalid_email`, `invalid_password` (8 to 72 bytes; login
does not check it), `invalid_state`, `invalid_city` (a municipality of the state
in the IBGE list, stored with its official name), `invalid_cep` (8 digits, not
all equal) and `cep_state_mismatch` (the CEP's first digit, its postal zone,
does not cover the state). Emails are stored and looked up in lowercase. The
municipality list lives in `internal/places/municipalities.json`, taken from the
IBGE localities API. User responses include `role` (`user` or `admin`). A suspended account receives
`403 {"code":"account_suspended"}` from login and from both `/api/auth/me`
routes. Roles and suspensions are read from the database on each request; the
JWT does not carry them.

Passwords are stored as bcrypt hashes of cost 12 (`utils.PasswordCost`), about
0.35 s per hash on the service's single vCPU. Login replaces a hash made with
another cost, so a cost change reaches existing accounts as they sign in.

## Configuration convention

Use `DB_SSLMODE` in all new configuration. The application temporarily accepts
the older `DBSSLMode` spelling to avoid breaking existing developer machines.
