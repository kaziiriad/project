package core

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"	
	_ "github.com/jackc/pgx/v5/stdlib" // Import the pgx stdlib adapter
)


// DB is the database connection.
var DB *sql.DB

// ConnectDB initializes the database connection.
func ConnectDB() {
	// TODO: Move connection details to environment variables.

	envErr := godotenv.Load()
	if envErr != nil {
		log.Fatalf("Error loading .env file: %s", envErr)
	}

	connStr := os.Getenv("DB_URL")
	var err error
	DB, err = sql.Open("pgx", connStr)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatalf("Unable to ping database: %v\n", err)
	}

	fmt.Println("Successfully connected to the database!")
}
