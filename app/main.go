package main

import (
	"hospital-teste/app/handlers"
	"hospital-teste/app/utils"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	db, err := utils.ConnectToDB()
	if err != nil {
		log.Fatalf("Erro ao conectar ao banco de dados: %v", err)
	}
	defer db.Close()

	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fileServer))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, "./static/index.html")
	})

	mux.Handle("/criar", handlers.CreatePatientHandler(db))
	mux.Handle("/buscar", handlers.GetPatientHandler(db))
	mux.Handle("/atualizar", handlers.UpdatePatientHandler(db))
	mux.Handle("/deletar", handlers.DeletePatientHandler(db))

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Servidor do Hospital Teste iniciado com sucesso em http://localhost:%s", port)

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Erro ao iniciar o servidor HTTP: %v", err)
	}
}
