package handlers

import (
	"api/models"
	"net/http"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func GetProducts(db *gorm.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		var products []models.Products
		if err := db.Find(&products).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to retrieve products"})
		}

		return c.JSON(http.StatusOK, products)
	}

}

func GetProduct(db *gorm.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := c.Param("id")

		var product models.Products
		if err := db.First(&product, id).Error; err != nil {
			return c.JSON(http.StatusNotFound, echo.Map{"error": "Product not found"})
		}

		return c.JSON(http.StatusOK, product)
	}

}
