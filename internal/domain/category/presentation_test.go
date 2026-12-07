package category_test

import (
	"strings"
	"testing"

	"github.com/LoResuelvo/loresuelvo-api/internal/domain/category"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPresentationTrimsIconAndDescription(t *testing.T) {
	presentation, err := category.NewPresentation("  paint-roller ", "  Paredes, techos y humedad  ")

	require.NoError(t, err)
	assert.Equal(t, category.Presentation{Icon: "paint-roller", Description: "Paredes, techos y humedad"}, presentation)
}

func TestNewPresentationAcceptsEmptyValues(t *testing.T) {
	presentation, err := category.NewPresentation("", "")

	require.NoError(t, err)
	assert.Equal(t, category.Presentation{}, presentation)
}

func TestNewPresentationRejectsIconsOutsideTheKeyFormat(t *testing.T) {
	for _, icon := range []string{"Paint Roller", "flame!", "-flame", strings.Repeat("a", 41)} {
		_, err := category.NewPresentation(icon, "")

		assert.ErrorIs(t, err, category.ErrInvalidIcon, icon)
	}
}

func TestNewPresentationRejectsLongDescriptions(t *testing.T) {
	_, err := category.NewPresentation("flame", strings.Repeat("ñ", 121))

	assert.ErrorIs(t, err, category.ErrDescriptionTooLong)
}
