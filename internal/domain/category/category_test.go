package category_test

import (
	"strings"
	"testing"

	"github.com/LoResuelvo/loresuelvo-api/internal/domain/category"
	"github.com/stretchr/testify/assert"
)

func TestCategoryCanBeCreatedWithValidName(t *testing.T) {
	createdCategory, err := category.New("Plomería")

	assert.NoError(t, err)
	assert.Equal(t, "Plomería", createdCategory.Name)
	assert.Equal(t, "plomería", createdCategory.NormalizedName)
}

func TestCategoryTrimsName(t *testing.T) {
	createdCategory, err := category.New("  Plomería  ")

	assert.NoError(t, err)
	assert.Equal(t, "Plomería", createdCategory.Name)
	assert.Equal(t, "plomería", createdCategory.NormalizedName)
}

func TestCategoryReturnsErrorWhenNameIsEmpty(t *testing.T) {
	createdCategory, err := category.New("   ")

	assert.ErrorIs(t, err, category.ErrNameRequired)
	assert.Nil(t, createdCategory)
}

func TestCategoryReturnsErrorWhenNameExceedsMaximumLength(t *testing.T) {
	createdCategory, err := category.New(strings.Repeat("ñ", 101))

	assert.ErrorIs(t, err, category.ErrNameTooLong)
	assert.Nil(t, createdCategory)
}

func TestCategoryAcceptsOneHundredUnicodeCharacters(t *testing.T) {
	name := strings.Repeat("ñ", 100)

	createdCategory, err := category.New(name)

	assert.NoError(t, err)
	assert.Equal(t, name, createdCategory.Name)
}

func TestCategoryNewInitializesAvailability(t *testing.T) {
	created, err := category.New("Plomería")
	assert.NoError(t, err)
	assert.True(t, created.Enabled)
	assert.Equal(t, 1, created.Version)
}

func TestCategoryEditPreservesNoOpVersion(t *testing.T) {
	current, _ := category.New("Plomería")
	changed, err := current.Edit(category.Edit{ExpectedVersion: 1, Name: new("Plomería"), Enabled: new(true)}, false)
	assert.NoError(t, err)
	assert.False(t, changed)
	assert.Equal(t, 1, current.Version)
}

func TestCategoryEditRequiresFreshVersion(t *testing.T) {
	current, _ := category.New("Plomería")
	_, err := current.Edit(category.Edit{ExpectedVersion: 2, Name: new("Electricidad")}, false)
	assert.ErrorIs(t, err, category.ErrVersionConflict)
	assert.Equal(t, "Plomería", current.Name)
}

func TestCategoryEditRequiresConfirmationWithoutPartialRename(t *testing.T) {
	current, _ := category.New("Plomería")
	_, err := current.Edit(category.Edit{ExpectedVersion: 1, Name: new("Electricidad"), Enabled: new(false), Reason: "Retirar oferta"}, true)
	assert.ErrorIs(t, err, category.ErrConfirmationRequired)
	assert.Equal(t, "Plomería", current.Name)
	assert.True(t, current.Enabled)
}

func TestCategoryEditValidatesReasonAndBusinessFields(t *testing.T) {
	for _, testCase := range []struct {
		edit     category.Edit
		expected error
	}{
		{category.Edit{ExpectedVersion: 1}, category.ErrNoChanges},
		{category.Edit{Name: new("Plomería")}, category.ErrVersionRequired},
		{category.Edit{ExpectedVersion: 1, Enabled: new(false), Reason: strings.Repeat("ñ", 251)}, category.ErrInvalidReason},
		{category.Edit{ExpectedVersion: 1, Enabled: new(false), Reason: "line\nbreak"}, category.ErrInvalidReason},
		{category.Edit{ExpectedVersion: 1, Enabled: new(false), Reason: "   "}, category.ErrInvalidReason},
	} {
		current, err := category.New("Plomería")
		assert.NoError(t, err)
		changed, err := current.Edit(testCase.edit, false)
		assert.ErrorIs(t, err, testCase.expected)
		assert.False(t, changed)
		assert.True(t, current.Enabled)
		assert.Equal(t, 1, current.Version)
	}
}

func TestCategoryAvailabilityChangesWithoutReason(t *testing.T) {
	current, err := category.New("Plomería")
	assert.NoError(t, err)
	for _, enabled := range []bool{false, true} {
		changed, err := current.Edit(category.Edit{ExpectedVersion: current.Version, Enabled: &enabled}, false)
		assert.NoError(t, err)
		assert.True(t, changed)
		assert.Equal(t, enabled, current.Enabled)
	}
}

func TestCategoryFromDraftKeepsPresentation(t *testing.T) {
	created, err := category.FromDraft(category.Draft{Name: "Gas", Icon: "flame", Description: "Calefones y cocinas"})

	assert.NoError(t, err)
	assert.Equal(t, "Gas", created.Name)
	assert.Equal(t, category.Presentation{Icon: "flame", Description: "Calefones y cocinas"}, created.Presentation)
}

func TestCategoryFromDraftRejectsInvalidIcon(t *testing.T) {
	_, err := category.FromDraft(category.Draft{Name: "Gas", Icon: "Flame Icon"})

	assert.ErrorIs(t, err, category.ErrInvalidIcon)
}

func TestCategoryEditChangesOnlyTheIcon(t *testing.T) {
	current, _ := category.FromDraft(category.Draft{Name: "Gas", Icon: "flame", Description: "Calefones"})

	changed, err := current.Edit(category.Edit{ExpectedVersion: 1, Icon: new("fan")}, false)

	assert.NoError(t, err)
	assert.True(t, changed)
	assert.Equal(t, 2, current.Version)
	assert.Equal(t, category.Presentation{Icon: "fan", Description: "Calefones"}, current.Presentation)
}

func TestCategoryEditKeepsVersionWhenPresentationIsUnchanged(t *testing.T) {
	current, _ := category.FromDraft(category.Draft{Name: "Gas", Icon: "flame", Description: "Calefones"})

	changed, err := current.Edit(category.Edit{ExpectedVersion: 1, Icon: new("flame"), Description: new(" Calefones ")}, false)

	assert.NoError(t, err)
	assert.False(t, changed)
	assert.Equal(t, 1, current.Version)
}

func TestCategoryEditRejectsLongDescriptionWithoutChanges(t *testing.T) {
	current, _ := category.New("Gas")

	_, err := current.Edit(category.Edit{ExpectedVersion: 1, Description: new(strings.Repeat("a", 121))}, false)

	assert.ErrorIs(t, err, category.ErrDescriptionTooLong)
	assert.Empty(t, current.Description)
}
