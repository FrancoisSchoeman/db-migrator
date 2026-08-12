package databases

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/FrancoisSchoeman/db-migrator/internal/config"
)

func dumpPg(dumpPath string, src config.DbCredentials) error {
	dumpFile, err := os.Create(dumpPath)
	if err != nil {
		return err
	}
	defer dumpFile.Close()

	cmd := exec.Command(
		"pg_dump",
		"-h", src.Host,
		"-p", src.Port,
		"-U", src.User,
		"-d", src.Database,
		"--no-owner",
		"--no-acl",
	)
	cmd.Env = append(os.Environ(), "PGPASSWORD="+src.Password)
	cmd.Stdout = dumpFile
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func importPg(dumpPath string, dest config.DbCredentials) error {
	sqlFile, err := os.Open(dumpPath)
	if err != nil {
		return err
	}
	defer sqlFile.Close()

	var stderr bytes.Buffer
	var importCmd *exec.Cmd

	importCmd = exec.Command(
		"psql",
		"-h", dest.Host,
		"-p", dest.Port,
		"-U", dest.User,
		"-d", dest.Database,
		"-v", "ON_ERROR_STOP=1",
	)
	importCmd.Env = append(os.Environ(), "PGPASSWORD="+dest.Password)

	importCmd.Stdin = sqlFile
	importCmd.Stdout = os.Stdout
	importCmd.Stderr = io.MultiWriter(os.Stderr, &stderr)

	err = importCmd.Run()
	if err != nil {
		return &importError{err: err, stderr: stderr.String()}
	}
	return nil
}

func dropDbPg(dropDatabase bool, dest config.DbCredentials) error {
	if dropDatabase {
		quotedDB := `"` + strings.ReplaceAll(dest.Database, `"`, `""`) + `"`

		if err := runPSQL(dest, "postgres", fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE);", quotedDB)); err != nil {
			return err
		}
		return runPSQL(dest, "postgres", fmt.Sprintf("CREATE DATABASE %s;", quotedDB))
	}

	return runPSQL(dest, dest.Database, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`)
}

func runPSQL(dest config.DbCredentials, dbName, sql string) error {
	cmd := exec.Command(
		"psql",
		"-h", dest.Host,
		"-p", dest.Port,
		"-U", dest.User,
		"-d", dbName,
		"-v", "ON_ERROR_STOP=1",
		"-c", sql,
	)
	cmd.Env = append(os.Environ(), "PGPASSWORD="+dest.Password)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
