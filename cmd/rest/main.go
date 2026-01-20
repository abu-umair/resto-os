package main

import (
	"log"
	"mime"
	"net/http"
	"os"
	"path"

	"github.com/abu-umair/resto-microservice/internal/handler"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func handleGetFileName(c *fiber.Ctx) error {
	tenantID := c.Params("tenant_id")
	fileNameParam := c.Params("filename")
	filePath := path.Join("storage", tenantID, "store", fileNameParam)
	if _, err := os.Stat(filePath); err != nil {
		if os.IsNotExist(err) {
			return c.Status(http.StatusNotFound).SendString("Not Found")
		}
		log.Println(err)
		return c.Status(http.StatusInternalServerError).SendString("Internal Server Error")
	}

	//? membuka file
	file, err := os.Open(filePath)
	if err != nil {
		log.Println(err)
		return c.Status(http.StatusInternalServerError).SendString("Internal Server Error")
	}

	//? mengirim file sbg response
	ext := path.Ext(filePath)
	mimeType := mime.TypeByExtension(ext)

	c.Set("Content-Type", mimeType) //?konversi agar tampilan gambar sesuai (dinamis)
	// c.Set("Content-Type", "image/png") //?konversi agar tampilan gambar sesuai (blm dinamis)
	return c.SendStream(file)
}

func main() {
	app := fiber.New()
	app.Use(cors.New())

	app.Get("/storage/:tenant_id/store/:filename", handleGetFileName)

	app.Post("/store/upload", handler.UploadStoreImageHandler)

	app.Listen(":3000")

}
