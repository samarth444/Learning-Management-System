package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Quiz struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	LessonID  primitive.ObjectID `bson:"lessonId" json:"lessonId"`
	Question  string             `bson:"question" json:"question"`
	Options   []string           `bson:"options" json:"options"`
	Answer    int                `bson:"answer" json:"answer"` // index of correct option
	CreatedAt int64              `bson:"createdAt" json:"createdAt"`
}

type QuizSubmission struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	StudentID primitive.ObjectID `bson:"studentId" json:"studentId"`
	QuizID    primitive.ObjectID `bson:"quizId" json:"quizId"`
	Selected  int                `bson:"selected" json:"selected"`
	Correct   bool               `bson:"correct" json:"correct"`
	Submitted int64              `bson:"submitted" json:"submitted"`
}
