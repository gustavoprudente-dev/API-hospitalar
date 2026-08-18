// Ponto de entrada da função serverless da Vercel para POST /atualizar.
package handler

import (
	"hospital-teste/app/handlers"
	"hospital-teste/app/utils"
	"log"
	"net/http"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	db, err := utils.GetPooledDB()
	if err != nil {
		log.Printf("atualizar: erro ao conectar ao banco: %v", err)
		http.Error(w, "Erro interno no servidor. Tente novamente em instantes.", http.StatusInternalServerError)
		return
	}
	handlers.UpdatePatientHandler(db)(w, r)
}
