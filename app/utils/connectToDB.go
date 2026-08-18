package utils

import (
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

// ConnectToDB abre o pool de conexões com o PostgreSQL.
//
// Deve ser chamada uma única vez, na inicialização do servidor: *sql.DB já é um
// pool seguro para uso concorrente e reaproveita as conexões automaticamente.
// Abrir (e fechar) um *sql.DB por requisição desperdiça um handshake TCP inteiro
// a cada acesso e esgota as conexões do banco sob carga.
func ConnectToDB() (*sql.DB, error) {
	// Ausência do .env não é erro: em produção as variáveis vêm do ambiente.
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("erro ao ler o arquivo .env: %w", err)
	}

	required := []string{"DB_USER", "DB_PASSWORD", "DB_NAME", "DB_HOST", "DB_PORT"}
	values := make(map[string]string, len(required))
	var missing []string

	for _, key := range required {
		values[key] = os.Getenv(key)
		if values[key] == "" {
			missing = append(missing, key)
		}
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf(
			"variáveis de ambiente ausentes: %s — copie o arquivo .env.example para .env e preencha os valores",
			strings.Join(missing, ", "),
		)
	}

	// sslmode tem padrão "disable" (Postgres local via Docker Compose); provedores
	// gerenciados (Neon, Supabase, Railway etc.) exigem "require" em produção.
	sslmode := os.Getenv("DB_SSLMODE")
	if sslmode == "" {
		sslmode = "disable"
	}

	// A DSN é montada via url.URL para que senhas com caracteres especiais
	// (espaço, aspas, barra invertida) sejam escapadas corretamente.
	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(values["DB_USER"], values["DB_PASSWORD"]),
		Host:     net.JoinHostPort(values["DB_HOST"], values["DB_PORT"]),
		Path:     values["DB_NAME"],
		RawQuery: url.Values{"sslmode": {sslmode}}.Encode(),
	}

	db, err := sql.Open("postgres", dsn.String())
	if err != nil {
		return nil, fmt.Errorf("erro ao abrir a conexão com o banco: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(1 * time.Minute)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("banco de dados inacessível em %s:%s: %w", values["DB_HOST"], values["DB_PORT"], err)
	}

	return db, nil
}
