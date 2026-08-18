package utils

import (
	"database/sql"
	"sync"
)

var (
	pooledDBOnce sync.Once
	pooledDB     *sql.DB
	pooledDBErr  error
)

// GetPooledDB abre o pool de conexões na primeira chamada e o reaproveita nas
// seguintes, dentro do mesmo processo. Em ambientes serverless (Vercel) cada
// função roda em seu próprio processo, isolado das demais: isto reaproveita a
// conexão apenas entre invocações "quentes" da mesma instância de função,
// nunca entre funções diferentes — daí a exigência de um Postgres com pooler
// (ex.: Neon, Supabase) em produção, para tolerar conexões concorrentes de
// múltiplas instâncias.
func GetPooledDB() (*sql.DB, error) {
	pooledDBOnce.Do(func() {
		pooledDB, pooledDBErr = ConnectToDB()
	})
	return pooledDB, pooledDBErr
}
