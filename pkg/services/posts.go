package services

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/danielomoding/sqlc-example/pkg/repositories"
	"github.com/google/uuid"
)

func CreatePost(querier *repositories.Queries) {
	userId, err := uuid.Parse("2e548080-d373-4612-aa33-7434a99ab452")
	posts := []struct{ content string }{
		{content: "This is my first post"},
		{content: "This is my second post"},
		{content: "This is my third post"},
	}

	for _, post := range posts {
		err = querier.CreatePost(context.Background(), repositories.CreatePostParams{
			Content: post.content,
			UserID:  userId,
		})

		if err != nil {
			log.Println("Error inserting post into database:", err)
		}
	}
}

func FetchPostsByUserId(queries *repositories.Queries) {
	userId, _ := uuid.Parse("2e548080-d373-4612-aa33-7434a99ab452")

	posts, err := queries.FetchPostsByUserId(context.Background(), userId)

	if err != nil {
		log.Println("Error fetching users posts:", err)
		return
	}

	log.Println("users posts:", posts)
}

func UpdatePostMetadata(queries *repositories.Queries) {
	projectId, _ := uuid.Parse("e0ad6265-bd2e-4b37-ba40-873ca7c4542c")

	votes := map[string]any{
		"count":      34,
		"updated_at": time.Now(),
	}

	metadata := map[string]any{
		"color":    "red",
		"votes":    votes,
		"promoted": false,
		"featured": true,
	}

	b, err := json.Marshal(metadata)

	if err != nil {
		log.Println("Failed to convert the metadata to bytes:", err)
		return
	}

	err = queries.AddMetadata(context.Background(), repositories.AddMetadataParams{
		ID:       projectId,
		Metadata: b,
	})

	if err != nil {
		log.Println("Failed to add metadata:", err)
		return
	}
}

func FetchPostsByMetadata(queries *repositories.Queries) {

	m, err := json.Marshal(map[string]any{"featured": true})

	if err != nil {
		log.Println("Failed to convert the metadata to bytes:", err)
		return
	}

	posts, err := queries.FeaturedPostsByMetadata(context.Background(), m)

	if err != nil {
		log.Println("Error fetching the posts with spefic metadata", err)
	}

	log.Println("posts: with metadata", posts)
}
