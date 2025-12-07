package main

import (
	"log"
	"net/http"
	"os"
	"task-manager/config"
	"task-manager/handlers"
	"task-manager/middleware"
	"task-manager/models"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize database
	db := config.InitDB()

	// Create router
	router := gin.Default()

	// CORS middleware
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Initialize handlers
	authHandler := &handlers.AuthHandler{DB: db}
	taskHandler := &handlers.TaskHandler{DB: db}
	authMiddleware := middleware.AuthMiddleware(db)

	// ============ PUBLIC ROUTES ============

	// Auth routes (no authentication needed)
	router.POST("/api/auth/register", authHandler.Register)
	router.POST("/api/auth/login", authHandler.Login)

	// ============ PROTECTED ROUTES (User) ============

	// Get current user info
	router.GET("/api/auth/me", authMiddleware, authHandler.GetMe)

	// Task routes (protected - only authenticated users)
	router.POST("/api/tasks", authMiddleware, taskHandler.CreateTask)
	router.GET("/api/tasks", authMiddleware, taskHandler.GetAllTasks)
	router.GET("/api/tasks/:id", authMiddleware, taskHandler.GetTaskByID)
	router.PUT("/api/tasks/:id", authMiddleware, taskHandler.UpdateTask)
	router.DELETE("/api/tasks/:id", authMiddleware, taskHandler.DeleteTask)

	// ============ ADMIN ROUTES ============

	// Endpoint untuk set admin pertama kali (sebelum ada admin)
	router.POST("/api/admin/first-setup/:userId", func(c *gin.Context) {
		// Cek apakah sudah ada admin
		var adminCount int64
		db.Where("role = ?", "admin").Model(&models.User{}).Count(&adminCount)

		if adminCount > 0 {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admin already exists"})
			return
		}

		userID := c.Param("userId")
		if err := db.Model(&models.User{}).Where("id = ?", userID).Update("role", "admin").Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to set admin"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "First admin created successfully"})
	})

	// Endpoint untuk promote user jadi admin (hanya admin yang bisa)
	router.POST("/api/admin/promote/:userId", authMiddleware, func(c *gin.Context) {
		user, _ := c.Get("user")
		userData := user.(models.User)

		// Hanya admin yang bisa promote
		if userData.Role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
			return
		}

		userID := c.Param("userId")
		if err := db.Model(&models.User{}).Where("id = ?", userID).Update("role", "admin").Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to promote user"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "User promoted to admin"})
	})

	// Endpoint untuk lihat semua users (admin only)
	router.GET("/api/admin/users", authMiddleware, func(c *gin.Context) {
		user, _ := c.Get("user")
		userData := user.(models.User)

		if userData.Role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
			return
		}

		var users []models.User
		db.Find(&users)
		c.JSON(http.StatusOK, users)
	})

	// Endpoint untuk lihat semua tasks (admin only)
	router.GET("/api/admin/tasks", authMiddleware, func(c *gin.Context) {
		user, _ := c.Get("user")
		userData := user.(models.User)

		if userData.Role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
			return
		}

		var tasks []models.Task
		db.Find(&tasks)
		c.JSON(http.StatusOK, tasks)
	})

	// Endpoint untuk delete task sebagai admin
	router.DELETE("/api/admin/tasks/:id", authMiddleware, func(c *gin.Context) {
		user, _ := c.Get("user")
		userData := user.(models.User)

		if userData.Role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
			return
		}

		taskID := c.Param("id")
		if err := db.Delete(&models.Task{}, taskID).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete task"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on port %s", port)
	router.Run(":" + port)
}
