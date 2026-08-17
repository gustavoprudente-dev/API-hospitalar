package handlers

import (
	"errors"
	"net/http"
	"net/url"

	"github.com/lib/pq"
)

// Caminhos dos formulários usados nos redirecionamentos de retorno.
const (
	createFormPath = "/static/forms/createPatient.html"
	getFormPath    = "/static/forms/getPatient.html"
	updateFormPath = "/static/forms/updatePatient.html"
	deleteFormPath = "/static/forms/deletePatient.html"
)

// Mensagem genérica devolvida ao usuário quando a causa real é um problema
// interno. O detalhe vai para o log do servidor, não para a tela.
const internalErrorMsg = "Erro interno no servidor. Tente novamente em instantes."

// redirectWithStatus devolve o usuário ao formulário de origem com um banner de
// status. O status é "success" ou "error" e a mensagem é escapada na query.
func redirectWithStatus(w http.ResponseWriter, r *http.Request, formPath, status, msg string) {
	target := formPath + "?status=" + url.QueryEscape(status) + "&msg=" + url.QueryEscape(msg)
	http.Redirect(w, r, target, http.StatusSeeOther)
}

// isUniqueViolation informa se o erro é uma violação de constraint UNIQUE
// (código 23505 do PostgreSQL), o que aqui significa CPF já cadastrado.
func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return pqErr.Code == "23505"
	}
	return false
}

// maskCPF esconde os dígitos centrais do CPF para que dados pessoais de
// pacientes não sejam gravados em texto claro nos logs.
func maskCPF(cpf string) string {
	if len(cpf) != 11 {
		return "***"
	}
	return cpf[:3] + "*****" + cpf[8:]
}

// formatCPF devolve o CPF com a máscara usual para exibição. O valor gravado no
// banco é sempre só de dígitos; a pontuação existe apenas na tela.
func formatCPF(cpf string) string {
	if len(cpf) != 11 {
		return cpf
	}
	return cpf[:3] + "." + cpf[3:6] + "." + cpf[6:9] + "-" + cpf[9:]
}

// ouTraco troca um campo opcional vazio por um travessão, para que a ficha não
// exiba um espaço em branco sem explicação.
func ouTraco(valor string) string {
	if valor == "" {
		return "—"
	}
	return valor
}
