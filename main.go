package main

import (
    "database/sql"
    "fmt"
    _ "github.com/glebarez/go-sqlite"
)

func main() {
    // Connect to the SQLite database
    db, err := sql.Open("sqlite", "./local.db")
    if err != nil {
        fmt.Println(err)
        return
    }

    sql := "CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY, name TEXT, age INTEGER)"
    _, err = db.Exec(sql)
    if err != nil {
        fmt.Println(err)
        return
    }

    defer db.Close()
    fmt.Println("Connected to the SQLite database successfully.")

    // Get the version of SQLite
    var sqliteVersion string
    err = db.QueryRow("select sqlite_version()").Scan(&sqliteVersion)
    if err != nil {
        fmt.Println(err)
        return
    }

    fmt.Println(sqliteVersion)
}
