package routes

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	"lms-backend/models"
)

type GradeHandler struct {
	gradeColl *mongo.Collection
}

func InitGradeRoutes(r *gin.Engine, db *mongo.Database) {
	handler := &GradeHandler{
		gradeColl: db.Collection("grades"),
	}

	// Instructor grades a submission
	r.POST("/submissions/:id/grade", handler.GradeSubmission)

	// Student views their grades
	r.GET("/students/:id/grades", handler.GetStudentGrades)
}

// GradeSubmission – instructor gives grade to quiz or assignment
func (h *GradeHandler) GradeSubmission(c *gin.Context) {
	submissionID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid submission ID"})
		return
	}

	var req struct {
		StudentID string `json:"studentId"`
		Score     int    `json:"score"`
		Feedback  string `json:"feedback"`
		Type      string `json:"type"` // "assignment" or "quiz"
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	studentObjID, err := primitive.ObjectIDFromHex(req.StudentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid student ID"})
		return
	}

	grade := models.Grade{
		ID:           primitive.NewObjectID(),
		StudentID:    studentObjID,
		SubmissionID: submissionID,
		Score:        req.Score,
		Feedback:     req.Feedback,
		GradedAt:     time.Now().Unix(),
		Type:         req.Type,
	}

	_, err = h.gradeColl.InsertOne(context.TODO(), grade)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save grade"})
		return
	}

	c.JSON(http.StatusOK, grade)
}

// GetStudentGrades – student fetches all grades + feedback
func (h *GradeHandler) GetStudentGrades(c *gin.Context) {
	studentID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid student ID"})
		return
	}

	cursor, err := h.gradeColl.Find(context.TODO(), bson.M{"studentId": studentID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch grades"})
		return
	}
	defer cursor.Close(context.TODO())

	var grades []models.Grade
	if err := cursor.All(context.TODO(), &grades); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse grades"})
		return
	}

	c.JSON(http.StatusOK, grades)
}
