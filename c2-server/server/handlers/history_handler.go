package handlers

import (
	"c2-server/db"
	"net/http"

	"github.com/gin-gonic/gin"
)

func AddHistoryHandler(c *gin.Context) {
	var history db.History
	if err := c.ShouldBindJSON(&history); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	_, err := db.DB.Exec("INSERT INTO history (task_id, name, result) VALUES (?, ?, ?)",
		history.TaskID, history.Name, history.Result)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add history"})
		return
	}

	c.JSON(http.StatusOK, history)
}

func GetHistoryHandler(c *gin.Context) {
	rows, err := db.DB.Query("SELECT task_id, name, result FROM history")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch history"})
		return
	}
	defer rows.Close()

	var historyEntries []db.History
	for rows.Next() {
		var history db.History
		if err := rows.Scan(&history.TaskID, &history.Name, &history.Result); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan history"})
			return
		}
		historyEntries = append(historyEntries, history)
	}

	c.JSON(http.StatusOK, historyEntries)
}
