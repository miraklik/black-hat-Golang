package main

import (
	"c2-server/db"
	"c2-server/handlers"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()
	defer db.DB.Close()
	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, DELETE, PUT")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	})

	r.POST("/tasks", handlers.AddTaskHandler)
	r.GET("/tasks", handlers.GetTasksHandler)
	r.DELETE("/tasks/:id", handlers.DeleteTaskHandler)

	r.POST("/history", handlers.AddHistoryHandler)
	r.GET("/history", handlers.GetHistoryHandler)

	if err := r.Run(":8080"); err != nil {
		panic(err)
	}
}
