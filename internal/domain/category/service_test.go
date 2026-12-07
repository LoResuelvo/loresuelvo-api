package category_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/LoResuelvo/loresuelvo-api/internal/domain/audit"
	"github.com/LoResuelvo/loresuelvo-api/internal/domain/category"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCreateCategoryStoresCategoryAndAuditEventInOneUnitOfWork(t *testing.T) {
	service, unit, finder, store := newCategoryServiceForTest()
	expected := &category.Category{ID: 17, Name: "Plomería", NormalizedName: "plomería", Enabled: true, Version: 1}
	finder.On("FindOperatorIDByAuthID", mock.Anything, "auth0|supervisor").Return(31, nil).Once()
	expectCategoryTransaction(unit, store)
	store.On("SaveCategory", mock.Anything, mock.MatchedBy(func(toSave category.Category) bool {
		return toSave.Name == expected.Name && toSave.NormalizedName == expected.NormalizedName
	})).Return(expected, nil).Once()
	store.On("SaveAuditEvent", mock.Anything, mock.MatchedBy(func(event *audit.Event) bool {
		return event != nil && event.OperatorID() == 31 && event.Action() == audit.ActionCreate &&
			event.ResourceType() == "category" && event.ResourceID() == "17" &&
			event.Result() == audit.ResultSucceeded && event.CorrelationID() == "request-123" &&
			event.OccurredOn().Equal(time.Date(2026, 8, 15, 17, 0, 0, 0, time.UTC)) &&
			event.OccurredOn().Location() == time.UTC
	})).Return(nil).Once()

	created, err := service.CreateCategory(context.Background(), category.Draft{Name: "  Plomería  "}, "auth0|supervisor", "request-123")

	require.NoError(t, err)
	assert.Equal(t, expected, created)
	finder.AssertExpectations(t)
	unit.AssertExpectations(t)
	store.AssertExpectations(t)
}

func TestCreateCategoryRejectsInvalidNameBeforeOperatorLookupOrTransaction(t *testing.T) {
	for _, testCase := range []struct {
		name     string
		expected error
	}{
		{"   ", category.ErrNameRequired},
		{strings.Repeat("a", 101), category.ErrNameTooLong},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			service, unit, finder, _ := newCategoryServiceForTest()
			created, err := service.CreateCategory(context.Background(), category.Draft{Name: testCase.name}, "auth0|supervisor", "request-123")
			assert.ErrorIs(t, err, testCase.expected)
			assert.Nil(t, created)
			finder.AssertNotCalled(t, "FindOperatorIDByAuthID", mock.Anything, mock.Anything)
			unit.AssertNotCalled(t, "Execute", mock.Anything, mock.Anything)
		})
	}
}

func TestCreateCategoryDoesNotStartTransactionWhenOperatorCannotBeResolved(t *testing.T) {
	service, unit, finder, _ := newCategoryServiceForTest()
	operatorErr := errors.New("operator unavailable")
	finder.On("FindOperatorIDByAuthID", mock.Anything, "auth0|supervisor").Return(0, operatorErr).Once()
	created, err := service.CreateCategory(context.Background(), category.Draft{Name: "Plomería"}, "auth0|supervisor", "request-123")
	assert.ErrorIs(t, err, operatorErr)
	assert.Nil(t, created)
	finder.AssertExpectations(t)
	unit.AssertNotCalled(t, "Execute", mock.Anything, mock.Anything)
}

func TestCreateCategoryPropagatesDuplicateErrorWithoutSavingAudit(t *testing.T) {
	service, unit, finder, store := newCategoryServiceForTest()
	finder.On("FindOperatorIDByAuthID", mock.Anything, "auth0|supervisor").Return(31, nil).Once()
	expectCategoryTransaction(unit, store)
	store.On("SaveCategory", mock.Anything, mock.Anything).Return((*category.Category)(nil), category.ErrAlreadyExists).Once()
	created, err := service.CreateCategory(context.Background(), category.Draft{Name: "PLOMERÍA"}, "auth0|supervisor", "request-123")
	assert.ErrorIs(t, err, category.ErrAlreadyExists)
	assert.Nil(t, created)
	store.AssertNotCalled(t, "SaveAuditEvent", mock.Anything, mock.Anything)
	finder.AssertExpectations(t)
	unit.AssertExpectations(t)
	store.AssertExpectations(t)
}

func TestCreateCategoryWrapsStorageErrorWithoutSavingAudit(t *testing.T) {
	service, unit, finder, store := newCategoryServiceForTest()
	storageErr := errors.New("category storage unavailable")
	finder.On("FindOperatorIDByAuthID", mock.Anything, "auth0|supervisor").Return(31, nil).Once()
	expectCategoryTransaction(unit, store)
	store.On("SaveCategory", mock.Anything, mock.Anything).Return((*category.Category)(nil), storageErr).Once()
	created, err := service.CreateCategory(context.Background(), category.Draft{Name: "Plomería"}, "auth0|supervisor", "request-123")
	assert.ErrorIs(t, err, storageErr)
	assert.Nil(t, created)
	store.AssertNotCalled(t, "SaveAuditEvent", mock.Anything, mock.Anything)
	finder.AssertExpectations(t)
	unit.AssertExpectations(t)
	store.AssertExpectations(t)
}

func TestCreateCategoryReturnsAuditErrorFromUnitOfWork(t *testing.T) {
	service, unit, finder, store := newCategoryServiceForTest()
	auditErr := errors.New("audit storage unavailable")
	finder.On("FindOperatorIDByAuthID", mock.Anything, "auth0|supervisor").Return(31, nil).Once()
	expectCategoryTransaction(unit, store)
	store.On("SaveCategory", mock.Anything, mock.Anything).Return(&category.Category{ID: 17}, nil).Once()
	store.On("SaveAuditEvent", mock.Anything, mock.Anything).Return(auditErr).Once()
	created, err := service.CreateCategory(context.Background(), category.Draft{Name: "Plomería"}, "auth0|supervisor", "request-123")
	assert.ErrorIs(t, err, auditErr)
	assert.Nil(t, created)
	finder.AssertExpectations(t)
	unit.AssertExpectations(t)
	store.AssertExpectations(t)
}

func TestListCategoriesReturnsRepositoryCategories(t *testing.T) {
	expected := []category.Category{
		{ID: 1, Name: "Electricidad", NormalizedName: "electricidad", Enabled: true, Version: 1},
		{ID: 2, Name: "Plomería", NormalizedName: "plomería", Enabled: true, Version: 1},
	}
	repository := new(categoryRepositoryMock)
	repository.On("ListAll").Return(expected, nil).Once()
	service := category.NewService(repository, nil, nil, nil, nil)
	categories, err := service.ListCategories()
	require.NoError(t, err)
	assert.Equal(t, expected, categories)
	repository.AssertExpectations(t)
}

func TestListCategoriesReturnsEmptyCollection(t *testing.T) {
	repository := new(categoryRepositoryMock)
	repository.On("ListAll").Return([]category.Category{}, nil).Once()
	service := category.NewService(repository, nil, nil, nil, nil)
	categories, err := service.ListCategories()
	require.NoError(t, err)
	assert.Empty(t, categories)
	assert.NotNil(t, categories)
	repository.AssertExpectations(t)
}

func TestListCategoriesWrapsRepositoryError(t *testing.T) {
	repositoryError := errors.New("repository unavailable")
	repository := new(categoryRepositoryMock)
	repository.On("ListAll").Return(([]category.Category)(nil), repositoryError).Once()
	service := category.NewService(repository, nil, nil, nil, nil)
	categories, err := service.ListCategories()
	assert.ErrorIs(t, err, repositoryError)
	assert.Nil(t, categories)
	repository.AssertExpectations(t)
}

func TestEditCategoryNoOpDoesNotWriteOrAudit(t *testing.T) {
	service, unit, finder, store := newCategoryServiceForTest()
	finder.On("FindOperatorIDByAuthID", mock.Anything, "auth0|supervisor").Return(31, nil).Once()
	expectCategoryTransaction(unit, store)
	current := &category.Category{ID: 17, Name: "Plomería", NormalizedName: "plomería", Enabled: true, Version: 1}
	store.On("FindCategory", mock.Anything, 17).Return(current, nil).Once()
	result, err := service.EditCategory(context.Background(), 17, category.Edit{ExpectedVersion: 1, Name: new("Plomería"), Enabled: new(true)}, "auth0|supervisor", "request-123")
	require.NoError(t, err)
	assert.Equal(t, 1, result.Version)
	store.AssertNotCalled(t, "SaveCategory", mock.Anything, mock.Anything)
	store.AssertNotCalled(t, "SaveAuditEvent", mock.Anything, mock.Anything)
	store.AssertExpectations(t)
}

func TestEditCategoryChecksFreshImpactAndDoesNotPartiallyRename(t *testing.T) {
	service, unit, finder, store := newCategoryServiceForTest()
	finder.On("FindOperatorIDByAuthID", mock.Anything, "auth0|supervisor").Return(31, nil).Once()
	expectCategoryTransaction(unit, store)
	current := &category.Category{ID: 17, Name: "Plomería", NormalizedName: "plomería", Enabled: true, Version: 1}
	store.On("FindCategory", mock.Anything, 17).Return(current, nil).Once()
	store.On("FindImpact", mock.Anything, 17, mock.Anything).Return(&category.Impact{Counts: category.ImpactCounts{AwaitingPaymentOrders: 1}}, nil).Once()
	result, err := service.EditCategory(context.Background(), 17, category.Edit{ExpectedVersion: 1, Name: new("Instalaciones"), Enabled: new(false), Reason: "Retirar oferta"}, "auth0|supervisor", "request-123")
	assert.ErrorIs(t, err, category.ErrConfirmationRequired)
	assert.Nil(t, result)
	assert.Equal(t, "Plomería", current.Name)
	store.AssertNotCalled(t, "SaveCategory", mock.Anything, mock.Anything)
	store.AssertExpectations(t)
}

func TestEditCategoryAuditsCombinedEditOnceWithoutNameHistory(t *testing.T) {
	service, unit, finder, store := newCategoryServiceForTest()
	finder.On("FindOperatorIDByAuthID", mock.Anything, "auth0|supervisor").Return(31, nil).Once()
	expectCategoryTransaction(unit, store)
	current := &category.Category{ID: 17, Name: "Plomería", NormalizedName: "plomería", Enabled: true, Version: 1}
	store.On("FindCategory", mock.Anything, 17).Return(current, nil).Once()
	store.On("FindImpact", mock.Anything, 17, mock.Anything).Return(&category.Impact{}, nil).Once()
	expected := &category.Category{ID: 17, Name: "Instalaciones", NormalizedName: "instalaciones", Enabled: false, Version: 2}
	store.On("SaveCategory", mock.Anything, *expected).Return(expected, nil).Once()
	store.On("SaveAuditEvent", mock.Anything, mock.MatchedBy(func(event *audit.Event) bool {
		return event.Action() == audit.ActionExecute && event.ResourceID() == "17" && event.OperatorID() == 31 && event.Reason() == nil && event.StateChange().Field() == "enabled" && event.StateChange().From() == "enabled" && event.StateChange().To() == "disabled"
	})).Return(nil).Once()
	result, err := service.EditCategory(context.Background(), 17, category.Edit{ExpectedVersion: 1, Name: new("Instalaciones"), Enabled: new(false)}, "auth0|supervisor", "request-123")
	require.NoError(t, err)
	assert.Equal(t, expected, result)
	store.AssertExpectations(t)
}

func TestEditCategoryDoesNotTreatImpactFailureAsZero(t *testing.T) {
	service, unit, finder, store := newCategoryServiceForTest()
	finder.On("FindOperatorIDByAuthID", mock.Anything, "auth0|supervisor").Return(31, nil).Once()
	expectCategoryTransaction(unit, store)
	store.On("FindCategory", mock.Anything, 17).Return(&category.Category{ID: 17, Enabled: true, Version: 1}, nil).Once()
	failure := errors.New("impact unavailable")
	store.On("FindImpact", mock.Anything, 17, mock.Anything).Return((*category.Impact)(nil), failure).Once()
	result, err := service.EditCategory(context.Background(), 17, category.Edit{ExpectedVersion: 1, Enabled: new(false), Reason: "Retirar oferta"}, "auth0|supervisor", "request-123")
	assert.ErrorIs(t, err, failure)
	assert.Nil(t, result)
	store.AssertNotCalled(t, "SaveCategory", mock.Anything, mock.Anything)
	store.AssertExpectations(t)
}
