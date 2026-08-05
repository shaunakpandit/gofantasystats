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

var validYear = regexp.MustCompile(`^\d{4}$`)

func CreateTables(db *sql.DB, dbPath string, years []string) error {
	for _, year := range years {
		exists, err := tableExists(db, year)
		if err != nil {
			return err
		}
		if exists {
			continue
		}

		if err := createPlayerTable(db, year); err != nil {
			return err
		}

		for _, position := range []string{"WR", "TE", "QB", "RB"} {
			csvPath := filepath.Join("data", year, position+"_season.csv")
			if err := importCSVWithSQLiteCLI(dbPath, csvPath, year); err != nil {
				return err
			}
		}

		if err := normalizePlayerTable(db, year); err != nil {
			return err
		}
	}

	return nil
}

func tableExists(db *sql.DB, year string) (bool, error) {
	if !validYear.MatchString(year) {
		return false, fmt.Errorf("invalid year %q", year)
	}

	var exists bool
	err := db.QueryRow(
		`SELECT EXISTS(
            SELECT 1 FROM sqlite_master
            WHERE type = 'table' AND name = ?
        )`,
		year,
	).Scan(&exists)

	return exists, err
}

func importCSVWithSQLiteCLI(dbPath, csvPath, year string) error {
	if !validYear.MatchString(year) {
		return fmt.Errorf("invalid year %q", year)
	}

	absoluteCSVPath, err := filepath.Abs(csvPath)
	if err != nil {
		return err
	}

	command := fmt.Sprintf(
		`.import --csv --skip 1 %s %s`,
		strconv.Quote(absoluteCSVPath),
		strconv.Quote(year),
	)

	output, err := exec.Command("sqlite3", dbPath, command).CombinedOutput()
	if err != nil {
		return fmt.Errorf("import %s: %w: %s", csvPath, err, output)
	}

	return nil
}

func normalizePlayerTable(db *sql.DB, year string) error {
	table, err := quoteYear(year)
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

	assignments := make([]string, 0, len(realColumns)+len(integerColumns))

	for _, name := range realColumns {
		column, err := utils.QuoteIdentifier(name)
		if err != nil {
			return err
		}
		assignments = append(assignments,
			fmt.Sprintf(`%s = CAST(NULLIF(TRIM(%s), '') AS REAL)`, column, column),
		)
	}

	for _, name := range integerColumns {
		column, err := utils.QuoteIdentifier(name)
		if err != nil {
			return err
		}
		assignments = append(assignments,
			fmt.Sprintf(`%s = CAST(NULLIF(TRIM(%s), '') AS INTEGER)`, column, column),
		)
	}

	_, err = db.Exec(fmt.Sprintf(
		`UPDATE %s SET %s`,
		table,
		strings.Join(assignments, ", "),
	))
	return err
}

func createPlayerTable(db *sql.DB, year string) error {
	table, err := quoteYear(year)
	if err != nil {
		return err
	}

	_, err = db.Exec(fmt.Sprintf(`
        CREATE TABLE %s (
            "PlayerName"          TEXT,
            "PlayerId"            TEXT,
            "Pos"                 TEXT,
            "Team"                TEXT,
            "PassingYDS"          REAL,
            "PassingTD"           REAL,
            "PassingInt"          REAL,
            "RushingYDS"          REAL,
            "RushingTD"           INTEGER,
            "ReceivingRec"        INTEGER,
            "ReceivingYDS"        REAL,
            "ReceivingTD"         INTEGER,
            "RetTD"               INTEGER,
            "FumTD"               INTEGER,
            "2PT"                 INTEGER,
            "Fum"                 INTEGER,
            "FanPtsAgainst-Pts"   REAL,
            "TouchCarries"        INTEGER,
            "TouchReceptions"     INTEGER,
            "Touches"             INTEGER,
            "TargetsReceptions"   INTEGER,
            "Targets"             INTEGER,
            "ReceptionPercentage" REAL,
            "RzTarget"            INTEGER,
            "RzTouch"             INTEGER,
            "RzG2G"               INTEGER,
            "Rank"                INTEGER,
            "TotalPoints"         REAL
        )`, table))

	return err
}

func quoteYear(year string) (string, error) {
	if !validYear.MatchString(year) {
		return "", fmt.Errorf("invalid year %q", year)
	}
	return `"` + year + `"`, nil
}
