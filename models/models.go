package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type PublicUser struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type User struct {

	// ID       int    `json:"id"`
	gorm.Model
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Products struct {
	// gorm.Model
	ID             uint           `json:"id" gorm:"primaryKey"`
	Name           string         `json:"name"`
	Description    string         `json:"description"`
	Price          float64        `json:"price"`
	Rating         float64        `json:"rating"`
	Calories       int            `json:"calories"`
	Protein        int            `json:"protein"`
	ImageURL       string         `json:"image_url"`
	CategoryName   string         `json:"category_name"`
	Customizations datatypes.JSON `gorm:"type:json"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// {
//       name: "Classic Cheeseburger",
//       description: "Beef patty, cheese, lettuce, tomato",
//       image_url:
//         "https://static.vecteezy.com/system/resources/previews/044/844/600/large_2x/homemade-fresh-tasty-burger-with-meat-and-cheese-classic-cheese-burger-and-vegetable-ai-generated-free-png.png",
//       price: 25.99,
//       rating: 4.5,
//       calories: 550,
//       protein: 25,
//       category_name: "Burgers",
//       customizations: ["Extra Cheese", "Coke", "Fries", "Onions", "Bacon"],
//     },
