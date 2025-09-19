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

var quizCollection *mongo.Collection
var quizSubmissionCollection *mongo.Collection

func InitQuizRoutes(r *gin.Engine, db *mongo.Database) {
	quizCollection = db.Collection("quizzes")
	quizSubmissionCollection = db.Collection("quiz_submissions")

	r.POST("/lessons/:lessonId/quizzes", CreateQuiz)
	r.GET("/lessons/:lessonId/quizzes", GetQuizzes)
	r.POST("/quizzes/:id/submit", SubmitQuiz)
	r.GET("/quizzes/:id/results", GetQuizResults)
}

// Instructor creates quiz
func CreateQuiz(c *gin.Context) {
	lessonId := c.Param("lessonId")
	lessonObjID, _ := primitive.ObjectIDFromHex(lessonId)

	var quiz models.Quiz
	if err := c.ShouldBindJSON(&quiz); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	quiz.LessonID = lessonObjID
	quiz.CreatedAt = time.Now().Unix()

	res, err := quizCollection.InsertOne(context.TODO(), quiz)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, res)
}

// Fetch quizzes for a lesson
func GetQuizzes(c *gin.Context) {
	lessonId := c.Param("lessonId")
	lessonObjID, _ := primitive.ObjectIDFromHex(lessonId)

	cur, err := quizCollection.Find(context.TODO(), bson.M{"lessonId": lessonObjID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer cur.Close(context.TODO())

	var quizzes []models.Quiz
	if err := cur.All(context.TODO(), &quizzes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, quizzes)
}

// Student submits quiz
func SubmitQuiz(c *gin.Context) {
	quizId := c.Param("id")
	quizObjID, _ := primitive.ObjectIDFromHex(quizId)

	var submission models.QuizSubmission
	if err := c.ShouldBindJSON(&submission); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Fetch quiz
	var quiz models.Quiz
	if err := quizCollection.FindOne(context.TODO(), bson.M{"_id": quizObjID}).Decode(&quiz); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Quiz not found"})
		return
	}

	submission.QuizID = quizObjID
	submission.Correct = (submission.Selected == quiz.Answer)
	submission.Submitted = time.Now().Unix()

	_, err := quizSubmissionCollection.InsertOne(context.TODO(), submission)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, submission)
}

// Student sees result
func GetQuizResults(c *gin.Context) {
	quizId := c.Param("id")
	quizObjID, _ := primitive.ObjectIDFromHex(quizId)

	cur, err := quizSubmissionCollection.Find(context.TODO(), bson.M{"quizId": quizObjID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer cur.Close(context.TODO())

	var results []models.QuizSubmission
	if err := cur.All(context.TODO(), &results); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, results)
}
