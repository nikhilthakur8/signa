package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type User struct {
	ID         primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	FirstName  string             `json:"firstName" bson:"firstName"`
	LastName   string             `json:"lastName" bson:"lastName"`
	Email      string             `json:"email" bson:"email"`
	Password   string             `json:"-" bson:"password"`
	OTP        string             `json:"-" bson:"otp"`
	OTPExp     primitive.DateTime `json:"-" bson:"otp_exp"`
	CreatedAt  primitive.DateTime `json:"createdAt" bson:"createdAt"`
	UpdatedAt  primitive.DateTime `json:"updatedAt" bson:"updatedAt"`
	IsVerified bool               `json:"isVerified" bson:"isVerified"`
}
