package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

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

	getTopPlayerByPosition(db)
}

func getTopPlayerByPosition(db *sql.DB) {
	tables := []string{"WR", "TE", "QB", "RB"}
	for _, v := range tables {
		res, err := getPlayerByRank(db, 1, v)
		if err != nil {
			fmt.Println(err)
		}

		fmt.Println(toJsonString(res))
	}
}

func createTables(db *sql.DB) {
	tables := []string{"WR", "TE", "QB", "RB"}
	CreatePlayerTable(db, "players")
	for _, v := range tables {
		CreatePlayerTable(db, v)
		ImportCSVWithSQLiteCLI("./data/2025/2025.db", "./data/2025/"+v+"_season.csv", "players")
		normalizePlayerTable(db, v)
	}
	normalizePlayerTable(db, "players")
}

var validTableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func ImportCSVWithSQLiteCLI(
	dbPath string,
	csvPath string,
	tableName string,
) error {
	if !validTableName.MatchString(tableName) {
		return fmt.Errorf("invalid table name %q", tableName)
	}

	absoluteCSVPath, err := filepath.Abs(csvPath)
	if err != nil {
		return fmt.Errorf("resolve CSV path: %w", err)
	}

	// strconv.Quote protects paths containing spaces.
	importCommand := fmt.Sprintf(
		`.import --csv --skip 1 %s %s`,
		strconv.Quote(absoluteCSVPath),
		tableName,
	)

	cmd := exec.Command("sqlite3", dbPath, importCommand)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf(
			"import CSV into %q: %w\nsqlite3 output: %s",
			tableName,
			err,
			output,
		)
	}

	return nil
}

func getPlayerByRank(db *sql.DB, rank int, position string) (Player, error) {
	sql := "SELECT * from " + position + ` where rank = ?`
	row := db.QueryRow(sql, rank)

	p := &Player{}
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

func getTopWRs(db *sql.DB) ([]TopWRs, error) {
	query := "select PlayerName, ReceivingYDS from WR where ReceivingYDS != \"\" order by ReceivingYDS desc limit 10"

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

func normalizePlayerTable(db *sql.DB, tableName string) error {
	table, err := quoteIdentifier(tableName)
	if err != nil {
		return err
	}

	realColumns := []string{
		"PassingYDS",
		"PassingTD",
		"PassingInt",
		"RushingYDS",
		"ReceivingYDS",
		"FanPtsAgainst-Pts",
		"ReceptionPercentage",
		"TotalPoints",
	}

	integerColumns := []string{
		"RushingTD",
		"ReceivingRec",
		"ReceivingTD",
		"RetTD",
		"FumTD",
		"2PT",
		"Fum",
		"TouchCarries",
		"TouchReceptions",
		"Touches",
		"TargetsReceptions",
		"Targets",
		"RzTarget",
		"RzTouch",
		"RzG2G",
		"Rank",
	}

	var assignments []string

	for _, column := range realColumns {
		column, err := quoteIdentifier(column)
		if err != nil {
			return err
		}

		assignments = append(assignments, fmt.Sprintf(
			`%s = CAST(NULLIF(TRIM(%s), '') AS REAL)`,
			column,
			column,
		))
	}

	for _, column := range integerColumns {
		column, err := quoteIdentifier(column)
		if err != nil {
			return err
		}

		assignments = append(assignments, fmt.Sprintf(
			`%s = CAST(NULLIF(TRIM(%s), '') AS INTEGER)`,
			column,
			column,
		))
	}

	query := fmt.Sprintf(
		"UPDATE %s SET %s",
		table,
		strings.Join(assignments, ", "),
	)

	if _, err := db.Exec(query); err != nil {
		return fmt.Errorf("normalize table %q: %w", tableName, err)
	}

	return nil
}

func CreatePlayerTable(db *sql.DB, tableName string) error {
	quotedTableName, err := quoteIdentifier(tableName)
	if err != nil {
		return err
	}

	dropQuery := "DROP TABLE " + tableName
	if _, err := db.Exec(dropQuery); err != nil {
		return fmt.Errorf("drop table %q: %w", tableName, err)
	}

	query := fmt.Sprintf(`
		CREATE TABLE %s (
			"PlayerName"            TEXT,
			"PlayerId"              TEXT,
			"Pos"                   TEXT,
			"Team"                  TEXT,
			"PassingYDS"            REAL,
			"PassingTD"             REAL,
			"PassingInt"            REAL,
			"RushingYDS"            REAL,
			"RushingTD"             INTEGER,
			"ReceivingRec"          INTEGER,
			"ReceivingYDS"          REAL,
			"ReceivingTD"           INTEGER,
			"RetTD"                 INTEGER,
			"FumTD"                 INTEGER,
			"2PT"                   INTEGER,
			"Fum"                   INTEGER,
			"FanPtsAgainst-Pts"     REAL,
			"TouchCarries"          INTEGER,
			"TouchReceptions"       INTEGER,
			"Touches"               INTEGER,
			"TargetsReceptions"     INTEGER,
			"Targets"               INTEGER,
			"ReceptionPercentage"   REAL,
			"RzTarget"              INTEGER,
			"RzTouch"               INTEGER,
			"RzG2G"                 INTEGER,
			"Rank"                  INTEGER,
			"TotalPoints"           REAL
		);`, quotedTableName)

	if _, err := db.Exec(query); err != nil {
		return fmt.Errorf("create player table %q: %w", tableName, err)
	}

	return nil
}

// quoteIdentifier safely quotes a SQLite identifier such as a table name.
func quoteIdentifier(name string) (string, error) {
	if strings.TrimSpace(name) == "" {
		return "", errors.New("table name cannot be empty")
	}
	if strings.ContainsRune(name, '\x00') {
		return "", errors.New("table name cannot contain a NUL character")
	}

	// A quote inside a quoted SQLite identifier is escaped by doubling it.
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`, nil
}
func toJsonString(content any) string {
	json, err := json.MarshalIndent(content, "", "  ")
	if err != nil {
		fmt.Println("Error converting to json", err)
		panic(err)
	}
	return string(json)
}

type Player struct {
	PlayerName string `json:"PlayerName"`
	PlayerId   string `json:"PlayerId"`
	Pos        string `json:"Pos"`
	Team       string `json:"Team"`

	PassingYDS *float64 `json:"PassingYDS"`
	PassingTD  *float64 `json:"PassingTD"`
	PassingInt *float64 `json:"PassingInt"`
	RushingYDS *float64 `json:"RushingYDS"`

	RushingTD    *int64   `json:"RushingTD"`
	ReceivingRec *int64   `json:"ReceivingRec"`
	ReceivingYDS *float64 `json:"ReceivingYDS"`
	ReceivingTD  *int64   `json:"ReceivingTD"`
	RetTD        *int64   `json:"RetTD"`
	FumTD        *int64   `json:"FumTD"`
	TwoPT        *int64   `json:"TwoPT"`
	Fum          *int64   `json:"Fum"`

	FanPtsAgainstPts *float64 `json:"FanPtsAgainstPts"`

	TouchCarries        *int64   `json:"TouchCarries"`
	TouchReceptions     *int64   `json:"TouchReceptions"`
	Touches             *int64   `json:"Touches"`
	TargetsReceptions   *int64   `json:"TargetsReceptions"`
	Targets             *int64   `json:"Targets"`
	ReceptionPercentage *float64 `json:"ReceptionPercentage"`

	RzTarget *int64 `json:"RzTarget"`
	RzTouch  *int64 `json:"RzTouch"`
	RzG2G    *int64 `json:"RzG2G"`
	Rank     *int64 `json:"Rank"`

	TotalPoints *float64 `json:"TotalPoints"`
}

type TopWRs struct {
	PlayerName   string
	ReceivingYDS float32
}
