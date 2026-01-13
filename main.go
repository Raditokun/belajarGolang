//Create a main.go for a simple User API, containerize it with Docker, and push it to GitHub.

package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

var DB *sql.DB //connecting to the database

func initDB() {
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		connStr = "postgres://radit:secret@localhost/aimlabs?sslmode=disable"
	}

	var err error
	DB, err = sql.Open("postgres", connStr)

	if err != nil {
		log.Fatal("failed to open Data base: ", err)
	}
	if err = DB.Ping(); err != nil {
		log.Fatal("cannot connect to DB: ", err)
	}
	fmt.Println("Successfully connected to the database!")
}

func main() {
	initDB()

	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	r.Run(":8080")
}
