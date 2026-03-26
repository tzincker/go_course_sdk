package main

import (
	"errors"
	"fmt"
	"os"

	userSdk "github.com/tzincker/go_course_sdk/user"
)

func main() {
	userTrans := userSdk.NewHttpClient("http://localhost:8000", "")
	user, err := userTrans.Get("8c7b134a-ef28-47b5-add5-97d327ea8b14")

	if err != nil {
		if _, ok := errors.AsType[userSdk.ErrNotFound](err); ok {
			fmt.Println("Not found: ", err.Error())
			os.Exit(1)
		}
		fmt.Println("Internal Server Error: ", err.Error())
		os.Exit(1)
	}

	fmt.Println(user)
}
