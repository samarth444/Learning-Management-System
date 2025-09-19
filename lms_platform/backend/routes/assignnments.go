package routes

import (
	"context"
	"net/http"
	"time"

	"lms-backend/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var assignmentCollection *mongo.Collection
var assignmentSubmissionCollection *mongo.Collection

func InitAssignmentRoutes(r *gin.Engine, db *mongo.Database) {
	assignmentCollection = db.Collection("assignments")
	assignmentSubmissionCollection = db.Collection("assignment_submissions")

	// 🔑 use :id instead of :courseId to avoid Gin conflicts
	r.POST("/courses/:id/assignments", CreateAssignment)
	r.GET("/courses/:id/assignments", GetAssignments)
	r.POST("/assignments/:id/submit", SubmitAssignment)
	r.GET("/assignments/:id/submissions", GetAssignmentSubmissions)
}

// Instructor creates assignment
func CreateAssignment(c *gin.Context) {
	courseId := c.Param("id")
	courseObjID, err := primitive.ObjectIDFromHex(courseId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid course ID"})
		return
	}

	var assignment models.Assignment
	if err := c.ShouldBindJSON(&assignment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	assignment.CourseID = courseObjID
	assignment.CreatedAt = time.Now().Unix()

	res, err := assignmentCollection.InsertOne(context.TODO(), assignment)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	assignment.ID = res.InsertedID.(primitive.ObjectID)
	c.JSON(http.StatusCreated, gin.H{"message": "assignment created", "assignment": assignment})
}

// Fetch assignments for course
func GetAssignments(c *gin.Context) {
	courseId := c.Param("id")
	courseObjID, err := primitive.ObjectIDFromHex(courseId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid course ID"})
		return
	}

	cur, err := assignmentCollection.Find(context.TODO(), bson.M{"courseId": courseObjID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer cur.Close(context.TODO())

	var assignments []models.Assignment
	if err := cur.All(context.TODO(), &assignments); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, assignments)
}

// Student submits assignment
func SubmitAssignment(c *gin.Context) {
	assignmentId := c.Param("id")
	assignmentObjID, err := primitive.ObjectIDFromHex(assignmentId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid assignment ID"})
		return
	}

	var submission models.AssignmentSubmission
	if err := c.ShouldBindJSON(&submission); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	submission.AssignmentID = assignmentObjID
	submission.SubmittedAt = time.Now().Unix()

	res, err := assignmentSubmissionCollection.InsertOne(context.TODO(), submission)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	submission.ID = res.InsertedID.(primitive.ObjectID)
	c.JSON(http.StatusCreated, gin.H{"message": "assignment submitted", "submission": submission})
}

// Instructor views submissions
func GetAssignmentSubmissions(c *gin.Context) {
	assignmentId := c.Param("id")
	assignmentObjID, err := primitive.ObjectIDFromHex(assignmentId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid assignment ID"})
		return
	}

	cur, err := assignmentSubmissionCollection.Find(context.TODO(), bson.M{"assignmentId": assignmentObjID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer cur.Close(context.TODO())

	var submissions []models.AssignmentSubmission
	if err := cur.All(context.TODO(), &submissions); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, submissions)
}
