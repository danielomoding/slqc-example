package main

import (
	"context"
	"log"
	"os"

	"github.com/danielomoding/sqlc-example/pkg/repositories"
	"github.com/danielomoding/sqlc-example/pkg/services"

	// "github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/joho/godotenv/autoload"
)

func main() {

	pool, err := pgxpool.New(context.Background(), os.Getenv("GOOSE_DBSTRING"))

	if err != nil {
		log.Println("Error connecting to db:", err)
		os.Exit(1)
	}

	if err = pool.Ping(context.Background()); err != nil {
		log.Println("Failed to reach database:", err)
		os.Exit(1)
	}

	queries := repositories.New(pool)

	// inserting users to the database example
	// services.CreateUsers(queries)

	// fetch all users example;
	// services.FetchAllUsers(queries)

	// fetch a single user using the ID;
	// services.FetchUserById(queries)

	// create many posts;
	// services.CreatePost(queries)

	// fetch single users posts;
	// services.FetchPostsByUserId(queries)

	// update the metadata of a post;
	services.UpdatePostMetadata(queries)

	// fetch posts using metadata;
	services.FetchPostsByMetadata(queries)
}
