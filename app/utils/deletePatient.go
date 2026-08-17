package utils

import (
	"database/sql"
)

func DeletePatient(db *sql.DB, cpf string) error {
	query := `DELETE FROM patients WHERE cpf = $1`

	result, err := db.Exec(query, cpf)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
