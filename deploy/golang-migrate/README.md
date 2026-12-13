# golang-migrate

Migration files managed by [golang-migrate](https://github.com/golang-migrate/migrate).

The schema migrations are kept as a clean-install baseline. The
`20261211000001_reconcile_backoffice_session_schema` migration also repairs the
known partially migrated `backoffice.sessions` schema by adding the columns
expected by the current application. It is not a general upgrade path for other
existing schemas; validate those separately before applying this migration set.
Session expiry columns have defaults for inserts from an older API instance
during a rolling deployment; the current repository always supplies the session
deadlines explicitly.

## Format

`{timestamp}_{description}.up.sql`

## Run

```sh
migrate -path deploy/golang-migrate -database "$POSTGRES_DSN" up
```
