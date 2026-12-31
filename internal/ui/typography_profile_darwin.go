//go:build darwin

package ui

func platformTypographyRole(role typographyRole) typographyRole {
	switch role.sizeName {
	case typographyArticleTitleSizeName, typographyArticleSummarySizeName:
		role.size++
	case typographyArticleMetadataSizeName:
		role.size += 0.5
	}
	return role
}
