package utils

import (
	"database/sql"
)

func UpdatePatient(db *sql.DB, cpf, fullName, phone, diagnosis string) error {
	query := `UPDATE patients
	           SET full_name = $1, phone = $2, diagnosis = $3
	           WHERE cpf = $4`

	result, err := db.Exec(query, fullName, phone, diagnosis, cpf)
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
