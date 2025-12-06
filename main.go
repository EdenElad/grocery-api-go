package main

import (
	"fmt"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// Product represents a grocery product
type Product struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Quantity float64 `json:"quantity"`
	Unit     string  `json:"unit"`
	Image    string  `json:"image,omitempty"`
}

// Store represents a grocery store
type Store struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Chain   string `json:"chain"`
	Address string `json:"address"`
	Region  string `json:"region"`
	City    string `json:"city"`
}

// Price represents a product price at a specific store
type Price struct {
	ProductID string  `json:"productId"`
	StoreID   string  `json:"storeId"`
	Price     float64 `json:"price"`
}

// Sample data
var products = []Product{
	{ID: "milk-tnuva-3-1l", Name: "חלב תנובה 3%", Category: "מוצרי חלב", Quantity: 1, Unit: "ליטר"},
	{ID: "bread-white-750g", Name: "לחם לבן אחיד פרוס", Category: "לחם ומאפים", Quantity: 750, Unit: "גרם"},
	{ID: "eggs-L-12", Name: "ביצים L", Category: "ביצים", Quantity: 12, Unit: "יחידות"},
}

var stores = []Store{
	{ID: "store-1", Name: "רמי לוי תל אביב", Chain: "רמי לוי", Address: "רחוב דיזנגוף 100, תל אביב", Region: "מרכז", City: "תל אביב"},
	{ID: "store-2", Name: "שופרסל תל אביב", Chain: "שופרסל", Address: "רחוב אלנבי 50, תל אביב", Region: "מרכז", City: "תל אביב"},
}

var prices = []Price{
	{ProductID: "milk-tnuva-3-1l", StoreID: "store-1", Price: 5.90},
	{ProductID: "milk-tnuva-3-1l", StoreID: "store-2", Price: 6.20},
	{ProductID: "bread-white-750g", StoreID: "store-1", Price: 4.50},
	{ProductID: "bread-white-750g", StoreID: "store-2", Price: 4.80},
}

func main() {
	router := gin.Default()

	// CORS middleware
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// API Routes
	api := router.Group("/api")
	{
		api.GET("/products", getProducts)
		api.GET("/stores", getStores)
		api.GET("/prices", getPrices)
		api.GET("/health", healthCheck)
	}

	fmt.Println("Hello — Grocery API starting on :8080")
	router.Run(":8080")
}

func getProducts(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    products,
		"count":   len(products),
	})
}

func getStores(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stores,
		"count":   len(stores),
	})
}

func getPrices(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    prices,
		"count":   len(prices),
	})
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"message": "Grocery API is running",
	})
}
