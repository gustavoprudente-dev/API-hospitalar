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

func GetPooledDB() (*sql.DB, error) {
	pooledDBOnce.Do(func() {
		pooledDB, pooledDBErr = ConnectToDB()
	})
	return pooledDB, pooledDBErr
}
