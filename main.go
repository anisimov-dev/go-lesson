package main

import (
	"fmt"
	"go-lesson/users"
)

func main() {
	servce := users.NewService()

	u1 := &users.User{ID: "1", Name: "Alice"}
	u2 := &users.User{ID: "2", Name: "Jon"}

	if _, err := servce.CreateUser(u1); err != nil {
		fmt.Println("Error: ", err)
	}

	if _, err := servce.CreateUser(u2); err != nil {
		fmt.Println("Error: ", err)
	}

	fmt.Println("====== Users ======")
	servce.DumpJSON()

	fmt.Println("\nGet user 1")
	u, err := servce.GetUser("1")

	if err != nil {
		fmt.Println("Error: ", err)
	} else {
		fmt.Println("User: %+v", u)
	}

	fmt.Println("\n Delete user")
	if err := servce.DeleteUser("2"); err != nil {
		fmt.Println("Delete error: ", err)
	} else {
		fmt.Println("Deletes  user 2")
	}

	fmt.Println("\n After Delete")
	servce.DumpJSON()
}
