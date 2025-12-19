package main

import (
	"fmt"
	"go-todo-list/config"
	"go-todo-list/db"
	"go-todo-list/model"
	"go-todo-list/router"
	"net/http"

	"github.com/danielgtaylor/huma/v2/humacli"
	"github.com/rs/zerolog/log"

	_ "github.com/danielgtaylor/huma/v2/formats/cbor"
)

func main() {
	config.InitConfig()
	db.InitDb()
	db.LoadTasks()

	// Create a CLI app which takes a port option.
	cli := humacli.New(func(hooks humacli.Hooks, options *model.Options) {
		// Create a new router.
		r, err := router.RegisterRoutes()
		if err != nil {
			log.Fatal().Msgf("failed to register routes: %v", err)
		}

		// Tell the CLI how to start your router.
		hooks.OnStart(func() {
			log.Info().Msgf("Listening on port %d", options.Port)
			http.ListenAndServe(fmt.Sprintf(":%d", options.Port), r)
		})
	})

	// Run the CLI. When passed no commands, it starts the server.
	cli.Run()
}
