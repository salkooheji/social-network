package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"golang.org/x/crypto/bcrypt"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	if len(os.Args) < 3 {
		log.Fatal("Usage: go run main.go <email> <password>")
	}

	email := os.Args[1]
	password := os.Args[2]

	db, err := sql.Open("sqlite3", "./data/socialnetwork.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Get stored hash
	var storedHash string
	err = db.QueryRow(
		"SELECT password FROM users WHERE email = ?",
		email,
	).Scan(&storedHash)
	
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Stored hash: %s\n", storedHash)
	fmt.Printf("Input password: %s\n", password)

	// Compare
	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password))
	if err != nil {
		fmt.Println("❌ Password DOES NOT MATCH")
		fmt.Printf("Comparison error: %v\n", err)
		
		// Generate what the hash should be
		newHash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		fmt.Printf("New hash for input: %s\n", newHash)
	} else {
		fmt.Println("✅ Password matches!")
	}
}