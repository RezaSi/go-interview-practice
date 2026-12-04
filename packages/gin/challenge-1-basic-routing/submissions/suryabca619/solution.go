package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"errors"
	"net/mail"
	"strings"
)

// User represents a user in our system
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

// Response represents a standard API response
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
	Error   string      `json:"error,omitempty"`
	Code    int         `json:"code,omitempty"`
}

// In-memory storage
var users = []User{
	{ID: 1, Name: "John Doe", Email: "john@example.com", Age: 30},
	{ID: 2, Name: "Jane Smith", Email: "jane@example.com", Age: 25},
	{ID: 3, Name: "Bob Wilson", Email: "bob@example.com", Age: 35},
}
var nextID = 4

func main() {
	router := gin.Default()
	// GET /users - Get all users
	router.GET("/users", getAllUsers)
	// GET /users/:id - Get user by ID
	router.GET("/users/:id", getUserByID)
	// POST /users - Create new user
	router.POST("/users", createUser)
	// PUT /users/:id - Update user
	router.PUT("/users/:id", updateUser)
	// DELETE /users/:id - Delete user
	router.DELETE("/users/:id", deleteUser)
	// GET /users/search - Search users by name
	router.GET("/users/search", searchUsers)

	router.Run()
}

// TODO: Implement handler functions

// getAllUsers handles GET /users
func getAllUsers(c *gin.Context) {
	c.JSON(http.StatusOK, Response{Success: true, Data: users})
}

// getUserByID handles GET /users/:id
func getUserByID(c *gin.Context) {
	// TODO: Get user by ID
	// Handle invalid ID format
	// Return 404 if user not found
	id := c.Param("id")
	userID, err := strconv.Atoi(id)
	if err != nil {
	    c.JSON(400, Response{Success: false, Error: "Invalid Id"})
	    return
	}
	user, index := findUserByID(userID)
	if index == -1 {
	    c.JSON(404, Response{Success: false, Message: "User Not found"})
	    return
	}
	c.JSON(200, Response{Success: true, Data: user})
	
}

// createUser handles POST /users
func createUser(c *gin.Context) {
	// TODO: Parse JSON request body
	// Validate required fields
	// Add user to storage
	// Return created user
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
	    c.JSON(400, Response{Success: false, Error: err.Error()})
	    return
	}
	if err := validateUser(user); err != nil {
	    c.JSON(400, Response{Success: false, Error: err.Error()})
	    return
	}
	user.ID = nextID
	users = append(users, user)
	nextID++
	c.JSON(201, Response{Success: true, Data: user})
}

// updateUser handles PUT /users/:id
func updateUser(c *gin.Context) {
	// TODO: Get user ID from path
	// Parse JSON request body
	// Find and update user
	// Return updated user
	
	id := c.Param("id")
	userID, err := strconv.Atoi(id)
	if err != nil {
	    c.JSON(400, Response{Success: false, Error: "Invalid Id"})
	    return
	}
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
	    c.JSON(400, Response{Success: false, Error: err.Error()})
	    return
	}
	if err := validateUser(user); err != nil {
	    c.JSON(400, Response{Success: false, Error: err.Error()})
	    return
	}

	_, index := findUserByID(userID)
	if index == -1 {
	    c.JSON(404, Response{Success: false, Message: "User Not found"})
	    return
	}
	user.ID = userID
	users[index] = user
	
	c.JSON(200, Response{Success: true, Data: user})
}

// deleteUser handles DELETE /users/:id
func deleteUser(c *gin.Context) {
	// TODO: Get user ID from path
	// Find and remove user
	// Return success message
	id := c.Param("id")
	userID, err := strconv.Atoi(id)
	if err != nil {
	    c.JSON(400, Response{Success: false, Error: "Invalid Id"})
	    return
	}
	_, index := findUserByID(userID)
	if index == -1 {
	    c.JSON(404, Response{Success: false, Message: "User Not found"})
	    return
	}
	users = append(users[:index], users[index+1:]...)
	c.JSON(200, Response{Success: true, Message: "User deleted"})
}

// searchUsers handles GET /users/search?name=value
func searchUsers(c *gin.Context) {
	// TODO: Get name query parameter
	// Filter users by name (case-insensitive)
	// Return matching users
	name := c.DefaultQuery("name", "")
	if name == "" {
	    c.JSON(400, Response{Success: false, Message: "name query is required"})
	    return
	}
	query := strings.ToLower(name)
	matchedUsers := make([]User, 0)
	for _, user := range users {
	    if strings.Contains(strings.ToLower(user.Name), query) {
	        matchedUsers = append(matchedUsers, user)
	    }
	}
	c.JSON(200, Response{Success: true, Data: matchedUsers})
}

// Helper function to find user by ID
func findUserByID(id int) (*User, int) {
	// TODO: Implement user lookup
	// Return user pointer and index, or nil and -1 if not found
	for i, user := range users {
	    if user.ID == id {
	        
	        return &user, i
	    }
	}
	return nil, -1
}

// Helper function to validate user data
func validateUser(user User) error {
	// TODO: Implement validation
	// Check required fields: Name, Email
	// Validate email format (basic check)
	if user.Email == "" || user.Name == "" {
	    return errors.New("Missing required fields")
	}
	
	if _, err := mail.ParseAddress(user.Email); err != nil {
	   return errors.New("Invalid Email format")
	}
	return nil
}
