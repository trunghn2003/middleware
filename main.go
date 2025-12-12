package main

import (
	"embed"
	"fmt"
	"log"
	"math/rand"
	"os"
	"text/template"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

//go:embed templates/*
var assets embed.FS

type Link struct {
	Slug        string `gorm:"primaryKey"`
	Destination string `gorm:"not null"`
	Video       string `gorm:"not null"`
	Thumb       string
	Clicks      uint64
	CreatedAt   time.Time
}

var db *gorm.DB
var tmpl *template.Template

func main() {
	var err error
	db, err = gorm.Open(sqlite.Open("links.db"), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	db.AutoMigrate(&Link{})

	// Load template
	tmpl = template.Must(template.ParseFS(assets, "templates/player.html"))

	app := fiber.New(fiber.Config{
		ServerHeader: "nginx",
	})
	app.Use(logger.New())

	// Serve video + thumbnail
	app.Static("/static", "./static")

	// Route chính
	app.Get("/v/:slug", func(c *fiber.Ctx) error {
		slug := c.Params("slug")
		var link Link
		if err := db.Where("slug = ?", slug).First(&link).Error; err != nil {
			return c.Status(404).SendString("Not found")
		}

		// Đếm click
		db.Model(&link).UpdateColumn("Clicks", gorm.Expr("Clicks + ?", 1))
		time.Sleep(time.Duration(100+rand.Intn(300)) * time.Millisecond)

		// Tự động phát hiện http hay https
		protocol := "http"
		if c.Secure() || os.Getenv("RAILWAY_ENVIRONMENT") != "" {
			protocol = "https"
		}
		host := protocol + "://" + c.Hostname()

		videoURL := fmt.Sprintf("%s/static/video/%s", host, link.Video)
		thumbURL := videoURL
		if link.Thumb != "" {
			// thumbURL = fmt.Sprintf("%s/static/thumb/%s", host, link.Thumb)
		}
		playerURL := fmt.Sprintf("%s/v/%s", host, slug) // URL trang hiện tại

		data := struct {
			Title       string
			Description string
			VideoURL    string
			ThumbURL    string
			PlayerURL   string // dùng trực tiếp trong template
			RedirectURL string
			Autoplay    bool
			Delay       int
		}{
			Title:       "Deal HOT TikTok Shop hôm nay!",
			Description: "Click xem ngay kẻo hết hàng!",
			VideoURL:    videoURL,
			ThumbURL:    thumbURL,
			PlayerURL:   playerURL,
			RedirectURL: link.Destination,
			Autoplay:    c.Query("embed") != "" && c.Query("autoplay") == "1",
			Delay:       2000,
		}

		c.Set("Content-Type", "text/html")
		return tmpl.Execute(c, data)
	})

	// Xem tất cả link
	app.Get("/admin", func(c *fiber.Ctx) error {
		var links []Link
		db.Find(&links)
		return c.JSON(links)
	})

	log.Println("Server chạy tại http://localhost:3000")
	log.Println("Test: http://localhost:3000/v/demo")
	log.Fatal(app.Listen(":3000"))
}
