package routes

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	"lms-backend/models"
)

var userCollection *mongo.Collection
var jwtKey = []byte("supersecretkey") // TODO: load from .env

func InitAuthRoutes(r *gin.Engine, db *mongo.Client) {
	userCollection = db.Database("lms").Collection("users")

	r.POST("/auth/register", Register)
	r.POST("/auth/login", Login)

	// ✅ Protected routes
	authGroup := r.Group("/auth")
	authGroup.Use(AuthMiddleware())
	{
		authGroup.GET("/profile", GetProfile)
		authGroup.PUT("/profile", UpdateProfile)
	}
}

// REGISTER
func Register(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// check if email already exists
	count, _ := userCollection.CountDocuments(context.TODO(), bson.M{"email": user.Email})
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email already registered"})
		return
	}

	user.ID = primitive.NewObjectID()
	user.CreatedAt = time.Now().Unix()

	// ✅ store plain text password directly (NOT recommended for production)
	_, err := userCollection.InsertOne(context.TODO(), user)
	if err != nil {
		log.Println("Insert error:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot register"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "registered successfully"})
}

// LOGIN
func Login(c *gin.Context) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}

	var user models.User
	err := userCollection.FindOne(context.TODO(), bson.M{"email": body.Email}).Decode(&user)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
		return
	}

	// ✅ plain-text password check
	if user.Password != body.Password {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid password"})
		return
	}

	// generate JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":    user.ID.Hex(),
		"email": user.Email,
		"role":  user.Role,
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
	})

	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": tokenString})
}

// ✅ Get Profile
func GetProfile(c *gin.Context) {
	claims, _ := c.Get("user")
	userClaims := claims.(jwt.MapClaims)

	userID, _ := primitive.ObjectIDFromHex(userClaims["id"].(string))

	var user models.User
	err := userCollection.FindOne(context.TODO(), bson.M{"_id": userID}).Decode(&user)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// ✅ Update Profile
func UpdateProfile(c *gin.Context) {
	claims, _ := c.Get("user")
	userClaims := claims.(jwt.MapClaims)

	userID, _ := primitive.ObjectIDFromHex(userClaims["id"].(string))

	var updateData struct {
		Name      string `json:"name"`
		Email     string `json:"email"`
		AvatarURL string `json:"avatarUrl"`
		Password  string `json:"password"`
	}
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	update := bson.M{}
	if updateData.Name != "" {
		update["name"] = updateData.Name
	}
	if updateData.Email != "" {
		update["email"] = updateData.Email
	}
	if updateData.AvatarURL != "" {
		update["avatarUrl"] = updateData.AvatarURL
	}
	if updateData.Password != "" {
		update["password"] = updateData.Password // ✅ store plain text
	}

	_, err := userCollection.UpdateOne(context.TODO(),
		bson.M{"_id": userID},
		bson.M{"$set": update},
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "update failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "profile updated successfully"})
}
