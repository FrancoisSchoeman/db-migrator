package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/FrancoisSchoeman/db-migrator/internal/config"
	"github.com/FrancoisSchoeman/db-migrator/internal/databases"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}
	log.Println("loaded config")

	dir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	dumpsDir := filepath.Join(dir, databases.DumpDir)

	err = os.MkdirAll(dumpsDir, 0o755)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("dumps directory exists")

	migrations := cfg.FilterActive()

	for _, val := range migrations {
		log.Printf("migrating %s\n", val.Name)
		err = databases.MigrateDb(dumpsDir, val)
		if err != nil {
			log.Printf("error migrating %s: %s\n", val.Name, err)
		} else {
			log.Printf("done migrating %s\n", val.Name)
		}
	}
}
