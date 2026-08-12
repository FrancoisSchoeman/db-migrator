package databases

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/FrancoisSchoeman/db-migrator/internal/config"
)

func dumpMySql(dumpPath string, src config.DbCredentials) error {
	dumpFile, err := os.Create(dumpPath)
	if err != nil {
		return err
	}
	defer dumpFile.Close()

	cmd := exec.Command(
		"mysqldump",
		"-h", src.Host,
		"-P", src.Port,
		"-u", src.User,
		"-p"+src.Password,
		"--column-statistics=0",
		src.Database,
	)
	cmd.Stdout = dumpFile
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func importMySql(dumpPath string, dest config.DbCredentials) error {
	sqlFile, err := os.Open(dumpPath)
	if err != nil {
		return err
	}
	defer sqlFile.Close()

	var stderr bytes.Buffer
	var importCmd *exec.Cmd

	importCmd = exec.Command(
		"mysql",
		"-h", dest.Host,
		"-P", dest.Port,
		"-u", dest.User,
		"-p"+dest.Password,
		dest.Database,
	)

	importCmd.Stdin = sqlFile
	importCmd.Stdout = os.Stdout
	importCmd.Stderr = io.MultiWriter(os.Stderr, &stderr)

	err = importCmd.Run()
	if err != nil {
		return &importError{err: err, stderr: stderr.String()}
	}
	return nil
}

func dropDbMySql(dropDatabase bool, dest config.DbCredentials) error {
	var dropArgs []string
	if dropDatabase {
		sql := fmt.Sprintf(
			"DROP DATABASE IF EXISTS `%s`; CREATE DATABASE `%s`;",
			dest.Database, dest.Database,
		)
		dropArgs = []string{
			"-h", dest.Host,
			"-P", dest.Port,
			"-u", dest.User,
			"-p" + dest.Password,
			"-e", sql,
		}
	} else {
		// Drop all base tables; keep database (and grants) intact.
		sql := `
SET FOREIGN_KEY_CHECKS = 0;
SET GROUP_CONCAT_MAX_LEN = 1000000;
SET @tables = NULL;
SELECT GROUP_CONCAT(CONCAT(CHAR(96), table_name, CHAR(96))) INTO @tables
  FROM information_schema.tables
  WHERE table_schema = DATABASE() AND table_type = 'BASE TABLE';
SET @tables = IFNULL(CONCAT('DROP TABLE IF EXISTS ', @tables), 'SELECT 1');
PREPARE stmt FROM @tables;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
SET FOREIGN_KEY_CHECKS = 1;
`
		dropArgs = []string{
			"-h", dest.Host,
			"-P", dest.Port,
			"-u", dest.User,
			"-p" + dest.Password,
			dest.Database,
			"-e", sql,
		}
	}
	dropCmd := exec.Command("mysql", dropArgs...)
	dropCmd.Stdout = os.Stdout
	dropCmd.Stderr = os.Stderr
	return dropCmd.Run()
}

// TODO: Simplify below

type importError struct {
	err    error
	stderr string
}

func (e *importError) Error() string {
	if e.stderr != "" {
		return fmt.Sprintf("%v\n%s", e.err, strings.TrimSpace(e.stderr))
	}
	return e.err.Error()
}

func (e *importError) Unwrap() error { return e.err }

func isUnknownCollation(err error) bool {
	var ie *importError
	if !errors.As(err, &ie) {
		return false
	}
	s := strings.ToLower(ie.stderr)
	return strings.Contains(s, "unknown collation") && strings.Contains(s, "utf8mb4_0900")
}

// rewriteMySQL8Collations swaps MySQL 8 default collations for ones
// MariaDB / MySQL 5.7 understand, writing back in place.
func rewriteMySQL8Collations(dumpPath string) error {
	data, err := os.ReadFile(dumpPath)
	if err != nil {
		return err
	}
	replacer := strings.NewReplacer(
		"utf8mb4_0900_ai_ci", "utf8mb4_unicode_ci",
		"utf8mb4_0900_as_ci", "utf8mb4_unicode_ci",
		"utf8mb4_0900_as_cs", "utf8mb4_bin",
		"utf8mb4_0900_bin", "utf8mb4_bin",
		"utf8mb3_0900_ai_ci", "utf8_unicode_ci",
	)
	out := []byte(replacer.Replace(string(data)))
	return os.WriteFile(dumpPath, out, 0o644)
}
