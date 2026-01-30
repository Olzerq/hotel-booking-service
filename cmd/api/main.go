package main

import (
	"hotelBook/internal/db"
	"hotelBook/internal/http/handler"
	"hotelBook/internal/http/middleware"
	"hotelBook/internal/repository"
	"hotelBook/internal/service"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main() {
	// подключение к БД
	dsn := "postgres://postgres:postgres@localhost:5432/hotel_booking?sslmode=disable"
	pool, err := db.NewPostgresPool(dsn)
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}
	defer pool.Close()

	log.Println("Connected to Postgres")

	// подключение auth
	userRepo := repository.NewUserRepository(pool)
	authService := service.NewAuthService(userRepo)
	jwtService := service.NewJWTService("super-secret-key")

	authHandler := handler.NewAuthHandler(authService, jwtService)

	// подключение hotle

	hotelRepo := repository.NewHotelRepository(pool)
	hotelService := service.NewHotelService(hotelRepo)
	hotelHandler := handler.NewHotelHandler(hotelService)

	// подключение availability
	availabilityRepo := repository.NewAvailabilityRepository(pool)
	availabilityService := service.NewAvailabilityService(availabilityRepo)
	availabilityHandler := handler.NewAvailabilityHandler(availabilityService)

	// подключение booking
	bookingRepo := repository.NewBookingRepository(pool)
	bookingService := service.NewBookingService(bookingRepo, availabilityRepo)
	bookingHandler := handler.NewBookingHandler(bookingService)

	// подключение лк
	meHandler := handler.NewMeHandler(bookingService)

	// роутер
	r := chi.NewRouter()

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	// auth
	r.Post("/auth/register", authHandler.Register)
	r.Post("/auth/login", authHandler.Login)

	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(jwtService))

		r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("You are authenticated"))
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireRole("admin"))

			r.Get("/admin/ping", func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte("Hello, admin"))
			})
		})
	})

	//hotel
	r.With(middleware.Auth(jwtService)).
		Get("/hotels", hotelHandler.List)

	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(jwtService))
		r.Use(middleware.RequireRole("admin"))

		r.Post("/admin/hotels", hotelHandler.Create)
		r.Delete("/admin/hotels/{id}", hotelHandler.Deactivate)
	})

	//availability
	r.With(middleware.Auth(jwtService)).
		Get("/hotels/{id}/availability", availabilityHandler.List)

	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(jwtService))
		r.Use(middleware.RequireRole("admin"))

		r.Post("/admin/hotels/{id}/availability", availabilityHandler.Add)
	})

	// booking
	r.With(middleware.Auth(jwtService)).
		Post("/bookings", bookingHandler.Create)

	// лк
	r.With(middleware.Auth(jwtService)).
		Get("/me/bookings", meHandler.Bookings)

	// frontend
	fs := http.FileServer(http.Dir("./frontend"))
	r.Handle("/*", fs)

	log.Println("Server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
