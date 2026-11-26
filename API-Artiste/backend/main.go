package main

import (
	"api/handlers"
	"api/structures"
	"encoding/json"
	"log"
	"strconv"

	fiber "github.com/gofiber/fiber/v3"
	sqlite "gorm.io/driver/sqlite"
	gorm "gorm.io/gorm"
)

func main() {

	db, err := gorm.Open(sqlite.Open("test.db"))
	if err != nil {
		panic(err)
	}
	db.AutoMigrate(&structures.Artist{})
	artists := []structures.Artist{{ID: 1}}
	db.Create(&artists[0])
	var ar structures.Artist
	db.Where("Id = ?", 1).First(&ar)

	app := fiber.New()

	app.Get("/artists", func(c fiber.Ctx) error {
		artists, ok := handlers.Read_artist_all(db)
		if !ok {

		}
		return c.JSON(artists)
	})

	app.Get("/artists/:id", func(c fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return c.Error(400, "identifiant invalide")
		}
		artist, ok := handlers.Read_artist(db, id)
		if !ok {
			return c.SendStatus(fiber.StatusInternalServerError)
		}
		return c.JSON(artist)
	})

	app.Post("/artists", func(c fiber.Ctx) error {
		var artist structures.Artist
		err := json.Unmarshal(c.Body(), &artist)
		if err != nil {
			return c.Error(fiber.StatusForbidden, "Body invalide")
		}
		ok := handlers.Create_artist(db, artist)
		if !ok {
			return c.Error(418, "Artiste Invalide")
		}
		return c.SendStatus(fiber.StatusCreated)
	})

	app.Delete("/artists/:id", func(c fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return c.Error(fiber.ErrBadRequest.Code, "identifiant invalide")
		}
		ok := handlers.Delete_artist(db, uint(id))
		if !ok {
			return c.Error(fiber.StatusNotFound, "Artiste introuvable")
		}
		return c.SendStatus(fiber.StatusNoContent)
	})

	app.Put("/artists/:id", func(c fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return c.Error(fiber.ErrBadRequest.Code, "identifiant invalide")
		}
		var artist structures.Artist
		err = json.Unmarshal(c.Body(), &artist)
		if err != nil {
			return c.Error(fiber.StatusForbidden, "Body invalide")
		}
		ok := handlers.Edit_artist(db, uint(id), artist)
		if !ok {
			return c.SendStatus(fiber.StatusInternalServerError)
		}
		return c.SendStatus(200)
	})

	log.Fatal(app.Listen(":8080"))
}
