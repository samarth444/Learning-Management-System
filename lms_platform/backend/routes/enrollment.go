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

var enrollmentCollection *mongo.Collection

//var courseCollection *mongo.Collection // ✅ needed for populating course details

func InitEnrollmentRoutes(r *gin.Engine, db *mongo.Client) {
	enrollmentCollection = db.Database("lms").Collection("enrollments")
	courseCollection = db.Database("lms").Collection("courses")

	auth := r.Group("/")
	auth.Use(AuthMiddleware())

	// student enrolls in a course
	auth.POST("/courses/:id/enroll", EnrollInCourse)

	// student unenrolls from a course
	auth.DELETE("/courses/:id/unenroll", UnenrollCourse)

	// get all courses for a student
	auth.GET("/students/:id/courses", GetStudentCourses)
}

// POST /courses/:id/enroll
func EnrollInCourse(c *gin.Context) {
	claims := c.MustGet("user").(jwt.MapClaims)
	role := claims["role"].(string)
	studentIDHex := claims["id"].(string)

	if role != "student" {
		c.JSON(http.StatusForbidden, gin.H{"error": "only students can enroll"})
		return
	}

	studentID, _ := primitive.ObjectIDFromHex(studentIDHex)
	courseIDHex := c.Param("id")
	courseID, _ := primitive.ObjectIDFromHex(courseIDHex)

	// ✅ check if already enrolled
	count, _ := enrollmentCollection.CountDocuments(context.TODO(), bson.M{
		"studentId": studentID,
		"courseId":  courseID,
	})
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "already enrolled"})
		return
	}

	enrollment := models.Enrollment{
		ID:         primitive.NewObjectID(),
		StudentID:  studentID,
		CourseID:   courseID,
		EnrolledAt: time.Now().Unix(),
	}

	_, err := enrollmentCollection.InsertOne(context.TODO(), enrollment)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to enroll"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "enrolled successfully", "enrollment": enrollment})
}

// DELETE /courses/:id/unenroll
func UnenrollCourse(c *gin.Context) {
	claims := c.MustGet("user").(jwt.MapClaims)
	role := claims["role"].(string)
	studentIDHex := claims["id"].(string)

	if role != "student" {
		c.JSON(http.StatusForbidden, gin.H{"error": "only students can unenroll"})
		return
	}

	studentID, _ := primitive.ObjectIDFromHex(studentIDHex)
	courseIDHex := c.Param("id")
	courseID, _ := primitive.ObjectIDFromHex(courseIDHex)

	// delete enrollment
	res, err := enrollmentCollection.DeleteOne(context.TODO(), bson.M{
		"studentId": studentID,
		"courseId":  courseID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to unenroll"})
		return
	}
	if res.DeletedCount == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "not enrolled in this course"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "unenrolled successfully"})
}

// GET /students/:id/courses
func GetStudentCourses(c *gin.Context) {
	studentIDHex := c.Param("id")
	studentID, _ := primitive.ObjectIDFromHex(studentIDHex)

	cursor, err := enrollmentCollection.Find(context.TODO(), bson.M{"studentId": studentID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch enrollments"})
		return
	}
	defer cursor.Close(context.TODO())

	var enrollments []models.Enrollment
	if err := cursor.All(context.TODO(), &enrollments); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to decode enrollments"})
		return
	}

	// ✅ populate course details
	var result []gin.H
	for _, e := range enrollments {
		var course models.Course
		err := courseCollection.FindOne(context.TODO(), bson.M{"_id": e.CourseID}).Decode(&course)
		if err != nil {
			continue // skip if course not found
		}

		result = append(result, gin.H{
			"courseId":    course.ID.Hex(),
			"title":       course.Title,
			"description": course.Description,
			"instructor":  course.Instructor.Hex(),
			"enrolledAt":  e.EnrolledAt,
		})
	}

	c.JSON(http.StatusOK, result)
}
