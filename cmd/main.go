package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/CODECZERO/project1/internal/env"
	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

/*
*first define sturct of
it on another file and then
use it in main.go file or where you want it
like for new server config
i have added api(full server config ), config of server,
db config and many more based on requirement

*
*
*
*
*/
func main() {

	if err:= godotenv.Load(); err!=nil{
		slog.Error("No env found\n", err)
	}
	
	ctx := context.Background()

	cfg := config{
		addr: ":8080",
		db: dbconfig{
			dsn: env.GetString("GOOSE_DBSTRING", ""),
		},
	}

	//database connection
	conn, err := pgx.Connect(ctx, cfg.db.dsn)

	if err != nil {
		panic(err)
	}
	
	defer conn.Close(ctx)
	slog.Info("Connected to database", "dsn", cfg.db.dsn)

	apik := api{
		config: cfg,
		db: conn,
	}
	log.Print("Server has started")

	if err := apik.run(apik.mount()); err != nil {
		fmt.Print("Server has fail to start")
		os.Exit(1)
	}

}
