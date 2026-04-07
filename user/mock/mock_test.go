package mock

import (
	"testing"

	"github.com/tzincker/go_course_sdk/user"
)

func TestMock_User(t *testing.T) {
	t.Run("test course mock", func(t *testing.T) {
		var _ user.Transport = (*UserSdkMock)(nil)
	})
}
