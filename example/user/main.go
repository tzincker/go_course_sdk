package main

import (
	"errors"
	"fmt"
	"os"

	userSdk "github.com/tzincker/go_course_sdk/user"
)

func main() {

	var id string = ""

	if len(os.Args) > 1 {
		id = os.Args[1]
	}

	userTrans := userSdk.NewHttpClient("http://localhost:8000", "")
	user, err := userTrans.Get(id)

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
