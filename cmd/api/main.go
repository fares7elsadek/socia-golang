package main

import (

	"github.com/fares7elsadek/socia-golang/internal/env"
	"github.com/fares7elsadek/socia-golang/internal/logger"
	"github.com/joho/godotenv"
)

func main() {
	enviroment := env.GetString("APP_ENV", "development")
	logger := logger.New(enviroment)
	if err := godotenv.Load(); err != nil {
		logger.Error("Error loading enviroment varibles")
	}

	logger.Info("Starting application",
        "environment", enviroment,
    )

	cfg := config{
		addr: env.GetString("PORT" , ":5000"),
	}

	applicaiton := &application{
		config: cfg,
		logger: logger,
	}

	mux := applicaiton.mount()
	if err := applicaiton.run(mux) ; err != nil {
		panic(err)
	}
}