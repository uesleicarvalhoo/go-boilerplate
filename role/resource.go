package role

type Resource string

const (
	ResourceMe        Resource = "me"
	ResourceUser      Resource = "user"
)

func (r Resource) IsValid() bool {
	switch r {
	case ResourceUser, ResourceMe:
		return true
	default:
		return false
	}
}
