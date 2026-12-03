package route

import (
	"github.com/gofiber/fiber/v2"

	"medicfo/app/model"
	"medicfo/app/service"
	"medicfo/helper"
	"medicfo/middleware"
)

// RegisterAuth memasang semua endpoint /auth.
// Menerima fiber.Router (grup /api/v1 dari routes.go) — tidak tahu cara grup dibuat.
func RegisterAuth(api fiber.Router, deps Dependencies) {
	auth := api.Group("/auth", middleware.RequireJSON)
	auth.Post("/register", register(deps.AuthService))
	auth.Post("/login", middleware.LoginRateLimiter(), login(deps.AuthService))
	auth.Post("/refresh", refresh(deps.AuthService))
	auth.Post("/logout", logout(deps.AuthService))
	auth.Get("/me", middleware.RequireAuth(deps.JWT), me(deps.AuthService))
}

// respond: pembungkus kecil agar handler konsisten.
func respond(c *fiber.Ctx, status int, message string, data any) error {
	body, s := helper.Ok(status, message, data, nil)
	return c.Status(s).Type("json").SendString(body)
}

// register godoc
//
// @Summary      Registrasi akun pasien baru
// @Description  Akses: publik. Role akun otomatis ditetapkan sebagai patient.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      model.RegisterRequest  true  "Data registrasi"
// @Success      201   {object}  helper.WebResponse{data=model.User}
// @Failure      400   {object}  helper.ErrorResponse  "Input tidak valid"
// @Failure      409   {object}  helper.ErrorResponse  "Username atau email sudah terdaftar"
// @Failure      415   {object}  helper.ErrorResponse  "Content-Type harus application/json"
// @Router       /auth/register [post]
func register(svc *service.AuthService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req model.RegisterRequest
		if err := c.BodyParser(&req); err != nil {
			return helper.ErrBadRequest
		}

		user, err := svc.Register(c.Context(), req)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusCreated, "register success", user)
	}
}

// login godoc
//
// @Summary      Login pengguna
// @Description  Akses: publik. Dibatasi maksimal 5 percobaan per menit per IP. Mengembalikan pasangan access token dan refresh token.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      model.LoginRequest  true  "Kredensial login"
// @Success      200   {object}  helper.WebResponse{data=model.TokenPair}
// @Failure      400   {object}  helper.ErrorResponse  "Input tidak valid"
// @Failure      401   {object}  helper.ErrorResponse  "Email atau password salah"
// @Failure      403   {object}  helper.ErrorResponse  "Akun tidak aktif"
// @Failure      429   {object}  helper.ErrorResponse  "Terlalu banyak percobaan login"
// @Router       /auth/login [post]
func login(svc *service.AuthService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req model.LoginRequest
		if err := c.BodyParser(&req); err != nil {
			return helper.ErrBadRequest
		}

		pair, err := svc.Login(c.Context(), req)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "login success", pair)
	}
}

// refresh godoc
//
// @Summary      Rotasi refresh token
// @Description  Akses: publik (menggunakan refresh token valid). Token lama dicabut dan pasangan token baru diterbitkan secara atomik.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      model.RefreshRequest  true  "Refresh token"
// @Success      200   {object}  helper.WebResponse{data=model.TokenPair}
// @Failure      400   {object}  helper.ErrorResponse  "Request tidak valid"
// @Failure      401   {object}  helper.ErrorResponse  "Refresh token tidak valid atau kedaluwarsa"
// @Router       /auth/refresh [post]
func refresh(svc *service.AuthService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req model.RefreshRequest
		if err := c.BodyParser(&req); err != nil {
			return helper.ErrBadRequest
		}

		pair, err := svc.Refresh(c.Context(), req)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "token refreshed", pair)
	}
}

// logout godoc
//
// @Summary      Logout dan mencabut refresh token
// @Description  Akses: publik/semua role. Mencabut refresh token secara idempoten.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      model.RefreshRequest  true  "Refresh token"
// @Success      200   {object}  helper.WebResponse
// @Failure      400   {object}  helper.ErrorResponse  "Request tidak valid"
// @Router       /auth/logout [post]
func logout(svc *service.AuthService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req model.RefreshRequest
		if err := c.BodyParser(&req); err != nil {
			return helper.ErrBadRequest
		}

		if err := svc.Logout(c.Context(), req); err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "logout success", nil)
	}
}

// me godoc
//
// @Summary      Profil pengguna yang sedang login
// @Description  Akses: semua role terautentikasi. Mengembalikan profil user berdasarkan access token.
// @Tags         auth
// @Produce      json
// @Success      200  {object}  helper.WebResponse{data=model.User}
// @Failure      401  {object}  helper.ErrorResponse  "Token tidak valid atau kedaluwarsa"
// @Security     BearerAuth
// @Router       /auth/me [get]
func me(svc *service.AuthService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authUser, ok := helper.CurrentUser(c)
		if !ok {
			return helper.ErrUnauthorized
		}

		user, err := svc.Me(c.Context(), authUser)
		if err != nil {
			return err
		}
		return respond(c, fiber.StatusOK, "profile fetched", user)
	}
}
