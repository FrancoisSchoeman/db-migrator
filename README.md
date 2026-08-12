# db-migrator

Dump a MySQL or Postgres database and import it into a destination.

## Requirements

**Local run**

- Go 1.26+
- For MySQL migrations: `mysqldump`, `mysql` on `PATH`
- For Postgres migrations: `pg_dump`, `psql` on `PATH`
- `config.json` (copy from `config.example.json`)

## Config

Copy the example and edit:

```bash
cp config.example.json config.json
```

Each migration:

| Field                    | Meaning                                                |
| ------------------------ | ------------------------------------------------------ |
| `name`                   | Dump filename + log label                              |
| `type`                   | `mysql` or `postgres`                                  |
| `active`                 | `false` skips                                          |
| `dropDatabase`           | `true` DROP+CREATE DB; `false` wipe tables/schema only |
| `source` / `destination` | `host`, `port`, `user`, `password`, `database`         |

## Local usage

```bash
go run cmd/db-migrator/main.go
```
