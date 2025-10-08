package router

import (
	"PBL_Tugas4/app/service"
	"PBL_Tugas4/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, Fiber! 🚀")
	})

	api := app.Group("/api")

	// Public route
	api.Post("/login", service.Login)

	// Protected routes (wajib login)
	protected := api.Group("", middleware.AuthRequired())
	

	// Alumni routes
	alumni := protected.Group("/alumni")
	alumni.Get("", service.GetAlumni)
	alumni.Get("/", service.GetAlumni)
	alumni.Get("/:id", service.GetAlumniByID)
	alumni.Post("", middleware.AdminOnly(), service.CreateAlumni)
	alumni.Post("/", middleware.AdminOnly(), service.CreateAlumni)
	alumni.Put("/:id", middleware.AdminOnly(), service.UpdateAlumni)
	

	// Pekerjaan routes
	pekerjaan := protected.Group("/pekerjaan")
	pekerjaan.Get("", service.GetPekerjaan)
	pekerjaan.Get("/", service.GetPekerjaan)
	pekerjaan.Get("/:id", service.GetPekerjaanByID) 
	pekerjaan.Get("/alumni/:alumni_id", service.GetPekerjaanByAlumniID)
	pekerjaan.Post("", middleware.AdminOnly(), service.CreatePekerjaan)
	pekerjaan.Post("/", middleware.AdminOnly(), service.CreatePekerjaan)
	pekerjaan.Put("/:id", middleware.AdminOnly(), service.UpdatePekerjaan)
	pekerjaan.Put("/pekerjaan/:id/trash", service.SoftDeletePekerjaan)
	pekerjaan.Get("/pekerjaan/trash", service.GetTrashedPekerjaan)
	pekerjaan.Put("/pekerjaan/:id/restore", service.RestorePekerjaan)
	pekerjaan.Delete("/pekerjaan/:id/harddelete", service.HardDeletePekerjaan)

	// user routes
	app.Get("/users", service.GetUsersService) 
}
