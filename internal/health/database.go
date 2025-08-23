package health

import (
	"database/sql"
	"errors"
)

func DatabaseCheck(db *sql.DB) func() error {
	return func() error {
		if err := db.Ping(); err != nil {
			return errors.New("database not reachable: " + err.Error())
		}
		return nil
	}
}
