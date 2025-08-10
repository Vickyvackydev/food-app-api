package handlers

import (
	"api/models"

	// "database/sql"

	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var jwtSecretKey = []byte("supersecretkey")

func RegisterUser(db *gorm.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		var req models.RegisterRequest

		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid input"})
		}

		// check if user already exists

		var existinguser models.User
		if err := db.Where("email = ?", req.Email).First(&existinguser).Error; err == nil {
			return c.JSON(http.StatusConflict, echo.Map{"error": "Email already exists"})
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

		if err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to hash password"})
		}
		user := models.User{
			Name:     req.Name,
			Email:    req.Email,
			Password: string(hash),
		}

		if err := db.Create(&user).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to create user"})
		}

		// err := db.QueryRow("INSERT INTO users (name, email, password) VALUES  ($1, $2, $3) RETURNING id, name, email", req.Name, req.Email, string(hash)).Scan(&user.ID, &user.Name, &user.Email)

		return c.JSON(http.StatusCreated, echo.Map{
			"data": map[string]string{
				"name":  user.Name,
				"email": user.Email,
			},
		})
	}

}

func Login(db *gorm.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		var req models.LoginRequest

		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid input"})
		}

		var user models.User

		// err := db.QueryRow("SELECT id, name, email, password FROM users WHERE email = $1", req.Email).Scan(&user.ID, &user.Name, &user.Email, &user.Password)
		// check if email matches existing one in database
		if err := db.Where("email = ?", req.Email).First(&user).Error; err != nil {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "Invalid credentials"})
		}

		// check if password matches existing one in database
		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "Invalid credentials"})
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": user.ID,
			"exp":     time.Now().Add(24 * time.Hour).Unix(), // 24 hours
		})

		tokenStr, _ := token.SignedString(jwtSecretKey)

		return c.JSON(http.StatusOK, echo.Map{
			"message": "Login successfully",
			"token":   tokenStr,
			"user": map[string]string{
				"name":  user.Name,
				"email": user.Email,
			},
		})

	}

}
