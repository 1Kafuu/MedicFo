package route

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"medicfo/app/model"
	"medicfo/app/service"
	"medicfo/helper"
	"medicfo/middleware"
)

func RegisterReview(api fiber.Router, deps Dependencies) {
	if deps.ReviewService == nil {
		return
	}

	api.Get("/doctors/:id/reviews", listDoctorReviews(deps.ReviewService))
	api.Post("/doctors/:id/reviews",
		middleware.RequireAuth(deps.JWT),
		middleware.RequireJSON,
		middleware.RequirePermission(deps.Permissions, "review:create"),
		createDoctorReview(deps.ReviewService))

	reviews := api.Group("/reviews")
	reviews.Get("/mine",
		middleware.RequireAuth(deps.JWT),
		middleware.RequirePermission(deps.Permissions, "review:read"),
		listMyReviews(deps.ReviewService))
	reviews.Get("/:id", getReviewByID(deps.ReviewService))
	reviews.Post("/:id/replies",
		middleware.RequireAuth(deps.JWT),
		middleware.RequireJSON,
		middleware.RequirePermission(deps.Permissions, "review:reply"),
		replyReview(deps.ReviewService))
	reviews.Post("/:id/helpful",
		middleware.RequireAuth(deps.JWT),
		markReviewHelpful(deps.ReviewService))
}

func createDoctorReview(svc *service.ReviewService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authUser, ok := helper.CurrentUser(c)
		if !ok {
			return helper.ErrUnauthorized
		}

		doctorID, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil || doctorID <= 0 {
			return helper.ErrBadRequest
		}

		var req model.CreateReviewRequest
		if err := c.BodyParser(&req); err != nil {
			return helper.ErrBadRequest
		}

		created, err := svc.Create(c.Context(), authUser, doctorID, req)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusCreated, "review created", created)
	}
}

func listDoctorReviews(svc *service.ReviewService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		doctorID, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil || doctorID <= 0 {
			return helper.ErrBadRequest
		}

		page, err := svc.ListByDoctor(c.Context(), model.ReviewQuery{
			DoctorID: doctorID,
			Tag:      c.Query("tag"),
			Before:   c.Query("before"),
			Limit:    c.QueryInt("limit", 0),
		})
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "ok", page)
	}
}

func listMyReviews(svc *service.ReviewService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authUser, ok := helper.CurrentUser(c)
		if !ok {
			return helper.ErrUnauthorized
		}

		page, err := svc.ListMine(c.Context(), authUser, c.QueryInt("limit", 0), c.Query("before"))
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "ok", page)
	}
}

func getReviewByID(svc *service.ReviewService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		review, err := svc.GetByID(c.Context(), c.Params("id"))
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "ok", review)
	}
}

func replyReview(svc *service.ReviewService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authUser, ok := helper.CurrentUser(c)
		if !ok {
			return helper.ErrUnauthorized
		}

		var req model.ReplyReviewRequest
		if err := c.BodyParser(&req); err != nil {
			return helper.ErrBadRequest
		}

		updated, err := svc.AddReply(c.Context(), authUser, c.Params("id"), req)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusCreated, "reply added", updated)
	}
}

func markReviewHelpful(svc *service.ReviewService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authUser, ok := helper.CurrentUser(c)
		if !ok {
			return helper.ErrUnauthorized
		}

		updated, err := svc.MarkHelpful(c.Context(), authUser, c.Params("id"))
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "review marked as helpful", updated)
	}
}
