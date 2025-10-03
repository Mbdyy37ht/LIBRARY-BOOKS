package category

import (
	"strings"
)

type Category struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description,omitempty"`
}

// Business logic methods
func (c *Category) IsValid() bool {
	return c.Name != "" && c.Slug != ""
}

func (c *Category) GenerateSlug() {
	// Convert to lowercase and replace spaces with hyphens
	c.Slug = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(c.Name), " ", "-"))
	// Remove special characters (simple version)
	c.Slug = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			return r
		}
		return -1
	}, c.Slug)
}
