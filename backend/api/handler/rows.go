package handler

import (
	"database/sql"
	"log"
)

// Close on early returns as well as after normal iteration. Do not log query data.
func closeRows(rows *sql.Rows) {
	if err := rows.Close(); err != nil {
		log.Print("Failed to close database rows")
	}
}
