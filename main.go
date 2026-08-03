package main

import (
	"database/sql"
	"encoding/json"
	"fmt"

	_ "github.com/glebarez/go-sqlite"
)

func main() {
	// Connect to the SQLite database
	db, err := sql.Open("sqlite", "./data/2025/2025.db")
	if err != nil {
		fmt.Println(err)
		return
	}

	defer db.Close()

	top, err := getTopWRs(db)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(toJsonString(top))
}

type TopWRs struct {
	PlayerName   string
	ReceivingYDS int
}

func getTopWRs(db *sql.DB) ([]TopWRs, error) {
	query := "select PlayerName, ReceivingYDS from WR order by ReceivingYDS desc limit 10"

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []TopWRs
	for rows.Next() {
		r := &TopWRs{}
		err := rows.Scan(&r.PlayerName, &r.ReceivingYDS)
		if err != nil {
			return nil, err
		}
		results = append(results, *r)
	}

	return results, nil
}

func toJsonString(content any) string {
	json, err := json.MarshalIndent(content, "", "  ")
	if err != nil {
		fmt.Println("Error converting to json", err)
		panic(err)
	}
	return string(json)
}
