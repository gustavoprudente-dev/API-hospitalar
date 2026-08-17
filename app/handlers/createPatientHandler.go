package handlers

import (
	"database/sql"
	"hospital-teste/app/utils"
	"log"
	"net/http"
)

// CreatePatientHandler recebe POST /criar e insere um novo paciente.
// Recebe o pool de conexões já aberto na inicialização do servidor.
func CreatePatientHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Redirect(w, r, createFormPath, http.StatusSeeOther)
			return
		}

		if err := r.ParseForm(); err != nil {
			log.Printf("criar: formulário malformado: %v", err)
			redirectWithStatus(w, r, createFormPath, "error", "Não foi possível ler os dados enviados.")
			return
		}

		fullName, err := validateName(r.FormValue("full_name"))
		if err != nil {
			redirectWithStatus(w, r, createFormPath, "error", err.Error())
			return
		}

		cpf, err := normalizeCPF(r.FormValue("cpf"))
		if err != nil {
			redirectWithStatus(w, r, createFormPath, "error", err.Error())
			return
		}

		birthDate, err := validateBirthDate(r.FormValue("birth_date"))
		if err != nil {
			redirectWithStatus(w, r, createFormPath, "error", err.Error())
			return
		}

		phone, err := validatePhone(r.FormValue("phone"))
		if err != nil {
			redirectWithStatus(w, r, createFormPath, "error", err.Error())
			return
		}

		diagnosis, err := validateDiagnosis(r.FormValue("diagnosis"))
		if err != nil {
			redirectWithStatus(w, r, createFormPath, "error", err.Error())
			return
		}

		if err := utils.CreatePatient(db, fullName, cpf, birthDate, phone, diagnosis); err != nil {
			// Só afirmamos "CPF já existe" quando o banco realmente reportou
			// violação de UNIQUE; qualquer outra falha é interna.
			if isUniqueViolation(err) {
				redirectWithStatus(w, r, createFormPath, "error", "Já existe um paciente cadastrado com este CPF.")
				return
			}
			log.Printf("criar: erro ao inserir paciente (cpf=%s): %v", maskCPF(cpf), err)
			redirectWithStatus(w, r, createFormPath, "error", internalErrorMsg)
			return
		}

		redirectWithStatus(w, r, createFormPath, "success", "Paciente cadastrado com sucesso!")
	}
}
