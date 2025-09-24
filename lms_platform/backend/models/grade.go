package models

import "go.mongodb.org/mongo-driver/bson/primitive"

// Common grade structure for assignments & quizzes
type Grade struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	StudentID    primitive.ObjectID `bson:"studentId" json:"studentId"`
	SubmissionID primitive.ObjectID `bson:"submissionId" json:"submissionId"`
	Score        int                `bson:"score" json:"score"`
	Feedback     string             `bson:"feedback" json:"feedback"`
	GradedAt     int64              `bson:"gradedAt" json:"gradedAt"`
	Type         string             `bson:"type" json:"type"` // "assignment" or "quiz"
}
