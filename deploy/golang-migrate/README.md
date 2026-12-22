# PostgreSQL migrations

Apply the baseline to an empty `gas_backoffice` database as `gas_admin`.
Infrastructure must provision the database, the migration role and the
`gas-backoffice-user` application role first. The baseline creates the
application schemas, tables, indexes, triggers, initial counters and seed flag.
Each bounded context has its own migration. The `events` migration owns the
outbox, failed events and subscriber errors. The `public` migration owns the
seed flag and database grants.

```sh
migrate -path deploy/golang-migrate -database "$POSTGRES_DSN" up
```

Add subsequent schema changes as new versioned migrations. Databases created
with the pre-production migration history require a fresh installation.
