package app

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/pkg/errors"
	cfg "github.com/review_service/deployment/cfg"
	"github.com/review_service/internal/adapters/storage/postgres"
	"github.com/review_service/internal/cases"
	httpport "github.com/review_service/internal/ports/http"
)

func Run() error {
	config := cfg.NewConfig()

	ctx := context.Background()

	client, err := postgres.NewPgxClient(ctx, config.PostgresDSN())
	if err != nil {
		return errors.Wrap(err, "failed to connect to db")
	}
	defer client.Close()

	pool := client.Pool()

	teamRepo, err := postgres.NewTeamRepo(pool)
	if err != nil {
		return errors.Wrap(err, "failed to create team repo")
	}

	userRepo, err := postgres.NewUesrRepo(pool)
	if err != nil {
		return errors.Wrap(err, "failed to create user repo")
	}

	userAssignmentRepo, err := postgres.NewUserAssignmentRepo(pool)
	if err != nil {
		return errors.Wrap(err, "failed to create user assignment repo")
	}

	prRepo, err := postgres.NewPrRepo(pool)
	if err != nil {
		return errors.Wrap(err, "failed to create pr repo")
	}

	teamService, err := cases.NewTeamService(teamRepo)
	if err != nil {

		return errors.Wrap(err, "failed to init team service")
	}

	userService, err := cases.NewUSerService(userRepo)
	if err != nil {
		return errors.Wrap(err, "failed to init user service")
	}

	userAssignmentService, err := cases.NewUserAssignmentService(userAssignmentRepo)
	if err != nil {
		return errors.Wrap(err, "failed to init user assignment service")
	}

	prService, err := cases.NewPRService(prRepo, teamRepo)
	if err != nil {
		return errors.Wrap(err, "failed to init pr service")
	}

	teamHandler, err := httpport.NewTeamHandler(teamService)
	if err != nil {
		return errors.Wrap(err, "failed to create team handler")
	}

	userHandler, err := httpport.NewUserHandler(userService)
	if err != nil {
		return errors.Wrap(err, "failed to create user handler")
	}

	userAssignmentHandler, err := httpport.NewUserAssignmentHandler(userAssignmentService)
	if err != nil {
		return errors.Wrap(err, "failed to create user assignment handler")
	}

	prHandler, err := httpport.NewPRHandler(prService)
	if err != nil {
		return errors.Wrap(err, "failed to create pr handler")
	}

	server, err := httpport.NewServer(teamHandler, userHandler, userAssignmentHandler, prHandler)
	if err != nil {
		return errors.Wrap(err, "failed to create server")
	}

	go func() {
		log.Printf("starting server on %s", config.HTTPAddr)
		if err := server.Start(config.HTTPAddr); err != nil {
			log.Fatalf("server failed: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("shutting down...")

	time.Sleep(1 * time.Second)
	return nil
}
