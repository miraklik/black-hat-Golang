package db

import (
	"database/sql"
	"log"
)

type Task struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type History struct {
	TaskID int    `json:"task_id"`
	Name   string `json:"name"`
	Result string `json:"result"`
}

var DB *sql.DB

func InitDB() {
	var err error
	DB, err := sql.Open("sqlite3", "tasks.db")
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}

	createTableTasks := `
	CREATE TABLE IF NOT EXISTS tasks (
        id INTEGER NOT NULL PRIMARY KEY,
        name TEXT NOT NULL
    );`

	_, err = DB.Exec(createTableTasks)
	if err != nil {
		log.Fatalf("failed to create tasks table: %v", err)
	}

	createTableHistory := `
	CREATE TABLE IF NOT EXISTS history (
        task_id INTEGER NOT NULL,
        name TEXT NOT NULL,
        result TEXT NOT NULL
    );`

	_, err = DB.Exec(createTableHistory)
	if err != nil {
		log.Fatalf("failed to create tasks table: %v", err)
	}
}
