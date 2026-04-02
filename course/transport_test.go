package course_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"testing"

	c "github.com/ncostamagna/go_http_client/client"
	courseSdk "github.com/tzincker/go_course_sdk/course"
	"github.com/tzincker/gocourse_domain/domain"
)

var header http.Header
var sdk courseSdk.Transport

func TestMain(m *testing.M) {
	header = http.Header{}
	header.Set("Content-Type", "application/json")
	sdk = courseSdk.NewHttpClient("base-url", "")
	os.Exit(m.Run())
}

func TestGet_Response404(t *testing.T) {
	expectedErr := courseSdk.ErrNotFound{Message: "course '1' doesn't exist"}

	err := c.AddMockups(&c.Mock{
		HTTPMethod:   http.MethodGet,
		RespHeaders:  header,
		URL:          "base-url/courses/1",
		RespHTTPCode: 404,
		RespBody: fmt.Sprintf(`{
							"status": 404,
							"message": "%s"
						}`, expectedErr.Error()),
	})

	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}

	course, err := sdk.Get("1")
	if !errors.Is(err, expectedErr) {
		fmt.Println(expectedErr)
		fmt.Println(err)
		t.Errorf("expected nil, got %v", err)
	}

	if course != nil {
		t.Errorf("expected nil, got %v", course)
	}

}

func TestGet_Response500(t *testing.T) {
	expectedErr := errors.New("internal server error")

	err := c.AddMockups(&c.Mock{
		HTTPMethod:   http.MethodGet,
		RespHeaders:  header,
		URL:          "base-url/courses/1",
		RespHTTPCode: 500,
		RespBody: fmt.Sprintf(`{
			"status":500,
			"message": "%s"
		}`, expectedErr.Error()),
	})

	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}

	course, err := sdk.Get("1")
	if err == nil || err.Error() != expectedErr.Error() {
		t.Errorf("expected error, got nil")
	}

	if course != nil {
		t.Errorf("expected nil, got %v", course)
	}
}

func TestGet_ResponseMarshalError(t *testing.T) {
	expectedErr := errors.New("unexpected end of JSON input")
	err := c.AddMockups(&c.Mock{
		HTTPMethod:   http.MethodGet,
		RespHeaders:  header,
		URL:          "base-url/courses/1",
		RespHTTPCode: 200,
		RespBody:     `{`,
	})

	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}

	course, err := sdk.Get("1")
	if err == nil || err.Error() != expectedErr.Error() {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	if course != nil {
		t.Errorf("expected nil, got %v", course)
	}
}

func TestGet_ClientError(t *testing.T) {
	expectedErr := errors.New("client error")

	err := c.AddMockups(&c.Mock{
		HTTPMethod:   http.MethodGet,
		RespHeaders:  header,
		URL:          "base-url/courses/1",
		RespHTTPCode: 400,
		Err:          expectedErr,
	})

	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}

	course, err := sdk.Get("1")
	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	if course != nil {
		t.Errorf("expected nil, got %v", course)
	}
}

func TestGet_ResponseSuccess(t *testing.T) {
	expectedCourse := &domain.Course{
		ID:   "1",
		Name: "Course 1",
	}
	expectedCourseJSON, err := json.Marshal(expectedCourse)
	if err != nil {
		t.Errorf("expected nil, got %s", expectedCourseJSON)
	}

	err = c.AddMockups(&c.Mock{
		HTTPMethod:   http.MethodGet,
		RespHeaders:  header,
		URL:          "base-url/courses/1",
		RespHTTPCode: 200,
		RespBody: fmt.Sprintf(`{
			"status": 200,
			"message": "success",
			"data": %s
		}`, expectedCourseJSON),
	})

	course, err := sdk.Get("1")
	if err != nil {
		t.Errorf("expected nil  got %v", err)
	}

	if course == nil {
		t.Errorf("expected nil, got %v", course)
	}

	if course.ID != expectedCourse.ID {
		t.Errorf("expected id %v, got %v", expectedCourse.ID, course.ID)
	}

	if course.Name != expectedCourse.Name {
		t.Errorf("expected name %v, got %v", expectedCourse.Name, course.Name)
	}
}
