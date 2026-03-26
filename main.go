// main.go (Parte 1: Modelli e DB)
package main

import (
	"fmt"
	_ "go-gorm-api/docs"
	"net/http"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Book rappresenta la nostra tabella nel DB
type Book struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	Title  string `json:"title" binding:"required"`
	Author string `json:"author" binding:"required"`
}

var db *gorm.DB

func initDatabase() {
	// Configura i tuoi dati di accesso qui
	host := "localhost"
	user := "ospite"
	password := "ospite"
	dbname := "Employee"
	port := "5432"

	// Stringa di connessione (DSN)
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Europe/Rome",
		host, user, password, dbname, port)

	var err error
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("Impossibile connettersi al database PostgreSQL")
	}

	// AutoMigrate funziona allo stesso modo
	db.AutoMigrate(&Book{})
}

// @Summary Crea un nuovo libro
// @Description Salva un libro nel database SQLite
// @Tags books
// @Accept json
// @Produce json
// @Param book body Book true "Dati del libro"
// @Success 200 {object} Book
// @Router /books [post]
func createBook(c *gin.Context) {
	var input Book
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	db.Create(&input)
	c.JSON(http.StatusOK, input)
}

// @Summary Lista tutti i libri
// @Tags books
// @Produce json
// @Success 200 {array} Book
// @Router /books [get]
func getBooks(c *gin.Context) {
	var books []Book
	db.Find(&books)
	c.JSON(http.StatusOK, books)
}

// @title Esempio API Go con GORM
// @version 1.0
// @description Questo è un server di esempio per gestire libri.
// @host localhost:8080
// @BasePath /
func main() {
	initDatabase()

	r := gin.Default()

	// Rotte API
	r.POST("/books", createBook)
	r.GET("/books", getBooks)

	// Rotta per la documentazione Swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.Run(":8080")
}
