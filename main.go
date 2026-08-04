package main

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/glebarez/go-sqlite"
	"github.com/shaunakpandit/gofantasystats/queries"
	"github.com/shaunakpandit/gofantasystats/tables"
	"github.com/shaunakpandit/gofantasystats/utils"
)

func main() {
	dbmap := make(map[string]*sql.DB)
	years := []string{"2020", "2021", "2022", "2023", "2024", "2025"}

	for _, year := range years {
		dbPath := filepath.Join("data", year, year+".db")

		if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
			fmt.Printf("create database directory: %v\n", err)
			return
		}

		_, err := os.Stat(dbPath)
		seed := false

		switch {
		case err == nil:
			// Database file already exists.
		case errors.Is(err, os.ErrNotExist):
			fmt.Printf("%s does not exist; SQLite will create it\n", dbPath)
			seed = true
		default:
			fmt.Printf("stat %s: %v\n", dbPath, err)
			return
		}

		db, err := sql.Open("sqlite", dbPath)
		if err != nil {
			fmt.Printf("open %s: %v\n", dbPath, err)
			return
		}

		// Register the defer before later operations that might return.
		defer db.Close()

		// Forces SQLite to actually open/create the database.
		if err := db.Ping(); err != nil {
			fmt.Printf("connect to %s: %v\n", dbPath, err)
			return
		}

		if seed {
			if err := tables.CreateTables(db, year); err != nil {
				fmt.Printf("create tables in %s: %v\n", dbPath, err)
				return
			}
		}

		dbmap[year] = db
	}

	getTopPlayerByPosition(dbmap["2022"])
}

func getTopPlayerByPosition(db *sql.DB) {
	tables := []string{"WR", "TE", "QB", "RB"}
	for _, v := range tables {
		res, err := queries.GetPlayerByRank(db, 1, v)
		if err != nil {
			fmt.Println(err)
		}

		fmt.Println(utils.ToJsonString(res))
	}
}
