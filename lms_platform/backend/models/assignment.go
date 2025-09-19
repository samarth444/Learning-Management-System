package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Assignment struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CourseID    primitive.ObjectID `bson:"courseId" json:"courseId"`
	Title       string             `bson:"title" json:"title"`
	Description string             `bson:"description" json:"description"`
	DueDate     int64              `bson:"dueDate" json:"dueDate"`
	CreatedAt   int64              `bson:"createdAt" json:"createdAt"`
}

type AssignmentSubmission struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	StudentID    primitive.ObjectID `bson:"studentId" json:"studentId"`
	AssignmentID primitive.ObjectID `bson:"assignmentId" json:"assignmentId"`
	Content      string             `bson:"content" json:"content"` // text answer or link
	SubmittedAt  int64              `bson:"submittedAt" json:"submittedAt"`
	Grade        *string            `bson:"grade,omitempty" json:"grade,omitempty"`
}
