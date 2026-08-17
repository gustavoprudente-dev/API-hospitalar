package utils

import (
	"database/sql"
)

type Patient struct {
	ID        int
	FullName  string
	CPF       string
	BirthDate string
	Phone     string
	Diagnosis string
	CreatedAt string
}

func GetPatient(db *sql.DB, cpf string) (Patient, error) {
	var p Patient

	// A data sai formatada no padrão brasileiro porque só é usada para exibição.
	query := `SELECT id, full_name, cpf,
	           TO_CHAR(birth_date, 'DD/MM/YYYY'),
	           COALESCE(phone, ''),
	           COALESCE(diagnosis, ''),
	           TO_CHAR(created_at, 'DD/MM/YYYY HH24:MI')
	           FROM patients WHERE cpf = $1`

	err := db.QueryRow(query, cpf).Scan(
		&p.ID,
		&p.FullName,
		&p.CPF,
		&p.BirthDate,
		&p.Phone,
		&p.Diagnosis,
		&p.CreatedAt,
	)

	if err != nil {
		return p, err
	}

	return p, nil
}
