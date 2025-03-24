package main

import (
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// User struct for the database
type User struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Email    string `gorm:"unique" json:"email"`
	Password string `json:"password"`
}

// Response structures
type RegisterResponse struct {
	Message string `json:"message"`
	User    User   `json:"user"`
}

type LoginResponse struct {
	Message string `json:"message"`
	User    User   `json:"user"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

// Database instance
var db *gorm.DB

func initDB() {
	var err error
	db, err = gorm.Open(sqlite.Open("users.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect to database")
	}
	db.AutoMigrate(&User{}) // Migrate the schema
}

// Hash password
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

// Check password
func checkPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

func getLocalIP() (string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}

	for _, iface := range interfaces {
		if iface.Name == "en0" {
			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}

			for _, addr := range addrs {
				if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
					if ipnet.IP.To4() != nil {
						return ipnet.IP.String(), nil
					}
				}
			}
		}
	}
	return "", fmt.Errorf("no local IP found on en0 interface")
}

func main() {
	gin.SetMode(gin.DebugMode)
	r := gin.Default()

	// Add logging middleware
	r.Use(func(c *gin.Context) {
		// Log the incoming request
		gin.DefaultWriter.Write([]byte(fmt.Sprintf("\n[%s] %s %s\n", time.Now().Format(time.RFC3339), c.Request.Method, c.Request.URL.Path)))
		gin.DefaultWriter.Write([]byte(fmt.Sprintf("Headers: %+v\n", c.Request.Header)))
		gin.DefaultWriter.Write([]byte(fmt.Sprintf("Remote IP: %s\n", c.ClientIP())))

		// Process request
		c.Next()

		// Log the response
		gin.DefaultWriter.Write([]byte(fmt.Sprintf("Status: %d\n", c.Writer.Status())))
	})

	// Enable CORS with more permissive settings for local network
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"}, // Allow all origins in development
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	initDB()

	// Register route
	r.POST("/register", func(c *gin.Context) {
		var input User

		// Log the request headers
		gin.DefaultWriter.Write([]byte("Request Headers: " + c.Request.Header.Get("Content-Type") + "\n"))

		// Try to bind the JSON directly
		if err := c.ShouldBindJSON(&input); err != nil {
			gin.DefaultWriter.Write([]byte("Bind Error: " + err.Error() + "\n"))
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid input format: " + err.Error()})
			return
		}

		// Basic validation
		if input.Email == "" || input.Password == "" {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Email and password are required"})
			return
		}

		// Hash password
		hashedPassword, err := hashPassword(input.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to process registration"})
			return
		}
		input.Password = hashedPassword

		// Save user to database
		if err := db.Create(&input).Error; err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Email already registered"})
			return
		}

		// Create response without password
		response := RegisterResponse{
			Message: "Registration successful",
			User:    input,
		}
		c.JSON(http.StatusCreated, response)
	})

	// Login route
	r.POST("/login", func(c *gin.Context) {
		var input User
		var user User

		// Log the request headers
		gin.DefaultWriter.Write([]byte("Request Headers: " + c.Request.Header.Get("Content-Type") + "\n"))

		// Try to bind the JSON directly
		if err := c.ShouldBindJSON(&input); err != nil {
			gin.DefaultWriter.Write([]byte("Bind Error: " + err.Error() + "\n"))
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid input format: " + err.Error()})
			return
		}

		// Basic validation
		if input.Email == "" || input.Password == "" {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Email and password are required"})
			return
		}

		// Find user by email
		if err := db.Where("email = ?", input.Email).First(&user).Error; err != nil {
			c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid credentials"})
			return
		}

		// Check password
		if !checkPassword(user.Password, input.Password) {
			c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid credentials"})
			return
		}

		// Create response without password
		response := LoginResponse{
			Message: "Login successful",
			User:    user,
		}
		c.JSON(http.StatusOK, response)
	})

	// Health check route
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Add new endpoint to get local IP
	r.GET("/local-ip", func(c *gin.Context) {
		ip, err := getLocalIP()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ip": ip})
	})

	// Start server on all network interfaces
	if err := r.Run("0.0.0.0:8080"); err != nil {
		panic("Failed to start server: " + err.Error())
	}
}
