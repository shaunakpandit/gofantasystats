package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/glebarez/go-sqlite"
	"github.com/shaunakpandit/gofantasystats/queries"
	"github.com/shaunakpandit/gofantasystats/tables"
	"github.com/shaunakpandit/gofantasystats/utils"
)

func main() {
	years := []string{"2020", "2021", "2022", "2023", "2024", "2025"}
	dbPath := filepath.Join("data", "fantasyStats.db")

	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		fmt.Println(err)
		return
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		fmt.Println(err)
		return
	}

	if err := tables.CreateTables(db, dbPath, years); err != nil {
		fmt.Println(err)
		return
	}

	getTopPlayerByPosition(db, "2022")
}

func getTopPlayerByPosition(db *sql.DB, year string) {
	for _, position := range []string{"WR", "TE", "QB", "RB"} {
		res, err := queries.GetPlayerByRank(db, 1, position, year)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Println(utils.ToJsonString(res))
	}
}
