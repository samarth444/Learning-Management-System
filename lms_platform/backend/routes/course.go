package routes

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	"lms-backend/models"
)

var courseCollection *mongo.Collection

func InitCourseRoutes(r *gin.Engine, db *mongo.Client) {
	courseCollection = db.Database("lms").Collection("courses")

	auth := r.Group("/courses")
	auth.Use(AuthMiddleware())

	auth.POST("", CreateCourse)       // instructor/admin
	auth.GET("", GetCourses)          // all users
	auth.PUT("/:id", UpdateCourse)    // instructor/admin
	auth.DELETE("/:id", DeleteCourse) // admin only
}

// CREATE
func CreateCourse(c *gin.Context) {
	var body struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims := c.MustGet("user").(jwt.MapClaims)
	userID, _ := primitive.ObjectIDFromHex(claims["id"].(string))
	role := claims["role"].(string)

	if role != "instructor" && role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "only instructors/admins can create courses"})
		return
	}

	course := models.Course{
		ID:          primitive.NewObjectID(),
		Title:       body.Title,
		Description: body.Description,
		Instructor:  userID,
		CreatedAt:   time.Now().Unix(),
	}

	_, err := courseCollection.InsertOne(context.TODO(), course)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create course"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "course created", "course": course})
}

// READ
func GetCourses(c *gin.Context) {
	cursor, err := courseCollection.Find(context.TODO(), bson.M{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot fetch courses"})
		return
	}
	defer cursor.Close(context.TODO())

	var courses []models.Course
	if err = cursor.All(context.TODO(), &courses); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error reading courses"})
		return
	}

	c.JSON(http.StatusOK, courses)
}

// UPDATE
func UpdateCourse(c *gin.Context) {
	id := c.Param("id")
	courseID, _ := primitive.ObjectIDFromHex(id)

	var body struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims := c.MustGet("user").(jwt.MapClaims)
	role := claims["role"].(string)

	if role != "instructor" && role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "only instructors/admins can update"})
		return
	}

	update := bson.M{"$set": bson.M{
		"title":       body.Title,
		"description": body.Description,
	}}

	_, err := courseCollection.UpdateOne(context.TODO(), bson.M{"_id": courseID}, update)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update course"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "course updated"})
}

// DELETE
func DeleteCourse(c *gin.Context) {
	id := c.Param("id")
	courseID, _ := primitive.ObjectIDFromHex(id)

	claims := c.MustGet("user").(jwt.MapClaims)
	role := claims["role"].(string)

	if role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "only admin can delete courses"})
		return
	}

	_, err := courseCollection.DeleteOne(context.TODO(), bson.M{"_id": courseID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete course"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "course deleted"})
}
