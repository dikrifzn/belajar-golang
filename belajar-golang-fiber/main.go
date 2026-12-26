package main

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New(
		fiber.Config{
			IdleTimeout:  10 * time.Second,
			WriteTimeout: 10 * time.Second,
			ReadTimeout:  10 * time.Second,
			Prefork:      true,
		},
	)

	app.Use("/api", func(c *fiber.Ctx) error {
		fmt.Println("Request received:", c.Method(), c.Path())
		err := c.Next()
		fmt.Println("Request Done")
		return err
	})

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})
	app.Get("/api", func(c *fiber.Ctx) error {
		return c.SendString("Hello, API!")
	})

	err := app.Listen(":3000")
	if err != nil {
		panic(err)
	}
}
