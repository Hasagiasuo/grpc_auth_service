package main

import (
	"errors"
	"flag"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
)

func main() {
	var storagePath, migraionPath, migrationsTable string

	flag.StringVar(&storagePath, "storage-path", "", "path to storage")
	flag.StringVar(&migraionPath, "migration-path", "", "path to migration")
	flag.StringVar(&migrationsTable, "migratoin-table", "migrations", "name of migrations")
	flag.Parse()

	if storagePath == "" {
		panic("storage-path is required")
	}
	if migraionPath == "" {
		panic("storage-path is required")
	}

	m, err := migrate.New(migraionPath, storagePath)
	if err != nil {
		panic(err)
	}

	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			fmt.Println("no migrations to apply")
			return
		}
		panic(err)
	}

	fmt.Println("migrations success")
}
