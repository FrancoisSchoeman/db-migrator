package databases

import (
	"fmt"
	"log"
	"path/filepath"

	"github.com/FrancoisSchoeman/db-migrator/internal/config"
)

const DumpDir = "dumps"

// For each migration, import and dump the db,
// drop the db if needed,
// then upload the dump to the destination
func MigrateDb(dumpsDir string, migration config.Migration) error {
	dumpPath := filepath.Join(dumpsDir, migration.Name+".sql")

	switch migration.Type {
	case config.DbTypeMySql:
		err := dumpMySql(dumpPath, migration.Source)
		if err != nil {
			return err
		}

		err = dropDbMySql(migration.DropDatabase, migration.Destination)
		if err != nil {
			return err
		}

		err = importMySql(dumpPath, migration.Destination)
		if err != nil {
			if migration.Type == config.DbTypeMySql && isUnknownCollation(err) {
				log.Printf("%s: unknown collation in dump; rewriting MySQL 8 collations and retrying", migration.Name)
				if err := rewriteMySQL8Collations(dumpPath); err != nil {
					return fmt.Errorf("%s collation rewrite failed: %v", migration.Name, err)
				}
				if err := importMySql(dumpPath, migration.Destination); err != nil {
					return fmt.Errorf("%s import failed after collation rewrite: %v", migration.Name, err)
				}
			} else {
				return err
			}
		}

	case config.DbTypePostgres:
		err := dumpPg(dumpPath, migration.Source)
		if err != nil {
			return err
		}

		err = dropDbPg(migration.DropDatabase, migration.Destination)
		if err != nil {
			return err
		}

		err = importPg(dumpPath, migration.Destination)
		if err != nil {
			return err
		}

	default:
		return fmt.Errorf("unsupported type: %s", migration.Type)
	}

	return nil
}
