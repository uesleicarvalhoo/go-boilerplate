package fixture

import (
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/jwt"
	"github.com/uesleicarvalhoo/go-boilerplate/pkg/uuid"
)

type ClaimsBuilder struct {
	userID uuid.ID
}

func AnyClaims() ClaimsBuilder {
	return ClaimsBuilder{
		userID: uuid.NextID(),
	}
}

func (b ClaimsBuilder) WithUserID(id uuid.ID) ClaimsBuilder {
	b.userID = id
	return b
}

func (b ClaimsBuilder) Build() jwt.Claims {
	return jwt.Claims{
		UserID: b.userID,
	}
}
