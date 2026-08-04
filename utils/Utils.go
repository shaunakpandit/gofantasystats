package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// quoteIdentifier safely quotes a SQLite identifier such as a table name.
func QuoteIdentifier(name string) (string, error) {
	if strings.TrimSpace(name) == "" {
		return "", errors.New("table name cannot be empty")
	}
	if strings.ContainsRune(name, '\x00') {
		return "", errors.New("table name cannot contain a NUL character")
	}

	// A quote inside a quoted SQLite identifier is escaped by doubling it.
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`, nil
}
func ToJsonString(content any) string {
	json, err := json.MarshalIndent(content, "", "  ")
	if err != nil {
		fmt.Println("Error converting to json", err)
		panic(err)
	}
	return string(json)
}
