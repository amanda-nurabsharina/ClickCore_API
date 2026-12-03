package club

import (
	"clickcore-api/internal/modules/club/coach"
	"clickcore-api/internal/modules/club/entry"
	"clickcore-api/internal/modules/club/finance"
	"clickcore-api/internal/modules/club/member"
	"clickcore-api/internal/modules/club/payroll"
	"clickcore-api/internal/modules/club/report"
	"clickcore-api/internal/modules/club/timetrial"
	"clickcore-api/internal/platform/config"
	"clickcore-api/internal/platform/middleware"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RegisterRoutes(v1 fiber.Router, db *gorm.DB, cfg *config.Config) {
	g := v1.Group("/club")
	g.Get("/health", func(c *fiber.Ctx) error {
		return response.OK(c, fiber.Map{"module": "club", "status": "ready"})
	})

	protected := g.Group("",
		middleware.RequireAuth(cfg.JWTAccessSecret),
		middleware.RequireTenant(),
		middleware.RequireEntitlement(db, "club"),
	)

	// Members
	memH := member.NewHandler(db)
	protected.Get("/members", middleware.RequirePermission("club.member.read"), memH.List)
	protected.Get("/members/:id", middleware.RequirePermission("club.member.read"), memH.Get)
	protected.Post("/members", middleware.RequirePermission("club.member.write"), memH.Create)
	protected.Post("/members/import", middleware.RequirePermission("club.member.write"), memH.BulkImport)
	protected.Put("/members/:id", middleware.RequirePermission("club.member.write"), memH.Update)
	protected.Delete("/members/:id", middleware.RequirePermission("club.member.write"), memH.Delete)
	protected.Get("/members/:id/speed-history", middleware.RequirePermission("club.member.read"), memH.SpeedHistory)

	// Coaches & Club Landing Content
	coachH := coach.NewHandler(db)
	protected.Get("/coaches", middleware.RequirePermission("club.coach.read"), coachH.ListCoaches)
	protected.Post("/coaches", middleware.RequirePermission("club.coach.write"), coachH.SaveCoach)
	protected.Delete("/coaches/:id", middleware.RequirePermission("club.coach.write"), coachH.DeleteCoach)
	protected.Put("/coaches/:id/schedule", middleware.RequirePermission("club.coach.write"), coachH.UpdateSchedule)

	protected.Get("/programs", middleware.RequirePermission("cms.read"), coach.ListScoped[coach.TrainingProgram](db))
	protected.Post("/programs", middleware.RequirePermission("cms.write"), coach.SaveScoped(db, func(p *coach.TrainingProgram, tid uint64) { p.TenantID = tid }, func(p *coach.TrainingProgram) uint64 { return p.ID }))
	protected.Delete("/programs/:id", middleware.RequirePermission("cms.write"), coach.DeleteScoped[coach.TrainingProgram](db))

	protected.Get("/facilities", middleware.RequirePermission("cms.read"), coach.ListScoped[coach.Facility](db))
	protected.Post("/facilities", middleware.RequirePermission("cms.write"), coach.SaveScoped(db, func(f *coach.Facility, tid uint64) { f.TenantID = tid }, func(f *coach.Facility) uint64 { return f.ID }))
	protected.Delete("/facilities/:id", middleware.RequirePermission("cms.write"), coach.DeleteScoped[coach.Facility](db))

	protected.Get("/achievements", middleware.RequirePermission("cms.read"), coach.ListScoped[coach.Achievement](db))
	protected.Post("/achievements", middleware.RequirePermission("cms.write"), coach.SaveScoped(db, func(a *coach.Achievement, tid uint64) { a.TenantID = tid }, func(a *coach.Achievement) uint64 { return a.ID }))
	protected.Delete("/achievements/:id", middleware.RequirePermission("cms.write"), coach.DeleteScoped[coach.Achievement](db))

	protected.Get("/testimonials", middleware.RequirePermission("cms.read"), coach.ListScoped[coach.Testimonial](db))
	protected.Post("/testimonials", middleware.RequirePermission("cms.write"), coach.SaveScoped(db, func(t *coach.Testimonial, tid uint64) { t.TenantID = tid }, func(t *coach.Testimonial) uint64 { return t.ID }))
	protected.Delete("/testimonials/:id", middleware.RequirePermission("cms.write"), coach.DeleteScoped[coach.Testimonial](db))

	// Finance & Payroll
	finH := finance.NewHandler(db)
	protected.Get("/finance/summary", middleware.RequirePermission("club.finance.read"), finH.Summary)
	protected.Get("/finance/transactions", middleware.RequirePermission("club.finance.read"), finH.List)
	protected.Post("/finance/transactions", middleware.RequirePermission("club.finance.write"), finH.Create)
	protected.Put("/finance/transactions/:id", middleware.RequirePermission("club.finance.write"), finH.Update)
	protected.Delete("/finance/transactions/:id", middleware.RequirePermission("club.finance.write"), finH.Delete)

	payH := payroll.NewHandler(db)
	protected.Get("/payrolls", middleware.RequirePermission("club.payroll.read"), payH.List)
	protected.Post("/payrolls", middleware.RequirePermission("club.payroll.write"), payH.Create)
	protected.Post("/payrolls/:id/pay", middleware.RequirePermission("club.payroll.write"), payH.Pay)
	protected.Delete("/payrolls/:id", middleware.RequirePermission("club.payroll.write"), payH.Delete)

	// Time Trials
	ttH := timetrial.NewHandler(db)
	protected.Get("/time-trial/strokes", middleware.RequirePermission("club.timetrial.read"), ttH.ListStrokes)
	protected.Post("/time-trial/strokes", middleware.RequirePermission("club.timetrial.write"), ttH.SaveStroke)
	protected.Delete("/time-trial/strokes/:id", middleware.RequirePermission("club.timetrial.write"), ttH.DeleteStroke)
	protected.Get("/time-trial/sessions", middleware.RequirePermission("club.timetrial.read"), ttH.ListSessions)
	protected.Post("/time-trial/sessions", middleware.RequirePermission("club.timetrial.write"), ttH.SaveSession)
	protected.Get("/time-trial/entries", middleware.RequirePermission("club.timetrial.read"), ttH.ListEntries)
	protected.Post("/time-trial/entries", middleware.RequirePermission("club.timetrial.write"), ttH.CreateEntry)
	protected.Get("/time-trial/heats", middleware.RequirePermission("club.timetrial.read"), ttH.ListHeats)
	protected.Post("/time-trial/heats", middleware.RequirePermission("club.timetrial.write"), ttH.CreateHeat)
	protected.Put("/time-trial/lanes/:id", middleware.RequirePermission("club.timetrial.write"), ttH.UpdateLane)
	protected.Post("/time-trial/calculate-ranks", middleware.RequirePermission("club.timetrial.write"), ttH.CalculateRanks)

	// Athlete Reports
	repH := report.NewHandler(db)
	protected.Get("/reports", middleware.RequirePermission("club.report.read"), repH.List)
	protected.Post("/reports", middleware.RequirePermission("club.report.write"), repH.Create)
	protected.Put("/reports/:id", middleware.RequirePermission("club.report.write"), repH.Update)
	protected.Delete("/reports/:id", middleware.RequirePermission("club.report.write"), repH.Delete)

	// Team Entry to Published Tournaments
	entH := entry.NewHandler(db)
	protected.Get("/tournaments", middleware.RequirePermission("club.member.read"), entH.ListPublishedMeets)
	protected.Post("/team-entry", middleware.RequirePermission("club.member.write"), entH.SubmitTeamEntry)
}
