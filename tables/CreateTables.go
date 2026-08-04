package tables

import (
	"database/sql"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/shaunakpandit/gofantasystats/utils"
)

func CreateTables(db *sql.DB, year string) error {
	tables := []string{"WR", "TE", "QB", "RB"}
	createPlayerTable(db, "players")
	for _, v := range tables {
		createPlayerTable(db, v)
		err := importCSVWithSQLiteCLI("./data/"+year+"/"+year+".db", "./data/"+year+"/"+v+"_season.csv", "players")
		if err != nil {
			return err
		}
		err = importCSVWithSQLiteCLI("./data/"+year+"/"+year+".db", "./data/"+year+"/"+v+"_season.csv", v)
		if err != nil {
			return err
		}

		normalizePlayerTable(db, v)
	}
	normalizePlayerTable(db, "players")

	return nil
}

var validTableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func importCSVWithSQLiteCLI(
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

func normalizePlayerTable(db *sql.DB, tableName string) error {
	table, err := utils.QuoteIdentifier(tableName)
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
		column, err := utils.QuoteIdentifier(column)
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
		column, err := utils.QuoteIdentifier(column)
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

func createPlayerTable(db *sql.DB, tableName string) error {
	quotedTableName, err := utils.QuoteIdentifier(tableName)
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
