package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Book represents the structure of a book in the database
type Book struct {
	ID     uint   `json:"id" gorm:"primaryKey"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
}

// CreateBookRequest is used to parse incoming JSON for creating a new book
type CreateBookRequest struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
}

// Global database connection
var db *gorm.DB

func main() {
	// Connect to SQLite database
	var err error
	db, err = gorm.Open(sqlite.Open("books.db"), &gorm.Config{}) //dsn from GORM documentation
	if err != nil {
		log.Fatal("Failed to connect to the database:", err)
	}

	// Automatically create the books table
	if err := db.AutoMigrate(&Book{}); err != nil {
		log.Fatal("Failed to migrate Book model:", err)
	}

	// Seed initial books if the database is empty
	seedBooks()

	// Initialize Fiber app with a global error handler
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			log.Println("Something went wrong:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   true,
				"message": err.Error(),
			})
		},
	})

	// Middleware: CORS and logger
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))
	app.Use(logger.New())

	// Root route
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Book API is running")
	})

	// API Routes
	app.Post("/books", createBook)           // Add a new book
	app.Get("/books", getAllBooks)           // Get all books+k by ID
	app.Delete("/books/:id", deleteBookByID) // Delete book by ID

	// Start server
	log.Println("Server started on http://localhost:3000")
	log.Fatal(app.Listen(":3000"))
}

// createBook handles POST /books
func createBook(c *fiber.Ctx) error {
	var req CreateBookRequest

	// Parse request body
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid input format",
		})
	}

	// Validate input
	if req.Title == "" || req.Author == "" || req.Year <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Title, Author, and Year are required",
		})
	}

	// Create new book
	book := Book{
		Title:  req.Title,
		Author: req.Author,
		Year:   req.Year,
	}

	// Save to DB
	if err := db.Create(&book).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not save book to the database",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(book)
}

// getAllBooks handles GET /books
func getAllBooks(c *fiber.Ctx) error {
	var books []Book

	if err := db.Find(&books).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not retrieve books",
		})
	}

	return c.JSON(books)
}

// getBookByID handles GET /books/:id
func getBookByID(c *fiber.Ctx) error {
	id := c.Params("id")
	var book Book

	if err := db.First(&book, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Book not found",
		})
	}

	return c.JSON(book)
}

// deleteBookByID handles DELETE /books/:id
func deleteBookByID(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := db.Delete(&Book{}, id).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Could not delete book",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Book deleted successfully",
	})
}

// seedBooks inserts initial books if the table is empty
func seedBooks() {
	var count int64
	db.Model(&Book{}).Count(&count)

	if count > 0 {
		log.Println("Books already exist in the database.")
		return
	}

	books := []Book{
		{Title: "Clean Code", Author: "Robert C. Martin", Year: 2008},
		{Title: "The Go Programming Language", Author: "Alan A. A. Donovan", Year: 2015},
		{Title: "Design Patterns", Author: "Erich Gamma", Year: 1994},
		{Title: "Current Affairs", Author: "Ikram Rabbani", Year: 2024},
		{Title: "Mechanical Vibration", Author: "Daniyal Worth", Year: 2019},
		{Title: "Thermodynamics", Author: "Lizaa", Year: 2020},
		{Title: "Internal Combustion Engine", Author: "Dorth Wollake", Year: 2018},
	}

	if err := db.Create(&books).Error; err != nil {
		log.Println("Failed to insert sample books:", err)
	} else {
		log.Println("Sample books added to the database.")
	}
}
