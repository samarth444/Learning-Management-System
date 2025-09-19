package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Enrollment struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	StudentID  primitive.ObjectID `bson:"studentId" json:"studentId"`
	CourseID   primitive.ObjectID `bson:"courseId" json:"courseId"`
	EnrolledAt int64              `bson:"enrolledAt" json:"enrolledAt"`
}
