package main

import (
	"errors"
	"fmt"
	"os"

	courseSdk "github.com/tzincker/go_course_sdk/course"
)

func main() {

	var id string = ""

	if len(os.Args) > 1 {
		id = os.Args[1]
	}

	userTrans := courseSdk.NewHttpClient("http://localhost:8001", "")
	course, err := userTrans.Get(id)

	if err != nil {
		if _, ok := errors.AsType[courseSdk.ErrNotFound](err); ok {
			fmt.Println("Not found: ", err.Error())
			os.Exit(1)
		}
		fmt.Println("Internal Server Error: ", err.Error())
		os.Exit(1)
	}

	fmt.Println(course)
}
