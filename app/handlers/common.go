package handlers

import (
	"errors"
	"net/http"
	"net/url"

	"github.com/lib/pq"
)

const (
	createFormPath = "/static/forms/createPatient.html"
	getFormPath    = "/static/forms/getPatient.html"
	updateFormPath = "/static/forms/updatePatient.html"
	deleteFormPath = "/static/forms/deletePatient.html"
)

const internalErrorMsg = "Erro interno no servidor. Tente novamente em instantes."

func redirectWithStatus(w http.ResponseWriter, r *http.Request, formPath, status, msg string) {
	target := formPath + "?status=" + url.QueryEscape(status) + "&msg=" + url.QueryEscape(msg)
	http.Redirect(w, r, target, http.StatusSeeOther)
}

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return pqErr.Code == "23505"
	}
	return false
}

func maskCPF(cpf string) string {
	if len(cpf) != 11 {
		return "***"
	}
	return cpf[:3] + "*****" + cpf[8:]
}

func formatCPF(cpf string) string {
	if len(cpf) != 11 {
		return cpf
	}
	return cpf[:3] + "." + cpf[3:6] + "." + cpf[6:9] + "-" + cpf[9:]
}

func ouTraco(valor string) string {
	if valor == "" {
		return "—"
	}
	return valor
}
