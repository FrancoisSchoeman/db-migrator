# DB Migrator

Go CLI program to dump a MySQL or Postgres database and import it into a destination.

This project was 100% hand-written.

## Motivation

- I wanted a CLI tool to migrate databases between environments, that also has an easy to configure config file with many options.
- It uses the native `mysqldump` and `pg_dump` tools, so it should work with any MySQL or Postgres version.

## Requirements

- Go 1.26+
- For MySQL migrations: `mysqldump`, `mysql` on `PATH`
- For Postgres migrations: `pg_dump`, `psql` on `PATH`
- `config.json` (copy from `config.example.json`)

### Install client tools (Debian / Ubuntu / WSL)

```bash
sudo apt update
sudo apt install -y mysql-client postgresql-client
```

Verify:

```bash
go version
mysql --version
mysqldump --version
psql --version
pg_dump --version
```

## Quick Start

Copy the example config file and edit it to your needs:

```bash
cp config.example.json config.json
```

### Field reference table for config.json:

| Field                    | Meaning                                                |
| ------------------------ | ------------------------------------------------------ |
| `name`                   | Dump filename + log label                              |
| `type`                   | `mysql` or `postgres`                                  |
| `active`                 | `false` skips                                          |
| `dropDatabase`           | `true` DROP+CREATE DB; `false` wipe tables/schema only |
| `source` / `destination` | `host`, `port`, `user`, `password`, `database`         |

## Usage

Run the command from the project root, where `config.json` is located:

```bash
go run cmd/db-migrator/main.go
```

Each active migration dumps the source database into a `dumps` directory, clears or recreates the destination database, and imports the dump. Failed migrations are logged while subsequent migrations continue.

The configured destination user must have permission to drop/create databases or schemas, depending on `dropDatabase`.

## Contributing

Contributions, bug reports, and suggestions are welcome. Please open an issue or submit a pull request with a clear description of the change.
