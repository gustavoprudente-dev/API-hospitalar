package handlers

import (
	"database/sql"
	"errors"
	"hospital-teste/app/utils"
	"html/template"
	"log"
	"net/http"
)

// patientTemplate renderiza a ficha do paciente. É html/template, e não
// fmt.Fprintf: os dados vêm do banco e podem conter marcação (um paciente
// cadastrado com nome "<script>…</script>" executaria o script em quem o
// buscasse). O html/template escapa cada campo de acordo com o contexto.
// O template é compilado uma única vez, na carga do pacote.
var patientTemplate = template.Must(template.New("patient").Funcs(template.FuncMap{
	"formatCPF": formatCPF,
	"ouTraco":   ouTraco,
}).Parse(`<!DOCTYPE html>
<html lang="pt-BR">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <meta name="color-scheme" content="dark">
    <title>Resultado da Busca — Hospital Teste</title>
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
    <link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&display=swap" rel="stylesheet">
    <link rel="stylesheet" href="/static/styles/theme.css">
    <link rel="stylesheet" href="/static/styles/getPatient.style.css">
</head>
<body>
    <div class="container">
        <a href="/static/forms/getPatient.html" class="back-link">← Voltar à Busca</a>
        <h1><span class="title-icon"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M16 4h2a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2"></path><rect x="8" y="2" width="8" height="4" rx="1" ry="1"></rect></svg></span>Ficha do Paciente</h1>
        <p class="form-subtitle">Registro #{{.ID}} · cadastrado em {{.CreatedAt}}</p>
        <div class="result-card">
            <div class="field highlight wide">
                <span class="label">Nome Completo</span>
                <span class="value">{{.FullName}}</span>
            </div>
            <div class="field">
                <span class="label">CPF</span>
                <span class="value">{{formatCPF .CPF}}</span>
            </div>
            <div class="field">
                <span class="label">Data de Nascimento</span>
                <span class="value">{{.BirthDate}}</span>
            </div>
            <div class="field">
                <span class="label">Telefone</span>
                <span class="value">{{ouTraco .Phone}}</span>
            </div>
            <div class="field wide">
                <span class="label">Diagnóstico</span>
                <span class="value">{{ouTraco .Diagnosis}}</span>
            </div>
        </div>
        <a href="/static/forms/getPatient.html" class="btn-back">Nova Busca</a>
    </div>
</body>
</html>`))

// GetPatientHandler recebe GET /buscar?cpf=... e renderiza a ficha do paciente.
func GetPatientHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
			return
		}

		raw := r.URL.Query().Get("cpf")
		if raw == "" {
			http.Redirect(w, r, getFormPath, http.StatusSeeOther)
			return
		}

		cpf, err := normalizeCPF(raw)
		if err != nil {
			redirectWithStatus(w, r, getFormPath, "error", err.Error())
			return
		}

		patient, err := utils.GetPatient(db, cpf)
		if err != nil {
			// Só dizemos "não encontrado" quando a consulta de fato não
			// retornou linhas; falha de banco é erro interno, não ausência.
			if errors.Is(err, sql.ErrNoRows) {
				redirectWithStatus(w, r, getFormPath, "error", "Nenhum paciente cadastrado com este CPF.")
				return
			}
			log.Printf("buscar: erro ao consultar paciente (cpf=%s): %v", maskCPF(cpf), err)
			redirectWithStatus(w, r, getFormPath, "error", internalErrorMsg)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := patientTemplate.Execute(w, patient); err != nil {
			// O status já foi enviado neste ponto; resta registrar a falha.
			log.Printf("buscar: erro ao renderizar a ficha do paciente: %v", err)
		}
	}
}
