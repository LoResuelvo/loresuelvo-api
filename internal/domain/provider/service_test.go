package provider_test

import (
	"context"
	"errors"
	"testing"

	"github.com/LoResuelvo/loresuelvo-api/internal/domain/category"
	coveragezone "github.com/LoResuelvo/loresuelvo-api/internal/domain/coverage_zone"
	filedomain "github.com/LoResuelvo/loresuelvo-api/internal/domain/file"
	"github.com/LoResuelvo/loresuelvo-api/internal/domain/provider"
	"github.com/LoResuelvo/loresuelvo-api/internal/domain/user"
	"github.com/LoResuelvo/loresuelvo-api/internal/domain/validator"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type providerRepositoryMock struct {
	savedProvider          provider.Provider
	providersByCategoryID  map[int][]provider.Provider
	requestedCategoryID    int
	saveCalled             bool
	findByCategoryIDCalled bool
	existsByEmailValue     bool
	findByEmailCalled      bool
	saveErr                error
	saveID                 int
	findByCategoryIDErr    error
	providerByID           *provider.Provider
	findProviderByIDErr    error
	requestedProviderID    int
}

type categoryFinderMock struct {
	categories []category.Category
}

type coverageZoneFinderMock struct {
	zonesByID        map[int]coveragezone.CoverageZone
	errorsByID       map[int]error
	requestedZoneIDs []int
}

type profilePhotoValidatorMock struct {
	err                    error
	validatedAuthID        string
	validatedFileID        string
	resolvedFileIDs        []string
	profilePhotoURLsByFile map[string]string
	resolveErr             error
}

func (m *profilePhotoValidatorMock) ValidateProfilePhoto(_ context.Context, authID, fileID string) error {
	m.validatedAuthID = authID
	m.validatedFileID = fileID
	return m.err
}

func (m *profilePhotoValidatorMock) ResolvePublicURL(ctx context.Context, fileID string) (string, error) {
	m.resolvedFileIDs = []string{fileID}
	urlsByFileID, err := m.ResolvePublicURLs(ctx, []string{fileID})
	if err != nil {
		return "", err
	}

	return urlsByFileID[fileID], nil
}

func (m *profilePhotoValidatorMock) ResolvePublicURLs(_ context.Context, fileIDs []string) (map[string]string, error) {
	m.resolvedFileIDs = fileIDs
	if m.resolveErr != nil {
		return nil, m.resolveErr
	}
	if m.profilePhotoURLsByFile != nil {
		return m.profilePhotoURLsByFile, nil
	}
	return map[string]string{}, nil
}

func existingCategory() category.Category {
	category, _ := category.New("Plomería")
	category.ID = 1
	return *category
}

func categoryFinderWithExistingCategory() *categoryFinderMock {
	return &categoryFinderMock{categories: []category.Category{existingCategory()}}
}

func (finder *categoryFinderMock) FindByID(_ context.Context, id int) (*category.Category, error) {
	for i := range finder.categories {
		if finder.categories[i].ID == id {
			return &finder.categories[i], nil
		}
	}
	return nil, category.ErrDoesNotExist
}

func (finder *coverageZoneFinderMock) FindByID(_ context.Context, id int) (*coveragezone.CoverageZone, error) {
	finder.requestedZoneIDs = append(finder.requestedZoneIDs, id)
	if err := finder.errorsByID[id]; err != nil {
		return nil, err
	}

	zone, exists := finder.zonesByID[id]
	if !exists {
		return nil, coveragezone.ErrDoesNotExist
	}

	return &zone, nil
}

func defaultCoverageZone() coveragezone.CoverageZone {
	return coveragezone.CoverageZone{
		ID:             6,
		Name:           "Comuna 6",
		NormalizedName: "comuna 6",
		Enabled:        true,
	}
}

func coverageZoneFinderWithDefaultZone() *coverageZoneFinderMock {
	zone := defaultCoverageZone()
	return &coverageZoneFinderMock{zonesByID: map[int]coveragezone.CoverageZone{zone.ID: zone}}
}

func (repository *providerRepositoryMock) Save(_ context.Context, userToSave user.User) (user.User, error) {
	providerToSave := userToSave.(*provider.Provider)
	repository.savedProvider = *providerToSave
	repository.saveCalled = true
	if repository.saveErr != nil {
		return nil, repository.saveErr
	}
	if repository.saveID != 0 {
		providerToSave.SetPersistenceID(repository.saveID)
		return providerToSave, nil
	}
	providerToSave.SetPersistenceID(1)
	return providerToSave, nil
}

func (repository *providerRepositoryMock) FindByEmail(email string) bool {
	repository.findByEmailCalled = true
	return repository.existsByEmailValue
}

func (repository *providerRepositoryMock) FindProvidersByCategoryID(categoryID int) ([]provider.Provider, error) {
	repository.findByCategoryIDCalled = true
	repository.requestedCategoryID = categoryID
	if repository.findByCategoryIDErr != nil {
		return nil, repository.findByCategoryIDErr
	}
	return repository.providersByCategoryID[categoryID], nil
}

func (repository *providerRepositoryMock) FindProviderByID(_ context.Context, providerID int) (*provider.Provider, error) {
	repository.requestedProviderID = providerID
	if repository.findProviderByIDErr != nil {
		return nil, repository.findProviderByIDErr
	}
	return repository.providerByID, nil
}

func TestRegisterProviderWithValidData(t *testing.T) {
	repository := &providerRepositoryMock{}
	categoryFinder := categoryFinderWithExistingCategory()
	profilePhotoValidator := &profilePhotoValidatorMock{profilePhotoURLsByFile: map[string]string{"profile-photo-file-id": "https://cdn/profile-photo.jpg"}}
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, profilePhotoValidator, nil, coverageZoneFinderWithDefaultZone())

	createdProvider, err := providerManager.RegisterProvider(
		context.Background(),
		"auth0|ana",
		"ana@example.com",
		"Ana",
		"Perez",
		1,
		"profile-photo-file-id",
		[]int{6},
	)

	require.NoError(t, err)
	assert.Equal(t, "auth0|ana", repository.savedProvider.AuthID())
	assert.Equal(t, "ana@example.com", repository.savedProvider.Email())
	assert.Equal(t, "Plomería", repository.savedProvider.Category.Name)
	require.NotNil(t, createdProvider)
	assert.Equal(t, 1, createdProvider.ID())
	assert.Equal(t, "Ana", createdProvider.Name())
	assert.Equal(t, "Perez", createdProvider.Surname())
	assert.Equal(t, "Plomería", createdProvider.Category.Name)
	assert.Equal(t, "https://cdn/profile-photo.jpg", createdProvider.ProfilePhoto().URL)
}

func TestRegisterProviderIncludesSelectedCoverageZones(t *testing.T) {
	repository := &providerRepositoryMock{}
	categoryFinder := categoryFinderWithExistingCategory()
	profilePhotoValidator := &profilePhotoValidatorMock{profilePhotoURLsByFile: map[string]string{"profile-photo-file-id": "https://cdn/profile-photo.jpg"}}
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, profilePhotoValidator, nil, coverageZoneFinderWithDefaultZone())

	createdProvider, err := providerManager.RegisterProvider(
		context.Background(),
		"auth0|ana",
		"ana@example.com",
		"Ana",
		"Perez",
		1,
		"profile-photo-file-id",
		[]int{6},
	)

	require.NoError(t, err)
	require.NotNil(t, createdProvider)
	require.Equal(t, []coveragezone.CoverageZone{defaultCoverageZone()}, repository.savedProvider.CoverageZones)
}

func TestRegisterProviderRejectsNonExistingCoverageZone(t *testing.T) {
	repository := &providerRepositoryMock{}
	categoryFinder := categoryFinderWithExistingCategory()
	coverageZoneFinder := &coverageZoneFinderMock{
		errorsByID: map[int]error{99: coveragezone.ErrDoesNotExist},
	}
	profilePhotoValidator := &profilePhotoValidatorMock{profilePhotoURLsByFile: map[string]string{
		"profile-photo-file-id": "https://cdn/profile-photo.jpg",
	}}
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, profilePhotoValidator, nil, coverageZoneFinder)

	createdProvider, err := providerManager.RegisterProvider(
		context.Background(),
		"auth0|ana",
		"ana@example.com",
		"Ana",
		"Perez",
		1,
		"profile-photo-file-id",
		[]int{99},
	)

	assert.Nil(t, createdProvider)
	assert.ErrorIs(t, err, coveragezone.ErrDoesNotExist)
	assert.Equal(t, []int{99}, coverageZoneFinder.requestedZoneIDs)
	assert.False(t, repository.saveCalled, "provider should not be saved with a non-existing coverage zone")
	assert.Empty(t, profilePhotoValidator.resolvedFileIDs, "profile photo URL should not be resolved with a non-existing coverage zone")
}

func TestRegisterProviderRejectsUnavailableCoverageZone(t *testing.T) {
	repository := &providerRepositoryMock{}
	categoryFinder := categoryFinderWithExistingCategory()
	disabledZone := defaultCoverageZone()
	disabledZone.Enabled = false
	coverageZoneFinder := &coverageZoneFinderMock{
		zonesByID: map[int]coveragezone.CoverageZone{disabledZone.ID: disabledZone},
	}
	profilePhotoValidator := &profilePhotoValidatorMock{profilePhotoURLsByFile: map[string]string{
		"profile-photo-file-id": "https://cdn/profile-photo.jpg",
	}}
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, profilePhotoValidator, nil, coverageZoneFinder)

	createdProvider, err := providerManager.RegisterProvider(
		context.Background(),
		"auth0|ana",
		"ana@example.com",
		"Ana",
		"Perez",
		1,
		"profile-photo-file-id",
		[]int{disabledZone.ID},
	)

	assert.Nil(t, createdProvider)
	assert.ErrorIs(t, err, coveragezone.ErrNotAvailable)
	assert.Equal(t, []int{disabledZone.ID}, coverageZoneFinder.requestedZoneIDs)
	assert.False(t, repository.saveCalled, "provider should not be saved with an unavailable coverage zone")
	assert.Empty(t, profilePhotoValidator.resolvedFileIDs, "profile photo URL should not be resolved with an unavailable coverage zone")
}

func TestRegisterProviderRejectsDuplicateCoverageZone(t *testing.T) {
	repository := &providerRepositoryMock{}
	coverageZoneFinder := coverageZoneFinderWithDefaultZone()
	profilePhotoValidator := &profilePhotoValidatorMock{profilePhotoURLsByFile: map[string]string{
		"profile-photo-file-id": "https://cdn/profile-photo.jpg",
	}}
	providerManager := newProviderServiceForTest(nil, repository, categoryFinderWithExistingCategory(), profilePhotoValidator, nil, coverageZoneFinder)

	createdProvider, err := providerManager.RegisterProvider(
		context.Background(),
		"auth0|ana",
		"ana@example.com",
		"Ana",
		"Perez",
		1,
		"profile-photo-file-id",
		[]int{defaultCoverageZone().ID, defaultCoverageZone().ID},
	)

	assert.Nil(t, createdProvider)
	assert.ErrorIs(t, err, coveragezone.ErrDuplicateCoverageZone)
	assert.Empty(t, coverageZoneFinder.requestedZoneIDs, "duplicate coverage zones should be rejected before catalog lookup")
	assert.False(t, repository.saveCalled, "provider should not be saved with duplicate coverage zones")
	assert.Empty(t, profilePhotoValidator.resolvedFileIDs, "profile photo URL should not be resolved with duplicate coverage zones")
}

func TestNewProviderRequiresCategory(t *testing.T) {
	createdProvider, err := provider.NewProvider("auth0|ana", "ana@example.com", "Ana", "Perez", nil, &filedomain.Image{FileID: "profile-photo-file-id"}, nil)

	assert.Nil(t, createdProvider)
	assert.ErrorIs(t, err, category.ErrDoesNotExist)
}

func TestNewProviderExposesUserFieldsThroughAccessors(t *testing.T) {
	providerCategory := existingCategory()
	createdProvider, err := provider.NewProvider("auth0|ana", "ana@example.com", "Ana", "Perez", &providerCategory, &filedomain.Image{FileID: "profile-photo-file-id"}, []coveragezone.CoverageZone{defaultCoverageZone()})

	require.NoError(t, err)
	assert.Equal(t, "auth0|ana", createdProvider.AuthID())
	assert.Equal(t, "ana@example.com", createdProvider.Email())
	assert.Equal(t, "Ana", createdProvider.Name())
	assert.Equal(t, "Perez", createdProvider.Surname())
	assert.Equal(t, provider.Role, createdProvider.Role())
}

func TestRegisterProviderWithEmailWithoutArroba(t *testing.T) {
	repository := &providerRepositoryMock{}
	categoryFinder := categoryFinderWithExistingCategory()
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, &profilePhotoValidatorMock{}, nil, coverageZoneFinderWithDefaultZone())

	_, err := providerManager.RegisterProvider(
		context.Background(),
		"auth0|ana",
		"anaexample.com",
		"Ana",
		"Perez",
		1,
		"",
		[]int{defaultCoverageZone().ID},
	)

	assert.ErrorIs(t, err, validator.ErrInvalidEmailFormat)
	assert.False(t, repository.saveCalled, "provider should not be saved when email is invalid")
}

func TestRegisterProviderReturnsRepositorySaveError(t *testing.T) {
	expectedErr := errors.New("save provider")
	repository := &providerRepositoryMock{saveErr: expectedErr}
	categoryFinder := categoryFinderWithExistingCategory()
	profilePhotoValidator := &profilePhotoValidatorMock{profilePhotoURLsByFile: map[string]string{"profile-photo-file-id": "https://cdn/profile-photo.jpg"}}
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, profilePhotoValidator, nil, coverageZoneFinderWithDefaultZone())

	createdProvider, err := providerManager.RegisterProvider(
		context.Background(),
		"auth0|ana",
		"ana@example.com",
		"Ana",
		"Perez",
		1,
		"profile-photo-file-id",
		[]int{6},
	)

	assert.Nil(t, createdProvider)
	assert.ErrorIs(t, err, expectedErr)
	assert.True(t, repository.saveCalled)
}

func TestRegisterProviderReturnsProfilePhotoURLResolutionErrorBeforeSaving(t *testing.T) {
	expectedErr := errors.New("file repository unavailable")
	repository := &providerRepositoryMock{}
	categoryFinder := categoryFinderWithExistingCategory()
	profilePhotoValidator := &profilePhotoValidatorMock{resolveErr: expectedErr}
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, profilePhotoValidator, nil, coverageZoneFinderWithDefaultZone())

	createdProvider, err := providerManager.RegisterProvider(
		context.Background(),
		"auth0|ana",
		"ana@example.com",
		"Ana",
		"Perez",
		1,
		"profile-photo-file-id",
		[]int{6},
	)

	assert.Nil(t, createdProvider)
	assert.ErrorIs(t, err, expectedErr)
	assert.False(t, repository.saveCalled)
	assert.Equal(t, []string{"profile-photo-file-id"}, profilePhotoValidator.resolvedFileIDs)
}

func TestRegisterProviderWithEmailWithoutDomain(t *testing.T) {
	repository := &providerRepositoryMock{}
	categoryFinder := categoryFinderWithExistingCategory()
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, &profilePhotoValidatorMock{}, nil, coverageZoneFinderWithDefaultZone())

	_, err := providerManager.RegisterProvider(
		context.Background(),
		"auth0|ana",
		"ana@",
		"Ana",
		"Perez",
		1,
		"",
		[]int{defaultCoverageZone().ID},
	)

	assert.ErrorIs(t, err, validator.ErrInvalidEmailFormat)
	assert.False(t, repository.saveCalled, "provider should not be saved when email is invalid")
}

func TestRegisterProviderWithEmailWithoutName(t *testing.T) {
	repository := &providerRepositoryMock{}
	categoryFinder := categoryFinderWithExistingCategory()
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, &profilePhotoValidatorMock{}, nil, coverageZoneFinderWithDefaultZone())

	_, err := providerManager.RegisterProvider(
		context.Background(),
		"auth0|ana",
		"@example.com",
		"Ana",
		"Perez",
		1,
		"",
		[]int{defaultCoverageZone().ID},
	)

	assert.ErrorIs(t, err, validator.ErrInvalidEmailFormat)
	assert.False(t, repository.saveCalled, "provider should not be saved when email is invalid")
}

func TestRegisterProviderWithAlreadyRegisteredEmail(t *testing.T) {
	repository := &providerRepositoryMock{existsByEmailValue: true}
	categoryFinder := categoryFinderWithExistingCategory()
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, &profilePhotoValidatorMock{}, nil, nil)

	_, err := providerManager.RegisterProvider(
		context.Background(),
		"auth0|ana",
		"ana@example.com",
		"Ana",
		"Perez",
		1,
		"",
		nil,
	)

	assert.ErrorIs(t, err, validator.ErrEmailAlreadyRegistered)
	assert.False(t, repository.saveCalled, "provider should not be saved when email is already registered")
	assert.True(t, repository.findByEmailCalled, "email registration should be checked")
}

func TestRegisterProviderWithMissingCategory(t *testing.T) {
	repository := &providerRepositoryMock{}
	categoryFinder := categoryFinderWithExistingCategory()
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, &profilePhotoValidatorMock{}, nil, nil)

	_, err := providerManager.RegisterProvider(
		context.Background(),
		"auth0|ana",
		"ana@example.com",
		"Ana",
		"Perez",
		0,
		"",
		nil,
	)

	assert.ErrorIs(t, err, category.ErrIDRequired)
	assert.False(t, repository.saveCalled, "provider should not be saved when category is missing")
}

func TestRegisterProviderWithNonExistingCategory(t *testing.T) {
	repository := &providerRepositoryMock{}
	categoryFinder := categoryFinderWithExistingCategory()
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, &profilePhotoValidatorMock{}, nil, nil)

	_, err := providerManager.RegisterProvider(
		context.Background(),
		"auth0|ana",
		"ana@example.com",
		"Ana",
		"Perez",
		999,
		"",
		nil,
	)

	assert.ErrorIs(t, err, category.ErrDoesNotExist)
	assert.False(t, repository.saveCalled, "provider should not be saved when category does not exist")
}

func TestRegisterProviderWithWrongCategoryID(t *testing.T) {
	repository := &providerRepositoryMock{}
	categoryFinder := categoryFinderWithExistingCategory()
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, &profilePhotoValidatorMock{}, nil, nil)

	_, err := providerManager.RegisterProvider(
		context.Background(),
		"auth0|ana",
		"ana@example.com",
		"Ana",
		"Perez",
		2,
		"",
		nil,
	)

	assert.ErrorIs(t, err, category.ErrDoesNotExist)
	assert.False(t, repository.saveCalled, "provider should not be saved when category id does not exist")
}

func TestFilterProvidersByCategoryID(t *testing.T) {
	providerCategory := existingCategory()
	providerToReturn, err := provider.NewProvider("auth0|ana", "ana@example.com", "Ana", "Perez", &providerCategory, &filedomain.Image{FileID: "profile-photo-file-id"}, []coveragezone.CoverageZone{defaultCoverageZone()})
	require.NoError(t, err)
	providerToReturn.SetPersistenceID(1)
	repository := &providerRepositoryMock{
		providersByCategoryID: map[int][]provider.Provider{
			providerCategory.ID: {*providerToReturn},
		},
	}
	categoryFinder := categoryFinderWithExistingCategory()
	profilePhotoValidator := &profilePhotoValidatorMock{profilePhotoURLsByFile: map[string]string{"profile-photo-file-id": "https://cdn/profile-photo.jpg"}}
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, profilePhotoValidator, nil, coverageZoneFinderWithDefaultZone())

	providers, err := providerManager.FilterProvidersByCategoryID(context.Background(), 1)

	require.NoError(t, err)
	assert.Len(t, providers, 1)
	assert.Equal(t, 1, providers[0].ID())
	assert.Equal(t, "Ana", providers[0].Name())
	assert.Equal(t, "Perez", providers[0].Surname())
	assert.Equal(t, "Plomería", providers[0].Category.Name)
	assert.Equal(t, "https://cdn/profile-photo.jpg", providers[0].ProfilePhoto().URL)
	assert.Equal(t, []string{"profile-photo-file-id"}, profilePhotoValidator.resolvedFileIDs)
	assert.True(t, repository.findByCategoryIDCalled, "providers should be searched by category id")
	assert.Equal(t, providerCategory.ID, repository.requestedCategoryID)
}

func TestFilterProvidersByCategoryIDFindsExistingCategory(t *testing.T) {
	repository := &providerRepositoryMock{providersByCategoryID: map[int][]provider.Provider{}}
	categoryFinder := categoryFinderWithExistingCategory()
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, &profilePhotoValidatorMock{}, nil, nil)

	_, err := providerManager.FilterProvidersByCategoryID(context.Background(), 1)

	require.NoError(t, err)
	assert.True(t, repository.findByCategoryIDCalled, "providers should be searched when category exists")
	assert.Equal(t, 1, repository.requestedCategoryID)
}

func TestFilterProvidersByCategoryIDReturnsEmptyListWhenNoProvidersExist(t *testing.T) {
	repository := &providerRepositoryMock{providersByCategoryID: map[int][]provider.Provider{}}
	categoryFinder := categoryFinderWithExistingCategory()
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, &profilePhotoValidatorMock{}, nil, nil)

	providers, err := providerManager.FilterProvidersByCategoryID(context.Background(), 1)

	require.NoError(t, err)
	assert.Empty(t, providers)
}

func TestFilterProvidersByCategoryIDReturnsRepositoryError(t *testing.T) {
	expectedErr := errors.New("find providers")
	repository := &providerRepositoryMock{findByCategoryIDErr: expectedErr}
	categoryFinder := categoryFinderWithExistingCategory()
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, &profilePhotoValidatorMock{}, nil, nil)

	providers, err := providerManager.FilterProvidersByCategoryID(context.Background(), 1)

	assert.Nil(t, providers)
	assert.ErrorIs(t, err, expectedErr)
}

func TestFilterProvidersByCategoryIDWrapsProfilePhotoURLResolutionError(t *testing.T) {
	expectedErr := errors.New("resolve urls")
	providerCategory := existingCategory()
	providerToReturn, err := provider.NewProvider("auth0|ana", "ana@example.com", "Ana", "Perez", &providerCategory, &filedomain.Image{FileID: "profile-photo-file-id"}, []coveragezone.CoverageZone{defaultCoverageZone()})
	require.NoError(t, err)
	repository := &providerRepositoryMock{
		providersByCategoryID: map[int][]provider.Provider{
			providerCategory.ID: {*providerToReturn},
		},
	}
	categoryFinder := categoryFinderWithExistingCategory()
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, &profilePhotoValidatorMock{resolveErr: expectedErr}, nil, nil)

	providers, err := providerManager.FilterProvidersByCategoryID(context.Background(), 1)

	assert.Nil(t, providers)
	assert.ErrorIs(t, err, expectedErr)
	assert.ErrorContains(t, err, "resolving provider profile photo urls")
}

func TestGetProviderProfileResolvesProfilePhotoURL(t *testing.T) {
	providerCategory := existingCategory()
	foundProvider, err := provider.NewProvider(
		"auth0|juan", "juan@example.com", "Juan", "Gómez", &providerCategory,
		&filedomain.Image{FileID: "profile-photo-id", OriginalName: "juan.jpg"},
		[]coveragezone.CoverageZone{defaultCoverageZone()},
	)
	require.NoError(t, err)
	foundProvider.SetPersistenceID(12)

	repository := &providerRepositoryMock{providerByID: foundProvider}
	fileService := &profilePhotoValidatorMock{profilePhotoURLsByFile: map[string]string{
		"profile-photo-id": "https://cdn.example/juan.jpg",
	}}
	providerManager := newProviderServiceForTest(nil, repository, categoryFinderWithExistingCategory(), fileService, nil, nil)

	profile, err := providerManager.GetProviderProfile(context.Background(), 12)

	require.NoError(t, err)
	assert.Equal(t, 12, repository.requestedProviderID)
	assert.Equal(t, []string{"profile-photo-id"}, fileService.resolvedFileIDs)
	assert.Equal(t, "https://cdn.example/juan.jpg", profile.ProfilePhoto().URL)
	assert.Equal(t, "juan.jpg", profile.ProfilePhoto().OriginalName)
}

func TestGetProviderProfileWithoutProfilePhotoSkipsURLResolution(t *testing.T) {
	providerCategory := existingCategory()
	foundProvider, err := provider.NewProvider(
		"auth0|ricardo", "ricardo@example.com", "Ricardo", "Ferreyra", &providerCategory,
		nil,
		[]coveragezone.CoverageZone{defaultCoverageZone()},
	)
	require.NoError(t, err)
	foundProvider.SetPersistenceID(13)
	fileService := &profilePhotoValidatorMock{}
	providerManager := newProviderServiceForTest(
		nil,
		&providerRepositoryMock{providerByID: foundProvider},
		categoryFinderWithExistingCategory(),
		fileService,
		nil,
		nil,
	)

	profile, err := providerManager.GetProviderProfile(context.Background(), 13)

	require.NoError(t, err)
	assert.Nil(t, profile.ProfilePhoto())
	assert.Empty(t, fileService.resolvedFileIDs)
}

func TestGetProviderProfileReturnsNotFoundError(t *testing.T) {
	repository := &providerRepositoryMock{findProviderByIDErr: provider.ErrDoesNotExist}
	providerManager := newProviderServiceForTest(nil, repository, categoryFinderWithExistingCategory(), &profilePhotoValidatorMock{}, nil, nil)

	profile, err := providerManager.GetProviderProfile(context.Background(), 999)

	require.ErrorIs(t, err, provider.ErrDoesNotExist)
	assert.Nil(t, profile)
}

func TestGetProviderProfileWrapsProfilePhotoURLResolutionError(t *testing.T) {
	providerCategory := existingCategory()
	foundProvider, err := provider.NewProvider(
		"auth0|juan", "juan@example.com", "Juan", "Gómez", &providerCategory,
		&filedomain.Image{FileID: "profile-photo-id"},
		[]coveragezone.CoverageZone{defaultCoverageZone()},
	)
	require.NoError(t, err)
	expectedErr := errors.New("storage unavailable")
	providerManager := newProviderServiceForTest(
		nil,
		&providerRepositoryMock{providerByID: foundProvider},
		categoryFinderWithExistingCategory(),
		&profilePhotoValidatorMock{resolveErr: expectedErr},
		nil,
		nil,
	)

	profile, err := providerManager.GetProviderProfile(context.Background(), 12)

	require.ErrorIs(t, err, expectedErr)
	assert.Nil(t, profile)
}

func TestFilterProvidersByCategoryIDRequiresCategoryID(t *testing.T) {
	repository := &providerRepositoryMock{}
	categoryFinder := categoryFinderWithExistingCategory()
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, &profilePhotoValidatorMock{}, nil, nil)

	providers, err := providerManager.FilterProvidersByCategoryID(context.Background(), 0)

	assert.ErrorIs(t, err, category.ErrIDRequired)
	assert.Nil(t, providers)
	assert.False(t, repository.findByCategoryIDCalled, "providers should not be searched when category id is missing")
}

func TestFilterProvidersByCategoryIDRequiresExistingCategory(t *testing.T) {
	repository := &providerRepositoryMock{}
	categoryFinder := categoryFinderWithExistingCategory()
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, &profilePhotoValidatorMock{}, nil, nil)

	providers, err := providerManager.FilterProvidersByCategoryID(context.Background(), 999)

	assert.ErrorIs(t, err, category.ErrDoesNotExist)
	assert.Nil(t, providers)
	assert.False(t, repository.findByCategoryIDCalled, "providers should not be searched when category does not exist")
}

func TestRegisterProviderRequiresProfilePhoto(t *testing.T) {
	repository := &providerRepositoryMock{}
	categoryFinder := categoryFinderWithExistingCategory()
	profilePhotoValidator := &profilePhotoValidatorMock{err: filedomain.ErrProfilePhotoRequired}
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, profilePhotoValidator, nil, coverageZoneFinderWithDefaultZone())

	_, err := providerManager.RegisterProvider(
		context.Background(),
		"auth0|ana",
		"ana@example.com",
		"Ana",
		"Perez",
		1,
		"",
		[]int{defaultCoverageZone().ID},
	)

	assert.ErrorIs(t, err, filedomain.ErrProfilePhotoRequired)
	assert.False(t, repository.saveCalled, "provider should not be saved without profile photo")
}

func TestRegisterProviderRequiresCoverageZone(t *testing.T) {
	repository := &providerRepositoryMock{}
	categoryFinder := categoryFinderWithExistingCategory()
	profilePhotoValidator := &profilePhotoValidatorMock{profilePhotoURLsByFile: map[string]string{"profile-photo-file-id": "https://cdn/profile-photo.jpg"}}
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, profilePhotoValidator, nil, coverageZoneFinderWithDefaultZone())

	createdProvider, err := providerManager.RegisterProvider(
		context.Background(),
		"auth0|ana",
		"ana@example.com",
		"Ana",
		"Perez",
		1,
		"profile-photo-file-id",
		nil,
	)

	assert.Nil(t, createdProvider)
	assert.ErrorIs(t, err, coveragezone.ErrAtLeastOneRequired)
	assert.False(t, repository.saveCalled, "provider should not be saved without coverage zones")
	assert.Empty(t, profilePhotoValidator.resolvedFileIDs, "profile photo URL should not be resolved without coverage zones")
}

func TestRegisterProviderRejectsUnavailableProfilePhoto(t *testing.T) {
	repository := &providerRepositoryMock{}
	categoryFinder := categoryFinderWithExistingCategory()
	profilePhotoValidator := &profilePhotoValidatorMock{err: filedomain.ErrProfilePhotoNotAvailable}
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, profilePhotoValidator, nil, coverageZoneFinderWithDefaultZone())

	_, err := providerManager.RegisterProvider(
		context.Background(),
		"auth0|ana",
		"ana@example.com",
		"Ana",
		"Perez",
		1,
		"file-id",
		[]int{defaultCoverageZone().ID},
	)

	assert.ErrorIs(t, err, filedomain.ErrProfilePhotoNotAvailable)
	assert.False(t, repository.saveCalled, "provider should not be saved with unavailable profile photo")
	assert.Equal(t, "auth0|ana", profilePhotoValidator.validatedAuthID)
	assert.Equal(t, "file-id", profilePhotoValidator.validatedFileID)
}

func TestRegisterProviderMapsUnexpectedProfilePhotoValidationError(t *testing.T) {
	repository := &providerRepositoryMock{}
	categoryFinder := categoryFinderWithExistingCategory()
	profilePhotoValidator := &profilePhotoValidatorMock{err: errors.New("storage unavailable")}
	providerManager := newProviderServiceForTest(nil, repository, categoryFinder, profilePhotoValidator, nil, coverageZoneFinderWithDefaultZone())

	_, err := providerManager.RegisterProvider(
		context.Background(),
		"auth0|ana",
		"ana@example.com",
		"Ana",
		"Perez",
		1,
		"file-id",
		[]int{defaultCoverageZone().ID},
	)

	assert.ErrorIs(t, err, filedomain.ErrProfilePhotoNotAvailable)
	assert.False(t, repository.saveCalled, "provider should not be saved with unavailable profile photo")
}

func TestRegisterProviderRechecksFreshCategoryBeforeSaving(t *testing.T) {
	repository := &providerRepositoryMock{}
	finder := categoryFinderWithExistingCategory()
	unit := new(registrationUnitMock)
	store := new(registrationStoreMock)
	unit.On("Execute", mock.Anything, mock.Anything).Return(func(_ context.Context, operation func(provider.RegistrationStore) error) error {
		return operation(store)
	}).Once()
	store.On("FindCategory", mock.Anything, 1).Return(&category.Category{ID: 1, Name: "Plomería", Enabled: false, Version: 2}, nil).Once()
	service := provider.NewService(unit, nil, repository, finder, &profilePhotoValidatorMock{}, nil, coverageZoneFinderWithDefaultZone(), nil)
	result, err := service.RegisterProvider(t.Context(), "auth0|provider", "juan@example.com", "Juan", "Gomez", 1, "photo", []int{6})
	require.ErrorIs(t, err, category.ErrDisabled)
	require.Nil(t, result)
	store.AssertNotCalled(t, "SaveUser", mock.Anything, mock.Anything)
	store.AssertExpectations(t)
	unit.AssertExpectations(t)
}

func TestRegisterProviderDoesNotExposeIDWhenCommitFails(t *testing.T) {
	repository := &providerRepositoryMock{}
	finder := categoryFinderWithExistingCategory()
	unit := new(registrationUnitMock)
	store := new(registrationStoreMock)
	failure := errors.New("commit failed")
	var persistedCandidate user.User
	unit.On("Execute", mock.Anything, mock.Anything).Return(func(ctx context.Context, operation func(provider.RegistrationStore) error) error {
		if err := operation(store); err != nil {
			return err
		}
		return failure
	}).Once()
	store.On("FindCategory", mock.Anything, 1).Return(new(existingCategory()), nil).Once()
	store.On("SaveUser", mock.Anything, mock.Anything).Return(func(_ context.Context, toSave user.User) (user.User, error) {
		persistedCandidate = toSave
		toSave.SetPersistenceID(17)
		return toSave, nil
	}).Once()
	service := provider.NewService(unit, nil, repository, finder, &profilePhotoValidatorMock{}, nil, coverageZoneFinderWithDefaultZone(), nil)
	result, err := service.RegisterProvider(t.Context(), "auth0|provider", "juan@example.com", "Juan", "Gomez", 1, "photo", []int{6})
	require.ErrorIs(t, err, failure)
	require.Nil(t, result)
	require.NotNil(t, persistedCandidate)
	store.AssertExpectations(t)
}
