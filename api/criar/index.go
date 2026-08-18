// Ponto de entrada da função serverless da Vercel para POST /criar.
//
// Cada arquivo em api/ é compilado isoladamente pelo builder da Vercel — não
// enxerga os demais arquivos desta pasta. Por isso a lógica compartilhada
// (validação, SQL, pool de conexão) fica nos pacotes app/handlers e app/utils,
// importados normalmente; aqui só há o wrapper que os conecta ao runtime.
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
		log.Printf("criar: erro ao conectar ao banco: %v", err)
		http.Error(w, "Erro interno no servidor. Tente novamente em instantes.", http.StatusInternalServerError)
		return
	}
	handlers.CreatePatientHandler(db)(w, r)
}
