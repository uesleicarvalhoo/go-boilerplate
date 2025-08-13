package jwt

import "github.com/uesleicarvalhoo/go-boilerplate/pkg/uuid"

type Claims struct {
	UserID uuid.ID `json:"userId"`
}
