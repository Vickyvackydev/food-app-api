package db

import (
	"api/models"
	// "database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/datatypes"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDb() {
	dbConnUrl := os.Getenv("DATABASE_URL")
	maxRetries := 30
	retryDelay := 2 * time.Second

	for i := 0; i < maxRetries; i++ {
		fmt.Printf("Attempting to connect to database... (attempt %d/%d)\n", i+1, maxRetries)
		
		db, err := gorm.Open(postgres.Open(dbConnUrl), &gorm.Config{})
		
		if err == nil {
			// Test the connection
			sqlDB, err := db.DB()
			if err == nil {
				err = sqlDB.Ping()
				if err == nil {
					DB = db
					fmt.Println("✅ Database connected successfully")
					
					// Run migrations and seed data
					db.AutoMigrate(&models.User{})
					db.AutoMigrate(&models.Products{})
					SeedProducts()
					return
				}
			}
		}
		
		fmt.Printf("Failed to connect to database: %v\n", err)
		
		if i < maxRetries-1 {
			fmt.Printf("Retrying in %v...\n", retryDelay)
			time.Sleep(retryDelay)
		}
	}
	
	log.Fatal("Failed to connect to database after all retries")
}

func SeedProducts() {
	demoProducts := []models.Products{
		{Name: "Classic Cheeseburger",
			Description:  "Beef patty, cheese, lettuce, tomato",
			ImageURL:     "https://static.vecteezy.com/system/resources/previews/044/844/600/large_2x/homemade-fresh-tasty-burger-with-meat-and-cheese-classic-cheese-burger-and-vegetable-ai-generated-free-png.png",
			Price:        25.99,
			Rating:       4.5,
			Calories:     550,
			Protein:      25,
			CategoryName: "Burgers",

			Customizations: datatypes.JSON([]byte(`["Extra Cheese", "Coke", "Fries", "Onions", "Bacon"]`)),
		},
		{
			Name:         "Pepperoni Pizza",
			Description:  "Loaded with cheese and pepperoni slices",
			ImageURL:     "https://static.vecteezy.com/system/resources/previews/023/742/417/large_2x/pepperoni-pizza-isolated-illustration-ai-generative-free-png.png",
			Price:        30.99,
			Rating:       4.7,
			Calories:     700,
			Protein:      30,
			CategoryName: "Pizzas",

			Customizations: datatypes.JSON([]byte(`["Extra Cheese", "Jalapeños", "Garlic Bread", "Coke", "Olives"]`)),
		},
		{
			Name:         "Bean Burrito",
			Description:  "Stuffed with beans, rice, salsa",
			ImageURL:     "https://static.vecteezy.com/system/resources/previews/055/133/581/large_2x/deliciously-grilled-burritos-filled-with-beans-corn-and-fresh-vegetables-served-with-lime-wedge-and-cilantro-isolated-on-transparent-background-free-png.png",
			Price:        20.99,
			Rating:       4.2,
			Calories:     480,
			Protein:      18,
			CategoryName: "Burritos",

			Customizations: datatypes.JSON([]byte(`["Jalapeños", "Iced Tea", "Fries", "Salad"]`)),
		},
		{
			Name:         "BBQ Bacon Burger",
			Description:  "Smoky BBQ sauce, crispy bacon, cheddar",
			ImageURL:     "https://static.vecteezy.com/system/resources/previews/060/236/245/large_2x/a-large-hamburger-with-cheese-onions-and-lettuce-free-png.png",
			Price:        27.5,
			Rating:       4.8,
			Calories:     650,
			Protein:      29,
			CategoryName: "Burgers",

			Customizations: datatypes.JSON([]byte(`["Onions", "Fries", "Coke", "Bacon", "Avocado"]`)),
		},
		{
			Name:         "Chicken Caesar Wrap",
			Description:  "Grilled chicken, lettuce, Caesar dressing",
			ImageURL:     "https://static.vecteezy.com/system/resources/previews/048/930/603/large_2x/caesar-wrap-grilled-chicken-isolated-on-transparent-background-free-png.png",
			Price:        21.5,
			Rating:       4.4,
			Calories:     490,
			Protein:      28,
			CategoryName: "Wraps",

			Customizations: datatypes.JSON([]byte(`["Extra Cheese", "Coke", "Potato Wedges", "Tomatoes"]`)),
		},
		{
			Name:         "Grilled Veggie Sandwich",
			Description:  "Roasted veggies, pesto, cheese",
			ImageURL:     "https://static.vecteezy.com/system/resources/previews/047/832/012/large_2x/grilled-sesame-seed-bread-veggie-sandwich-with-tomato-and-onion-free-png.png",
			Price:        19.99,
			Rating:       4.1,
			Calories:     420,
			Protein:      19,
			CategoryName: "Sandwiches",

			Customizations: datatypes.JSON([]byte(`["Mushrooms", "Olives", "Mozzarella Sticks", "Iced Tea"]`)),
		},
		{
			Name:         "Double Patty Burger",
			Description:  "Two juicy beef patties and cheese",
			ImageURL:     "https://static.vecteezy.com/system/resources/previews/060/359/627/large_2x/double-cheeseburger-with-lettuce-tomatoes-cheese-and-sesame-bun-free-png.png",
			Price:        32.99,
			Rating:       4.9,
			Calories:     720,
			Protein:      35,
			CategoryName: "Burgers",

			Customizations: datatypes.JSON([]byte(`["Extra Cheese", "Onions", "Fries", "Coke", "Chicken Nuggets"]`)),
		},
		{
			Name:         "Paneer Tikka Wrap",
			Description:  "Spicy paneer, mint chutney, veggies",
			ImageURL:     "https://static.vecteezy.com/system/resources/previews/057/913/530/large_2x/delicious-wraps-a-tantalizing-array-of-wraps-filled-with-vibrant-vegetables-succulent-fillings-and-fresh-ingredients-artfully-arranged-for-a-mouthwatering-culinary-experience-free-png.png",
			Price:        23.99,
			Rating:       4.6,
			Calories:     470,
			Protein:      20,
			CategoryName: "Wraps",

			Customizations: datatypes.JSON([]byte(`["Jalapeños", "Tomatoes", "Salad", "Fries", "Iced Tea"]`)),
		},
		{
			Name:         "Mexican Burrito Bowl",
			Description:  "Rice, beans, corn, guac, salsa",
			ImageURL:     "https://static.vecteezy.com/system/resources/previews/057/466/374/large_2x/healthy-quinoa-bowl-with-avocado-tomato-and-black-beans-ingredients-free-png.png",
			Price:        26.49,
			Rating:       4.7,
			Calories:     610,
			Protein:      24,
			CategoryName: "Bowls",

			Customizations: datatypes.JSON([]byte(`["Avocado", "Sweet Corn", "Salad", "Iced Tea"]`)),
		},
		{
			Name:         "Spicy Chicken Sandwich",
			Description:  "Crispy chicken, spicy sauce, pickles",
			ImageURL:     "https://static.vecteezy.com/system/resources/previews/051/814/008/large_2x/a-grilled-chicken-sandwich-with-lettuce-and-tomatoes-free-png.png",
			Price:        24.99,
			Rating:       4.3,
			Calories:     540,
			Protein:      26,
			CategoryName: "Sandwiches",

			Customizations: datatypes.JSON([]byte(`["Jalapeños", "Onions", "Fries", "Coke", "Choco Lava Cake"]`)),
		},
		{
			Name:         "Classic Margherita Pizza",
			Description:  "Tomato, mozzarella, fresh basil",
			ImageURL:     "https://static.vecteezy.com/system/resources/previews/058/700/845/large_2x/free-isolated-on-transparent-background-delicious-pizza-topped-with-fresh-tomatoes-basil-and-melted-cheese-perfect-for-food-free-png.png",
			Price:        26.99,
			Rating:       4.1,
			Calories:     590,
			Protein:      21,
			CategoryName: "Pizzas",

			Customizations: datatypes.JSON([]byte(`["Extra Cheese", "Olives", "Coke", "Garlic Bread"]`)),
		},
		{
			Name:         "Protein Power Bowl",
			Description:  "Grilled chicken, quinoa, veggies",
			ImageURL:     "https://static.vecteezy.com/system/resources/previews/056/106/379/large_2x/top-view-salad-with-chicken-avocado-tomatoes-and-lettuce-free-png.png",
			Price:        29.99,
			Rating:       4.8,
			Calories:     580,
			Protein:      38,
			CategoryName: "Bowls",

			Customizations: datatypes.JSON([]byte(`["Avocado", "Salad", "Sweet Corn", "Iced Tea"]`)),
		},
		{
			Name:         "Paneer Burrito",
			Description:  "Paneer cubes, spicy masala, rice, beans",
			ImageURL:     "https://static.vecteezy.com/system/resources/previews/056/565/254/large_2x/burrito-with-cauliflower-and-vegetables-free-png.png",
			Price:        24.99,
			Rating:       4.2,
			Calories:     510,
			Protein:      22,
			CategoryName: "Burritos",

			Customizations: datatypes.JSON([]byte(`["Jalapeños", "Fries", "Garlic Bread", "Coke"]`)),
		},
		{
			Name:         "Chicken Club Sandwich",
			Description:  "Grilled chicken, lettuce, cheese, tomato",
			ImageURL:     "https://static.vecteezy.com/system/resources/previews/060/364/135/large_2x/a-flavorful-club-sandwich-with-turkey-bacon-and-fresh-vegetables-sliced-and-isolated-on-a-transparent-background-free-png.png",
			Price:        27.49,
			Rating:       4.5,
			Calories:     610,
			Protein:      31,
			CategoryName: "Sandwiches",

			Customizations: datatypes.JSON([]byte(`["Bacon", "Tomatoes", "Mozzarella Sticks", "Iced Tea"]`)),
		},
	}
	for _, products := range demoProducts {
		DB.Create(&products)
	}
}
