package scripts

import (
	"embed"
	"io/fs"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

var Migrations fs.FS

func init() {
	var err error
	Migrations, err = fs.Sub(migrationFiles, "migrations")
	if err != nil {
		panic("migrations not found in embedded files: " + err.Error())
	}
}
