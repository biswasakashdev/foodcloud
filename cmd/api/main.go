package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/biswasakashdev/foodcloud/internal/config"
	srvc "github.com/biswasakashdev/foodcloud/internal/domain/service"
	userRepository "github.com/biswasakashdev/foodcloud/internal/postgres/user"
	"github.com/biswasakashdev/foodcloud/internal/routes"
	"github.com/biswasakashdev/foodcloud/web"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {

	router := chi.NewRouter()
	router.HandleFunc("GET /api/health", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.Header().Set("Content-Type", "application/json")

		json.NewEncoder(w).Encode(map[string]string{

			"status": "ok",
		})
	})

	cnfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cnfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer pool.Close()

	// Verify the connection
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Database ping failed: %v\n", err)
	}

	// Initialise repositories

	userRepository := userRepository.NewPostgresUserRepository(pool)

	// Initialise services

	authService := srvc.NewAuthService(cnfg)
	userService := srvc.NewUserService(userRepository)

	// Initialise routes

	authRouter := routes.NewAuthHandler(cnfg, authService, userService)

	router.Mount("/api/v1/auth", authRouter)

	// Web router

	webRouter := web.NewWebHandler()

	router.Mount("/", webRouter)

	log.Printf("Server running on port %s\n", cnfg.Port)

	err = http.ListenAndServe(":"+cnfg.Port, router)
	if err != nil {
		log.Println("Server exited: ", err)
	}
}
