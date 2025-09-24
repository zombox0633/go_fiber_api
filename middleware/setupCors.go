package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func SetupCorsMiddleware(app *fiber.App) {
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*", //domain
		AllowMethods: "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))

	app.Use(logger.New(logger.Config{
		Format: "[${ip}]:${port} ${status} - ${method} ${path}\n",
		// ตัวอย่าง output: [127.0.0.1]:3000 200 - GET /api/users | 2.1ms
	}))

	// Recovery - จัดการ panic ไม่ให้ server crash
	app.Use(recover.New(recover.Config{
		EnableStackTrace: true, // แสดง stack trace เมื่อเกิด panic
	}))
}
