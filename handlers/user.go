package handlers

import (
	"api/models"
	"net/http"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func GetUsers(db *gorm.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		// rows, err := db.Query("SELECT id, name, email FROM users")

		var users []models.User

		if err := db.Find(&users).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to retrieve users"})
		}

		// convert to public format
		publicUsers := make([]models.PublicUser, len(users))

		for i, u := range users {
			publicUsers[i] = models.PublicUser{
				ID:    int(u.ID),
				Name:  u.Name,
				Email: u.Email,
			}

		}
		return c.JSON(http.StatusOK, publicUsers)
	}

}

func GetUserById(db *gorm.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := c.Param("id")

		var user models.User
		if err := db.First(&user, id).Error; err != nil {
			return c.JSON(http.StatusNotFound, echo.Map{"error": "User not found"})
		}

		return c.JSON(http.StatusOK, echo.Map{"id": user.ID, "name": user.Name, "email": user.Email})
	}

}
