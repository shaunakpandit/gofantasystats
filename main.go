package main

import (
	"database/sql"
	"fmt"

	_ "github.com/glebarez/go-sqlite"
	"github.com/shaunakpandit/gofantasystats/queries"
	"github.com/shaunakpandit/gofantasystats/utils"
)

func main() {
	// Connect to the SQLite database
	db, err := sql.Open("sqlite", "./data/2025/2025.db")
	if err != nil {
		fmt.Println(err)
		return
	}

	defer db.Close()

	getTopPlayerByPosition(db)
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
