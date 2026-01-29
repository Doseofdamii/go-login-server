package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

// User represents a user in our system
type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"password,omitempty"` // omitempty means don't include if empty in responses
}

// Global database connection
var db *sql.DB

// Initialize database connection
func initDB() {
	var err error
	// Get database URL from environment variable (Render provides this automatically)
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		// Fallback to local PostgreSQL for testing
		connStr = "host=localhost port=5432 user=postgres password=postgres dbname=myapp sslmode=disable"
	}

	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Error connecting to database:", err)
	}

	// Test the connection
	err = db.Ping()
	if err != nil {
		log.Fatal("Error pinging database:", err)
	}

	fmt.Println("✅ Connected to database successfully!")

	// Create users table if it doesn't exist
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		username VARCHAR(100) UNIQUE NOT NULL,
		password VARCHAR(255) NOT NULL
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		log.Fatal("Error creating table:", err)
	}

	fmt.Println("✅ Users table ready!")
}

// Signup handler - creates a new user
func signupHandler(w http.ResponseWriter, r *http.Request) {
	// Only accept POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse the JSON from the request
	var user User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		fmt.Println("❌ Error decoding JSON:", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// DEBUG: Print what we received
	fmt.Printf("📥 Received: username='%s', password='%s'\n", user.Username, user.Password)
	fmt.Printf("📏 Username length: %d, Password length: %d\n", len(user.Username), len(user.Password))

	// Check if username and password are provided
	if user.Username == "" || user.Password == "" {
		fmt.Println("❌ Username or password is empty!")
		http.Error(w, "Username and password are required", http.StatusBadRequest)
		return
	}

	// Hash the password (encrypt it so we don't store plain text)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Error processing password", http.StatusInternalServerError)
		return
	}

	// Insert user into database
	var userID int
	err = db.QueryRow(
		"INSERT INTO users (username, password) VALUES ($1, $2) RETURNING id",
		user.Username,
		string(hashedPassword),
	).Scan(&userID)

	if err != nil {
		// Username might already exist
		http.Error(w, "Username already exists", http.StatusConflict)
		return
	}

	// Send success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":  "User created successfully",
		"user_id":  userID,
		"username": user.Username,
	})
}

// Login handler - authenticates a user
func loginHandler(w http.ResponseWriter, r *http.Request) {
	// Only accept POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse the JSON from the request
	var credentials User
	err := json.NewDecoder(r.Body).Decode(&credentials)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Check if username and password are provided
	if credentials.Username == "" || credentials.Password == "" {
		http.Error(w, "Username and password are required", http.StatusBadRequest)
		return
	}

	// Get user from database
	var storedUser User
	err = db.QueryRow(
		"SELECT id, username, password FROM users WHERE username = $1",
		credentials.Username,
	).Scan(&storedUser.ID, &storedUser.Username, &storedUser.Password)

	if err == sql.ErrNoRows {
		// User not found
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	} else if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Compare the provided password with the hashed password
	err = bcrypt.CompareHashAndPassword([]byte(storedUser.Password), []byte(credentials.Password))
	if err != nil {
		// Password doesn't match
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	// Login successful!
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":  "Login successful",
		"user_id":  storedUser.ID,
		"username": storedUser.Username,
	})
}

// Home handler - just a welcome message
func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Welcome to the Go Login Server!",
		"routes":  "/signup (POST), /login (POST)",
	})
}

func main() {
	// Initialize database connection
	initDB()
	defer db.Close() // Close database when program exits

	// Set up routes
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/signup", signupHandler)
	http.HandleFunc("/login", loginHandler)

	// Get port from environment variable (Render provides this)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Default for local testing
	}

	fmt.Printf("🚀 Server starting on http://localhost:%s\n", port)
	fmt.Println("Routes available:")
	fmt.Println("  POST /signup - Create a new user")
	fmt.Println("  POST /login  - Login with existing user")

	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
