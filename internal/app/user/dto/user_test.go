package dto_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto"
	"github.com/uesleicarvalhoo/go-boilerplate/internal/app/user/dto/fixture"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/uuid"
	"github.com/uesleicarvalhoo/go-boilerplate/user"
	fixtureUser "github.com/uesleicarvalhoo/go-boilerplate/user/fixture"
)

func TestFromDomain(t *testing.T) {
	t.Parallel()

	id := uuid.NextID()
	userBuilder := fixtureUser.AnyUser().
		WithID(id).
		WithName("Ueslei Carvalho").
		WithEmail("ueslei@email.com").
		WithActive(true)

	dtoBuilder := fixture.AnyUser().
		WithID(id).
		WithName("Ueslei Carvalho").
		WithEmail("ueslei@email.com").
		WithActive(true)

	tests := []struct {
		about    string
		user     user.User
		expected dto.User
	}{
		{
			about:    "when everything is fine",
			user:     userBuilder.Build(),
			expected: dtoBuilder.Build(),
		},
	}

	for _, tc := range tests {
		tc := tc

		t.Run(tc.about, func(t *testing.T) {
			// Arrange

			// Action
			got := dto.FromDomain(tc.user)

			// Assert
			assert.Equal(t, tc.expected, got)
		})
	}
}
