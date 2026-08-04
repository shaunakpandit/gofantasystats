package queries

import (
	"database/sql"

	"github.com/shaunakpandit/gofantasystats/models"
)

func GetPlayerByRank(db *sql.DB, rank int, position string) (models.Player, error) {
	sql := `SELECT * from players where Pos = ? and Rank = ?`
	row := db.QueryRow(sql, position, rank)

	p := &models.Player{}
	err := row.Scan(
		&p.PlayerName,
		&p.PlayerId,
		&p.Pos,
		&p.Team,
		&p.PassingYDS,
		&p.PassingTD,
		&p.PassingInt,
		&p.RushingYDS,
		&p.RushingTD,
		&p.ReceivingRec,
		&p.ReceivingYDS,
		&p.ReceivingTD,
		&p.RetTD,
		&p.FumTD,
		&p.TwoPT,
		&p.Fum,
		&p.FanPtsAgainstPts,
		&p.TouchCarries,
		&p.TouchReceptions,
		&p.Touches,
		&p.TargetsReceptions,
		&p.Targets,
		&p.ReceptionPercentage,
		&p.RzTarget,
		&p.RzTouch,
		&p.RzG2G,
		&p.Rank,
		&p.TotalPoints,
	)

	if err != nil {
		return *p, err
	}

	return *p, nil
}
