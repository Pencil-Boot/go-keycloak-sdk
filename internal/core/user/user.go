package user

import "slices"

type User struct {
	id    string
	email string
	roles []string
}

func NewUser(id string, email string, roles []string) *User {
	return &User{
		id:    id,
		email: email,
		roles: roles,
	}
}

func (u *User) ID() string {
	return u.id
}

func (u *User) Email() string {
	return u.email
}

func (u *User) HasRole(role string) bool {
	return slices.Contains(u.roles, role)
}
