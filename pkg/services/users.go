package services

import (
	"context"
	"log"

	"github.com/danielomoding/sqlc-example/pkg/repositories"
	"github.com/google/uuid"
)

func CreateUsers(querier *repositories.Queries) {
	users := []struct{ name string }{
		{name: "omoding"}, {name: "akia"}, {name: "orody"}, {name: "natasha"},
	}

	for _, user := range users {
		id, err := querier.Createuser(context.Background(), user.name)
		if err != nil {
			log.Println("error adding users to the database:", err)
		}
		log.Println("this si the ID of the user:", id)
	}
}

func FetchAllUsers(queries *repositories.Queries) {
	users, err := queries.FetchAllUsers(context.Background())

	if err != nil {
		log.Println("error fetching all users:", err)
	}

	log.Println("Users are here:", users)

}

func FetchUserById(queries *repositories.Queries) {

	userId, err := uuid.Parse("2e548080-d373-4612-aa33-7434a99ab452")

	if err != nil {
		log.Println("error parsing  user id", err)
	}

	user, err := queries.FetchUserById(context.Background(), userId)

	if err != nil {
		log.Println("error fetching single user with", "Id:", userId, err)
	}

	log.Println("user fetched:", user)
}
