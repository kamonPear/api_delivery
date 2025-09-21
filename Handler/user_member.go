package Handler

import (
	"net/http"
	"tracksure/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// RegisterHandler รับคำขอสมัครสมาชิก
func RegisterHandler(c *gin.Context, db *gorm.DB) {
	var json models.User
	if err := c.ShouldBindJSON(&json); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	encryptedPassword, err := bcrypt.GenerateFromPassword([]byte(json.Password), 10)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to encrypt password"})
		return
	}
	sql := "INSERT INTO users (name, password, phone_number, profile_image, gps_location) VALUES (?, ?, ?, ?, ?)"
	result := db.Exec(sql,
		json.Name,
		string(encryptedPassword),
		json.PhoneNumber,
		json.ProfileImage,
		json.GpsLocation,
	)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "User successfully created",
	})
}

// LoginHandler รับคำขอล็อกอิน
func LoginHandler(c *gin.Context, db *gorm.DB) {
	var input struct {
		PhoneNumber string `json:"phone_number" binding:"required"`
		Password    string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
		return
	}

	var user models.User
	sql := "SELECT * FROM users WHERE phone_number = ?"

	if err := db.Raw(sql, input.PhoneNumber).Scan(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "Invalid phone number or password"})
		return
	}

	// ตรวจรหัสผ่าน
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "Invalid phone number or password"})
		return
	}

	// ส่งกลับ
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Login successful",
		"user": gin.H{
			"user_id":       user.UserID,
			"name":          user.Name,
			"phone_number":  user.PhoneNumber,
			"profile_image": user.ProfileImage,
			"gps_location":  user.GpsLocation,
		},
	})
}
