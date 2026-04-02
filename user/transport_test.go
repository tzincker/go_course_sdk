package user_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"testing"

	c "github.com/ncostamagna/go_http_client/client"
	userSdk "github.com/tzincker/go_course_sdk/user"
	"github.com/tzincker/gocourse_domain/domain"
)

var header http.Header
var sdk userSdk.Transport

func TestMain(m *testing.M) {
	header = http.Header{}
	header.Set("Content-Type", "application/json")
	sdk = userSdk.NewHttpClient("base-url", "")
	os.Exit(m.Run())
}

func TestGet_Response404(t *testing.T) {
	expectedErr := userSdk.ErrNotFound{Message: "user '1' doesn't exist"}

	err := c.AddMockups(&c.Mock{
		HTTPMethod:   http.MethodGet,
		RespHeaders:  header,
		URL:          "base-url/users/1",
		RespHTTPCode: 404,
		RespBody: fmt.Sprintf(`{
							"status": 404,
							"message": "%s"
						}`, expectedErr.Error()),
	})

	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}

	user, err := sdk.Get("1")
	if !errors.Is(err, expectedErr) {
		fmt.Println(expectedErr)
		fmt.Println(err)
		t.Errorf("expected nil, got %v", err)
	}

	if user != nil {
		t.Errorf("expected nil, got %v", user)
	}

}

func TestGet_Response500(t *testing.T) {
	expectedErr := errors.New("internal server error")

	err := c.AddMockups(&c.Mock{
		HTTPMethod:   http.MethodGet,
		RespHeaders:  header,
		URL:          "base-url/users/1",
		RespHTTPCode: 500,
		RespBody: fmt.Sprintf(`{
			"status":500,
			"message": "%s"
		}`, expectedErr.Error()),
	})

	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}

	user, err := sdk.Get("1")
	if err == nil || err.Error() != expectedErr.Error() {
		t.Errorf("expected error, got nil")
	}

	if user != nil {
		t.Errorf("expected nil, got %v", user)
	}
}

func TestGet_ResponseMarshalError(t *testing.T) {
	expectedErr := errors.New("unexpected end of JSON input")
	err := c.AddMockups(&c.Mock{
		HTTPMethod:   http.MethodGet,
		RespHeaders:  header,
		URL:          "base-url/users/1",
		RespHTTPCode: 200,
		RespBody:     `{`,
	})

	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}

	user, err := sdk.Get("1")
	if err == nil || err.Error() != expectedErr.Error() {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	if user != nil {
		t.Errorf("expected nil, got %v", user)
	}
}

func TestGet_ClientError(t *testing.T) {
	expectedErr := errors.New("client error")

	err := c.AddMockups(&c.Mock{
		HTTPMethod:   http.MethodGet,
		RespHeaders:  header,
		URL:          "base-url/users/1",
		RespHTTPCode: 400,
		Err:          expectedErr,
	})

	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}

	user, err := sdk.Get("1")
	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	if user != nil {
		t.Errorf("expected nil, got %v", user)
	}
}

func TestGet_ResponseSuccess(t *testing.T) {
	expectedUser := &domain.User{
		ID:        "1",
		FirstName: "Ayy",
		LastName:  "Lmao",
		Email:     "ayy@lmao.com",
		Phone:     "555-555-555",
	}
	expectedUserJSON, err := json.Marshal(expectedUser)
	if err != nil {
		t.Errorf("expected nil, got %s", expectedUserJSON)
	}

	err = c.AddMockups(&c.Mock{
		HTTPMethod:   http.MethodGet,
		RespHeaders:  header,
		URL:          "base-url/users/1",
		RespHTTPCode: 200,
		RespBody: fmt.Sprintf(`{
			"status": 200,
			"message": "success",
			"data": %s
		}`, expectedUserJSON),
	})

	user, err := sdk.Get("1")
	if err != nil {
		t.Errorf("expected nil  got %v", err)
	}

	if user == nil {
		t.Errorf("expected nil, got %v", user)
	}

	if user.ID != expectedUser.ID {
		t.Errorf("expected id %v, got %v", expectedUser.ID, user.ID)
	}

	if user.FirstName != expectedUser.FirstName {
		t.Errorf("expected first name %v, got %v", expectedUser.FirstName, user.FirstName)
	}

	if user.LastName != expectedUser.LastName {
		t.Errorf("expected last name %v, got %v", expectedUser.LastName, user.LastName)
	}

	if user.Email != expectedUser.Email {
		t.Errorf("expected email %v, got %v", expectedUser.Email, user.Email)
	}

	if user.Phone != expectedUser.Phone {
		t.Errorf("expected phone %v, got %v", expectedUser.Phone, user.Phone)
	}
}
