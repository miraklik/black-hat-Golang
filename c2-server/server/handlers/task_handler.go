package handlers

import (
	"c2-server/db"
	"math/rand"
	"net/http"

	"github.com/gin-gonic/gin"
)

func generateRandomID() int {
	for {
		id := rand.Intn(1000000000000)
		var exists bool
		err := db.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM tasks WHERE id = ?)", id).Scan(&exists)
		if err != nil && !exists {
			return id
		}
	}
}

func AddTaskHandler(c *gin.Context) {
	var task db.Task
	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	task.ID = generateRandomID()
	_, err := db.DB.Exec("INSERT INTO tasks (id, name) VALUES (?, ?)", task.ID, task.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add task"})
		return
	}

	c.JSON(http.StatusOK, task)
}

func GetTasksHandler(c *gin.Context) {
	rows, err := db.DB.Query("SELECT id, name FROM tasks")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch tasks"})
		return
	}
	defer rows.Close()

	var tasks []db.Task
	for rows.Next() {
		var task db.Task
		if err := rows.Scan(&task.ID, &task.Name); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan task"})
			return
		}
		tasks = append(tasks, task)
	}

	c.JSON(http.StatusOK, tasks)
}

func DeleteTaskHandler(c *gin.Context) {
	id := c.Param("id")
	_, err := db.DB.Exec("DELETE FROM tasks WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete task"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task deleted"})
}
