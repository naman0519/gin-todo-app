package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Todo struct {
	gorm.Model
	Title       string `json:"title"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email"`
	Description string `json:"description"`
}

func main() {
	// PostgreSQL connection string
	dsn := "host=localhost user=postgres password=root dbname=todo_db port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect to database:", err)
	}

	// Auto migrate Todo table
	db.AutoMigrate(&Todo{})

	router := gin.Default()

	// Create a todo
	router.POST("/todos", func(c *gin.Context) {
		var todo Todo
		if err := c.ShouldBindJSON(&todo); err != nil {
			c.JSON(400, gin.H{"error": "Invalid JSON"})
			return
		}
		db.Create(&todo)
		c.JSON(200, todo)
	})

	// Get all todos
	router.GET("/todos", func(c *gin.Context) {
		var todos []Todo
		db.Find(&todos)
		c.JSON(200, todos)
	})

	// Get todo by ID
	router.GET("/todos/:id", func(c *gin.Context) {
		var todo Todo
		if err := db.First(&todo, c.Param("id")).Error; err != nil {
			c.JSON(404, gin.H{"error": "Todo not found"})
			return
		}
		c.JSON(200, todo)
	})

	// Update todo
	router.PUT("/todos/:id", func(c *gin.Context) {
		var todo Todo
		if err := db.First(&todo, c.Param("id")).Error; err != nil {
			c.JSON(404, gin.H{"error": "Todo not found"})
			return
		}
		var updatedTodo Todo
		if err := c.ShouldBindJSON(&updatedTodo); err != nil {
			c.JSON(400, gin.H{"error": "Invalid JSON"})
			return
		}
		todo.Title = updatedTodo.Title
		todo.Description = updatedTodo.Description
		db.Save(&todo)
		c.JSON(200, todo)
	})

	// Delete todo
	router.DELETE("/todos/:id", func(c *gin.Context) {
		var todo Todo
		if err := db.First(&todo, c.Param("id")).Error; err != nil {
			c.JSON(404, gin.H{"error": "Todo not found"})
			return
		}
		db.Delete(&todo)
		c.JSON(200, gin.H{"message": fmt.Sprintf("Todo with ID %s deleted", c.Param("id"))})
	})

	router.Run(":8080")
}
//In this Todo app, we've defined a Todo struct and created routes for creating, reading, updating, and deleting Todo items. The routes interact with the SQLite database to perform CRUD operations.
