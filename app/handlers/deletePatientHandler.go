package handlers

import (
	"database/sql"
	"errors"
	"hospital-teste/app/utils"
	"log"
	"net/http"
)

// DeletePatientHandler recebe POST /deletar e remove o paciente do CPF informado.
func DeletePatientHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Redirect(w, r, deleteFormPath, http.StatusSeeOther)
			return
		}

		if err := r.ParseForm(); err != nil {
			log.Printf("deletar: formulário malformado: %v", err)
			redirectWithStatus(w, r, deleteFormPath, "error", "Não foi possível ler os dados enviados.")
			return
		}

		cpf, err := normalizeCPF(r.FormValue("cpf"))
		if err != nil {
			redirectWithStatus(w, r, deleteFormPath, "error", err.Error())
			return
		}

		if err := utils.DeletePatient(db, cpf); err != nil {
			// DeletePatient devolve ErrNoRows quando nenhuma linha foi removida.
			if errors.Is(err, sql.ErrNoRows) {
				redirectWithStatus(w, r, deleteFormPath, "error", "Nenhum paciente cadastrado com este CPF.")
				return
			}
			log.Printf("deletar: erro ao remover paciente (cpf=%s): %v", maskCPF(cpf), err)
			redirectWithStatus(w, r, deleteFormPath, "error", internalErrorMsg)
			return
		}

		redirectWithStatus(w, r, deleteFormPath, "success", "Paciente deletado com sucesso!")
	}
}
