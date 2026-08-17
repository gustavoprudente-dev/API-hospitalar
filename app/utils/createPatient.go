package utils

import (
	"database/sql"
)

func CreatePatient(db *sql.DB, fullName, cpf, birthDate, phone, diagnosis string) error {
	query := `INSERT INTO patients (full_name, cpf, birth_date, phone, diagnosis)
	           VALUES ($1, $2, $3, $4, $5)`

	_, err := db.Exec(query, fullName, cpf, birthDate, phone, diagnosis)
	if err != nil {
		return err
	}

	return nil
}
