package queries

import (
	"database/sql"

	"github.com/shaunakpandit/gofantasystats/models"
)

func getTopWRs(db *sql.DB) ([]models.TopWRs, error) {
	query := "select PlayerName, ReceivingYDS from WR where ReceivingYDS != \"\" order by ReceivingYDS desc limit 10"

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.TopWRs
	for rows.Next() {
		r := &models.TopWRs{}
		err := rows.Scan(&r.PlayerName, &r.ReceivingYDS)
		if err != nil {
			return nil, err
		}
		results = append(results, *r)
	}

	return results, nil
}
