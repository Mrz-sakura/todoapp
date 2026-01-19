package handlers

import (
	"net/http"
	"strconv"

	"kanban-backend/config"
	"kanban-backend/models"

	"github.com/gin-gonic/gin"
)

// GetTasks returns all tasks grouped by status
func GetTasks(c *gin.Context) {
	var tasks []models.Task
	if err := config.DB.Order("\"order\" asc, id asc").Find(&tasks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Group tasks by status
	result := models.TasksByStatus{
		Todo:  []models.Task{},
		Doing: []models.Task{},
		Done:  []models.Task{},
	}

	for _, task := range tasks {
		switch task.Status {
		case models.StatusTodo:
			result.Todo = append(result.Todo, task)
		case models.StatusDoing:
			result.Doing = append(result.Doing, task)
		case models.StatusDone:
			result.Done = append(result.Done, task)
		}
	}

	c.JSON(http.StatusOK, result)
}

// CreateTask creates a new task
func CreateTask(c *gin.Context) {
	var input struct {
		Title       string `json:"title" binding:"required"`
		Description string `json:"description"`
		Status      string `json:"status"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	status := models.StatusTodo
	if input.Status != "" {
		status = models.TaskStatus(input.Status)
	}

	// Get max order for the status
	var maxOrder int
	config.DB.Model(&models.Task{}).Where("status = ?", status).Select("COALESCE(MAX(\"order\"), 0)").Scan(&maxOrder)

	task := models.Task{
		Title:       input.Title,
		Description: input.Description,
		Status:      status,
		Order:       maxOrder + 1,
	}

	if err := config.DB.Create(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, task)
}

// UpdateTask updates an existing task
func UpdateTask(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		return
	}

	var task models.Task
	if err := config.DB.First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	var input struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
		Status      *string `json:"status"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.Title != nil {
		task.Title = *input.Title
	}
	if input.Description != nil {
		task.Description = *input.Description
	}
	if input.Status != nil {
		task.Status = models.TaskStatus(*input.Status)
	}

	if err := config.DB.Save(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, task)
}

// DeleteTask deletes a task
func DeleteTask(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		return
	}

	if err := config.DB.Delete(&models.Task{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
}

// MoveTask moves a task to a different status/column
func MoveTask(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		return
	}

	var task models.Task
	if err := config.DB.First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	var input struct {
		Status string `json:"status" binding:"required"`
		Order  int    `json:"order"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task.Status = models.TaskStatus(input.Status)
	task.Order = input.Order

	if err := config.DB.Save(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, task)
}

// ReorderTasks updates the order of multiple tasks
func ReorderTasks(c *gin.Context) {
	var input struct {
		Tasks []struct {
			ID     uint   `json:"id"`
			Status string `json:"status"`
			Order  int    `json:"order"`
		} `json:"tasks"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx := config.DB.Begin()
	for _, t := range input.Tasks {
		if err := tx.Model(&models.Task{}).Where("id = ?", t.ID).Updates(map[string]interface{}{
			"status":    t.Status,
			"\"order\"": t.Order,
		}).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}
	tx.Commit()

	c.JSON(http.StatusOK, gin.H{"message": "Tasks reordered successfully"})
}
