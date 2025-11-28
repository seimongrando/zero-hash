package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/seimongrando/zero-hash/internal/api/http/handlers"
	"github.com/seimongrando/zero-hash/internal/config"
	"github.com/seimongrando/zero-hash/internal/infrastructure/db"

	userHandler "github.com/seimongrando/zero-hash/internal/api/http/handlers/user"
	userRepository "github.com/seimongrando/zero-hash/internal/domain/user/repository"
	userService "github.com/seimongrando/zero-hash/internal/service/user"

	exchangeHandler "github.com/seimongrando/zero-hash/internal/api/http/handlers/exchange"
	exchangeRepository "github.com/seimongrando/zero-hash/internal/domain/exchange/repository"
	exchangeService "github.com/seimongrando/zero-hash/internal/service/exchange"
)

func main() {
	ctx := context.Background()

	// load system configs
	cfg, err := config.LoadConfig(".")
	if err != nil {
		panic(err)
	}

	// prepare DB Connection
	gorm, err := db.Open(cfg.DBDriver, cfg.DBDsn, cfg.Env)
	if err != nil {
		log.Fatal(err)
	}

	// preparing repositories
	ur, err := userRepository.New(gorm)
	if err != nil {
		log.Fatal(err)
	}

	er, err := exchangeRepository.New(gorm)
	if err != nil {
		log.Fatal(err)
	}

	// preparing services
	us := userService.New(ur)
	es := exchangeService.New(er, ur)

	// preparing handlers
	uh := userHandler.New(us, es)
	eh := exchangeHandler.New(es)
	handler := handlers.NewHandler(eh, uh)

	// create the server
	serverPort := fmt.Sprintf(":%s", cfg.WebServerPort)
	srv := &http.Server{
		Addr:    serverPort,
		Handler: handler,
	}

	// starting the server
	go func() {
		log.Printf("Server listening on %s\n", serverPort)
		if err := srv.ListenAndServe(); err != nil {
			log.Fatalf("server error: %v", err)
		}
	}()

	log.Printf("Server is running")

	// handle signals to graceful shutdown
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	log.Println("Shutting down server...")
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Shutdown error: %v", err)
	}

}
