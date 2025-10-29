package main

import (
	"database/sql"
	"fmt"
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"
)

const (
	host     = "localhost"
	port     = 5432
	user     = "myuser"
	password = "mypassword"
	dbname   = "mydatabase"
)

var db *sql.DB

type Product struct {
	ID  		int   `json:"id"`
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	Description string  `json:"description"`
	CategoryId  string  `json:"category_id"`
}



func main() {
	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	var err error
	db, err = sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}

	app := fiber.New()
	// Get
	app.Get("/product/:id",getProductHandler) 
	app.Get("/product",getAllProductHandler) 
	// Post
	app.Post("/product",createProductHandler) 
	// Update
	app.Put("/product/:id",updateProductHandler) 
	// Delete
	app.Delete("/product/:id",deleteProductHandler) 
	app.Listen(":8080")

}

func getProductHandler(c *fiber.Ctx) error{
		productId,err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return c.SendStatus(fiber.StatusBadRequest)
		}
		product,err := getProduct(productId)
		if err != nil {
			return c.SendStatus(fiber.StatusBadRequest)
		}
		return c.JSON(product)
}

func getAllProductHandler(c *fiber.Ctx) error{		 
	product,err := getAllProduct()
	if err != nil {
		return c.SendStatus(fiber.StatusBadRequest)
	}
	return c.JSON(product)
}

func createProductHandler(c *fiber.Ctx) error{
	p := new(Product)
	if err := c.BodyParser(p); err != nil{
		return  c.SendStatus((fiber.StatusBadRequest))
	}
	err := createProduct(p)

	if err != nil {
		return c.SendStatus(fiber.StatusBadRequest)
	}
	return  c.JSON(p)
}

func updateProductHandler(c *fiber.Ctx) error{
	productId,err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.SendStatus(fiber.StatusBadRequest)
	}
	p := new(Product)
	if err := c.BodyParser(p); err != nil{
		return  c.SendStatus((fiber.StatusBadRequest))
	}

	product,err := updateProduct(productId,p)
	if err != nil {
		return c.SendStatus(fiber.StatusBadRequest)
	}
	return c.JSON(product)
}

func deleteProductHandler(c *fiber.Ctx) error{
	productId,err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.SendStatus(fiber.StatusBadRequest)
	}
	err = deleteProduct(productId)
	if err != nil {
		return c.SendStatus(fiber.StatusBadRequest)
	}
	return  c.SendStatus(fiber.StatusNoContent)
}