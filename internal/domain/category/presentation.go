package category

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	maximumIconLength        = 40
	maximumDescriptionLength = 120
)

var iconKeyPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Presentation is how clients show a category: an icon key from their shared
// catalog and a short description of the jobs it covers. Both are optional.
type Presentation struct {
	Icon        string
	Description string
}

func NewPresentation(icon, description string) (Presentation, error) {
	trimmedIcon := strings.TrimSpace(icon)
	if trimmedIcon != "" && (len(trimmedIcon) > maximumIconLength || !iconKeyPattern.MatchString(trimmedIcon)) {
		return Presentation{}, ErrInvalidIcon
	}
	trimmedDescription := strings.TrimSpace(description)
	if utf8.RuneCountInString(trimmedDescription) > maximumDescriptionLength {
		return Presentation{}, ErrDescriptionTooLong
	}
	return Presentation{Icon: trimmedIcon, Description: trimmedDescription}, nil
}
