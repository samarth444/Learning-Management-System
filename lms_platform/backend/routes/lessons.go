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

var lessonCollection *mongo.Collection

func InitLessonRoutes(r *gin.Engine, db *mongo.Client) {
	lessonCollection = db.Database("lms").Collection("lessons")

	// ✅ Use :id instead of :courseId (to avoid conflict with course routes)
	auth := r.Group("/courses/:id/lessons")
	auth.Use(AuthMiddleware())

	// Lessons tied to a course
	auth.POST("", CreateLesson) // instructor/admin
	auth.GET("", GetLessons)    // enrolled students or instructor/admin

	// Independent lesson routes (edit/delete by lessonId)
	lesson := r.Group("/lessons")
	lesson.Use(AuthMiddleware())

	lesson.PUT("/:lessonId", UpdateLesson)    // instructor/admin
	lesson.DELETE("/:lessonId", DeleteLesson) // instructor/admin
}

// CREATE LESSON
func CreateLesson(c *gin.Context) {
	courseIDHex := c.Param("id") // ✅ changed from courseId → id
	courseID, err := primitive.ObjectIDFromHex(courseIDHex)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid courseId"})
		return
	}

	var body struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims := c.MustGet("user").(jwt.MapClaims)
	role := claims["role"].(string)

	if role != "instructor" && role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "only instructors/admins can add lessons"})
		return
	}

	lesson := models.Lesson{
		ID:        primitive.NewObjectID(),
		CourseID:  courseID,
		Title:     body.Title,
		Content:   body.Content,
		CreatedAt: time.Now().Unix(),
	}

	_, err = lessonCollection.InsertOne(context.TODO(), lesson)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create lesson"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "lesson created", "lesson": lesson})
}

// GET LESSONS IN COURSE
func GetLessons(c *gin.Context) {
	courseIDHex := c.Param("id") // ✅ changed from courseId → id
	courseID, err := primitive.ObjectIDFromHex(courseIDHex)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid courseId"})
		return
	}

	claims := c.MustGet("user").(jwt.MapClaims)
	userID, _ := primitive.ObjectIDFromHex(claims["id"].(string))
	role := claims["role"].(string)

	// If student → check enrollment
	if role == "student" {
		enrolled, err := isStudentEnrolled(userID, courseID)
		if err != nil || !enrolled {
			c.JSON(http.StatusForbidden, gin.H{"error": "not enrolled in this course"})
			return
		}
	}

	cursor, err := lessonCollection.Find(context.TODO(), bson.M{"courseId": courseID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot fetch lessons"})
		return
	}
	defer cursor.Close(context.TODO())

	var lessons []models.Lesson
	if err = cursor.All(context.TODO(), &lessons); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error reading lessons"})
		return
	}

	c.JSON(http.StatusOK, lessons)
}

// UPDATE LESSON
func UpdateLesson(c *gin.Context) {
	lessonID, _ := primitive.ObjectIDFromHex(c.Param("lessonId"))

	var body struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims := c.MustGet("user").(jwt.MapClaims)
	role := claims["role"].(string)

	if role != "instructor" && role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "only instructors/admins can update lessons"})
		return
	}

	update := bson.M{"$set": bson.M{
		"title":   body.Title,
		"content": body.Content,
	}}

	_, err := lessonCollection.UpdateOne(context.TODO(), bson.M{"_id": lessonID}, update)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update lesson"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "lesson updated"})
}

// DELETE LESSON
func DeleteLesson(c *gin.Context) {
	lessonID, _ := primitive.ObjectIDFromHex(c.Param("lessonId"))

	claims := c.MustGet("user").(jwt.MapClaims)
	role := claims["role"].(string)

	if role != "instructor" && role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "only instructors/admins can delete lessons"})
		return
	}

	_, err := lessonCollection.DeleteOne(context.TODO(), bson.M{"_id": lessonID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete lesson"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "lesson deleted"})
}

// 🔎 Helper: Check if student is enrolled
func isStudentEnrolled(studentID, courseID primitive.ObjectID) (bool, error) {
	ctx := context.TODO()
	count, err := enrollmentCollection.CountDocuments(ctx, bson.M{
		"studentId": studentID,
		"courseId":  courseID,
	})
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
