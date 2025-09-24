package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"lms-backend/routes"
)

var client *mongo.Client

// Initialize MongoDB connection
func initMongo() *mongo.Client {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		log.Fatal("❌ MongoDB connection failed: ", err)
	}

	// Check connection
	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("❌ Could not ping MongoDB: ", err)
	}

	fmt.Println("✅ Connected to MongoDB")
	return client
}

func main() {
	// Connect to MongoDB
	client = initMongo()
	db := client.Database("lms") // single DB instance used everywhere

	//kafka.InitKafka("localhost:9092") // broker address (inside Docker)

	// Initialize Gin router
	r := gin.Default()

	// Routes
	routes.InitAuthRoutes(r, client) // auth needs client to manage users

	// Feature modules (use db directly)
	routes.InitCourseRoutes(r, client)
	routes.InitEnrollmentRoutes(r, db)
	routes.InitLessonRoutes(r, db)
	routes.InitQuizRoutes(r, db)
	routes.InitAssignmentRoutes(r, db)
	routes.InitGradeRoutes(r, db) // ✅ add grades route here

	// Protected test route
	r.GET("/protected", routes.AuthMiddleware(), func(c *gin.Context) {
		c.JSON(200, gin.H{"msg": "✅ You are authorized to access this route"})
	})

	// Example role-based protected routes
	adminGroup := r.Group("/admin")
	adminGroup.Use(routes.AuthMiddleware(), routes.RoleMiddleware("admin"))
	{
		adminGroup.GET("/dashboard", func(c *gin.Context) {
			c.JSON(200, gin.H{"msg": "Welcome Admin 👑"})
		})
	}

	instructorGroup := r.Group("/instructor")
	instructorGroup.Use(routes.AuthMiddleware(), routes.RoleMiddleware("instructor"))
	{
		instructorGroup.GET("/dashboard", func(c *gin.Context) {
			c.JSON(200, gin.H{"msg": "Welcome Instructor 📘"})
		})
	}

	studentGroup := r.Group("/student")
	studentGroup.Use(routes.AuthMiddleware(), routes.RoleMiddleware("student"))
	{
		studentGroup.GET("/dashboard", func(c *gin.Context) {
			c.JSON(200, gin.H{"msg": "Welcome Student 🎓"})
		})
	}

	// Start server
	fmt.Println("🚀 Server running on http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("❌ Server failed to start: ", err)
	}
}
