package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
	// "fmt"
	// "time"
)

// Todo struct using YAML tags
type Todo struct {
	ID     int    `yaml:"id" json:"id"`
	Task   string `yaml:"task" json:"task"`
	Status string `yaml:"status" json:"status"`
	Duedate string `yaml:"duedate" json:"duedate"`
}

func main() {
	r := gin.Default()

	// In-memory "Database"
	var todoList = []Todo{
		{ID: 1, Task: "Setup Gin Server", Status: "Done"},
		{ID: 2, Task: "Implement YAML Support", Status: "Done"},
		{ID: 3, Task: "Modify struct for custom fields", Status: "Done", Duedate:"18-02-2026"},
		{ID: 4, Task: "Create the github repository for the project ", Status: "To Do", Duedate:"18-02-2026"},
	}

	// GET route: Returns YAML
	r.GET("/todos", func(c *gin.Context) {
		c.YAML(http.StatusOK, todoList)
	})

	// POST route: Binds YAML from request body
	r.POST("/todos", func(c *gin.Context) {
		var newTodo Todo
		
		// Gin's BindYAML makes it easy to parse incoming YAML data
		if err := c.BindYAML(&newTodo); err != nil {
			c.YAML(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		todoList = append(todoList, newTodo)
		c.YAML(http.StatusCreated, newTodo)
	})

	r.Run(":8080")
}