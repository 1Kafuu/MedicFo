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

// createDoctorReview godoc
//
// @Summary      Memberikan ulasan dan rating dokter
// @Description  Akses: patient (permission review:create). Rating 1-5, maksimal 1 ulasan per pasien per dokter.
// @Tags         reviews
// @Accept       json
// @Produce      json
// @Param        id    path      int                        true  "ID dokter"
// @Param        body  body      model.CreateReviewRequest  true  "Data ulasan dan rating"
// @Success      201   {object}  helper.WebResponse{data=model.DoctorReview}
// @Failure      400   {object}  helper.ErrorResponse  "Validasi gagal"
// @Failure      401   {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Failure      403   {object}  helper.ErrorResponse  "Tidak memiliki izin"
// @Failure      404   {object}  helper.ErrorResponse  "Dokter tidak ditemukan"
// @Failure      409   {object}  helper.ErrorResponse  "Pasien sudah pernah mengulas dokter ini"
// @Failure      503   {object}  helper.ErrorResponse  "Koneksi MongoDB tidak tersedia"
// @Security     BearerAuth
// @Router       /doctors/{id}/reviews [post]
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

// listDoctorReviews godoc
//
// @Summary      Daftar ulasan dokter
// @Description  Akses: publik. Mendukung filter tag dan cursor pagination.
// @Tags         reviews
// @Produce      json
// @Param        id      path      int     true   "ID dokter"
// @Param        tag     query     string  false  "Filter berdasarkan tag"
// @Param        before  query     string  false  "Cursor ObjectId halaman berikutnya"
// @Param        limit   query     int     false  "Batas jumlah per halaman (1-50)"  default(10)
// @Success      200     {object}  helper.WebResponse{data=model.ReviewPage}
// @Failure      400     {object}  helper.ErrorResponse  "Parameter tidak valid"
// @Failure      404     {object}  helper.ErrorResponse  "Dokter tidak ditemukan"
// @Failure      503     {object}  helper.ErrorResponse  "Koneksi MongoDB tidak tersedia"
// @Router       /doctors/{id}/reviews [get]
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

// listMyReviews godoc
//
// @Summary      Daftar ulasan milik pasien yang sedang login
// @Description  Akses: patient/doctor/admin (permission review:read).
// @Tags         reviews
// @Produce      json
// @Param        limit   query     int     false  "Batas jumlah per halaman (1-50)"  default(10)
// @Param        before  query     string  false  "Cursor ObjectId halaman berikutnya"
// @Success      200     {object}  helper.WebResponse{data=model.ReviewPage}
// @Failure      400     {object}  helper.ErrorResponse  "Parameter tidak valid"
// @Failure      401     {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Failure      503     {object}  helper.ErrorResponse  "Koneksi MongoDB tidak tersedia"
// @Security     BearerAuth
// @Router       /reviews/mine [get]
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

// getReviewByID godoc
//
// @Summary      Detail ulasan berdasarkan ID
// @Description  Akses: publik. Mengambil detail satu ulasan beserta balasannya.
// @Tags         reviews
// @Produce      json
// @Param        id   path      string  true  "ObjectId ulasan (24 hex)"
// @Success      200  {object}  helper.WebResponse{data=model.DoctorReview}
// @Failure      400  {object}  helper.ErrorResponse  "ID tidak valid"
// @Failure      404  {object}  helper.ErrorResponse  "Ulasan tidak ditemukan"
// @Failure      503  {object}  helper.ErrorResponse  "Koneksi MongoDB tidak tersedia"
// @Router       /reviews/{id} [get]
func getReviewByID(svc *service.ReviewService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		review, err := svc.GetByID(c.Context(), c.Params("id"))
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "ok", review)
	}
}

// replyReview godoc
//
// @Summary      Membalas ulasan pasien
// @Description  Akses: doctor (permission review:reply). Dokter hanya dapat membalas ulasan untuk profilnya sendiri.
// @Tags         reviews
// @Accept       json
// @Produce      json
// @Param        id    path      string                    true  "ObjectId ulasan (24 hex)"
// @Param        body  body      model.ReplyReviewRequest  true  "Isi balasan"
// @Success      201   {object}  helper.WebResponse{data=model.DoctorReview}
// @Failure      400   {object}  helper.ErrorResponse  "Validasi gagal"
// @Failure      401   {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Failure      403   {object}  helper.ErrorResponse  "Tidak memiliki izin atau bukan dokter terkait"
// @Failure      404   {object}  helper.ErrorResponse  "Ulasan tidak ditemukan"
// @Failure      409   {object}  helper.ErrorResponse  "Batas maksimal balasan tercapai"
// @Failure      503   {object}  helper.ErrorResponse  "Koneksi MongoDB tidak tersedia"
// @Security     BearerAuth
// @Router       /reviews/{id}/replies [post]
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

// markReviewHelpful godoc
//
// @Summary      Menandai ulasan sebagai helpful
// @Description  Akses: pengguna terautentikasi. Mencegah penilaian ulang oleh pengguna yang sama maupun pada ulasan sendiri.
// @Tags         reviews
// @Produce      json
// @Param        id   path      string  true  "ObjectId ulasan (24 hex)"
// @Success      200  {object}  helper.WebResponse{data=model.DoctorReview}
// @Failure      400  {object}  helper.ErrorResponse  "ID tidak valid"
// @Failure      401  {object}  helper.ErrorResponse  "Belum terautentikasi"
// @Failure      404  {object}  helper.ErrorResponse  "Ulasan tidak ditemukan"
// @Failure      409  {object}  helper.ErrorResponse  "Sudah menilai helpful atau ulasan milik sendiri"
// @Failure      503  {object}  helper.ErrorResponse  "Koneksi MongoDB tidak tersedia"
// @Security     BearerAuth
// @Router       /reviews/{id}/helpful [post]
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
