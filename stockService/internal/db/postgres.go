package db

import (
    "database/sql"
    "fmt"
    _ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectPostgres(host, port, user, password, dbname string) *sql.DB {
    psqlInfo := fmt.Sprintf("host=%s port=%s user=%s "+
    "password=%s dbname=%s sslmode=disable",
    host, port, user, password, dbname)

    var err error
    DB, err = sql.Open("postgres", psqlInfo)
    if err != nil {
		panic(err)
	}

    err = DB.Ping()
    if err != nil {
        panic(err)
    }

    fmt.Println("Successfully connected!")
    return  DB
}
