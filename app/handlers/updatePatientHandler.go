package handlers

import (
	"database/sql"
	"errors"
	"hospital-teste/app/utils"
	"log"
	"net/http"
)

// UpdatePatientHandler recebe POST /atualizar e altera nome, telefone e
// diagnóstico do paciente identificado pelo CPF. CPF e data de nascimento não
// são editáveis: o CPF é a chave de busca e a data é um dado imutável.
func UpdatePatientHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Redirect(w, r, updateFormPath, http.StatusSeeOther)
			return
		}

		if err := r.ParseForm(); err != nil {
			log.Printf("atualizar: formulário malformado: %v", err)
			redirectWithStatus(w, r, updateFormPath, "error", "Não foi possível ler os dados enviados.")
			return
		}

		cpf, err := normalizeCPF(r.FormValue("cpf"))
		if err != nil {
			redirectWithStatus(w, r, updateFormPath, "error", err.Error())
			return
		}

		fullName, err := validateName(r.FormValue("full_name"))
		if err != nil {
			redirectWithStatus(w, r, updateFormPath, "error", err.Error())
			return
		}

		phone, err := validatePhone(r.FormValue("phone"))
		if err != nil {
			redirectWithStatus(w, r, updateFormPath, "error", err.Error())
			return
		}

		diagnosis, err := validateDiagnosis(r.FormValue("diagnosis"))
		if err != nil {
			redirectWithStatus(w, r, updateFormPath, "error", err.Error())
			return
		}

		if err := utils.UpdatePatient(db, cpf, fullName, phone, diagnosis); err != nil {
			// UpdatePatient devolve ErrNoRows quando nenhuma linha foi afetada.
			if errors.Is(err, sql.ErrNoRows) {
				redirectWithStatus(w, r, updateFormPath, "error", "Nenhum paciente cadastrado com este CPF.")
				return
			}
			log.Printf("atualizar: erro ao atualizar paciente (cpf=%s): %v", maskCPF(cpf), err)
			redirectWithStatus(w, r, updateFormPath, "error", internalErrorMsg)
			return
		}

		redirectWithStatus(w, r, updateFormPath, "success", "Paciente atualizado com sucesso!")
	}
}
