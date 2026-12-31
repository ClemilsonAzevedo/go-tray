//go:build !darwin

package ui

func platformTypographyRole(role typographyRole) typographyRole {
	return role
}
