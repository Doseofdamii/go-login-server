# Simple Go Login Server 🚀

A beginner-friendly HTTP server in Go with user signup and login functionality using PostgreSQL.

## 📋 What You Need

1. **Go installed** (version 1.21 or higher)
   - Download from: https://golang.org/dl/

2. **PostgreSQL installed and running**
   - Download from: https://www.postgresql.org/download/
   - Default settings: username=postgres, password=postgres, port=5432

## 🛠️ Setup Instructions

### Step 1: Install PostgreSQL
Make sure PostgreSQL is running on your computer. Create a database called `myapp`:

```bash
# Connect to PostgreSQL
psql -U postgres

# Inside PostgreSQL, create the database
CREATE DATABASE myapp;

# Exit PostgreSQL
\q
```

### Step 2: Install Go Dependencies
In your project folder, run:

```bash
go mod download
```

This downloads the libraries we need:
- `github.com/lib/pq` - talks to PostgreSQL
- `golang.org/x/crypto/bcrypt` - encrypts passwords safely

### Step 3: Run the Server

```bash
go run main.go
```

You should see:
```
✅ Connected to database successfully!
✅ Users table ready!
🚀 Server starting on http://localhost:8080
```

## 🧪 Testing the Server

### Test 1: Signup (Create a New User)

```bash
curl -X POST http://localhost:8080/signup \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"secret123"}'
```

Expected response:
```json
{
  "message": "User created successfully",
  "user_id": 1,
  "username": "alice"
}
```

### Test 2: Login (Authenticate)

```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"secret123"}'
```

Expected response:
```json
{
  "message": "Login successful",
  "user_id": 1,
  "username": "alice"
}
```

### Test 3: Wrong Password

```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"wrongpassword"}'
```

Expected response:
```
Invalid username or password
```

## 📁 Project Structure

```
.
├── main.go        # Main server code
├── go.mod         # Dependencies list
└── README.md      # This file
```

## 🔧 Configuration

If your PostgreSQL has different settings, change this line in `main.go`:

```go
connStr := "host=localhost port=5432 user=postgres password=postgres dbname=myapp sslmode=disable"
```

## ⚠️ Important Security Notes

This is a **learning project**. For real applications, you'd also need:
- JWT tokens or sessions for staying logged in
- HTTPS encryption
- Better error handling
- Input validation
- Rate limiting
- Environment variables for database credentials

## 🎓 What This Code Teaches

1. **HTTP server basics** - handling requests and responses
2. **Database operations** - connecting to PostgreSQL, creating tables, inserting/querying data
3. **Password security** - hashing passwords with bcrypt
4. **JSON handling** - parsing and sending JSON data
5. **Error handling** - checking for errors and responding appropriately

## 🐛 Troubleshooting

**"Error connecting to database"**
- Make sure PostgreSQL is running
- Check your username/password in the connection string

**"Port already in use"**
- Another program is using port 8080
- Change the port in `main.go` (line with `port := "8080"`)

**"Module not found"**
- Run `go mod download` again
- Make sure you're in the project directory

Have fun learning Go! 🎉
