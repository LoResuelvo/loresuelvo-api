package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/LoResuelvo/loresuelvo-api/internal/domain/category"
	coveragezone "github.com/LoResuelvo/loresuelvo-api/internal/domain/coverage_zone"
	filedomain "github.com/LoResuelvo/loresuelvo-api/internal/domain/file"
	"github.com/LoResuelvo/loresuelvo-api/internal/domain/provider/read_model"
	"github.com/LoResuelvo/loresuelvo-api/internal/domain/validator"
)

type Service struct {
	registrationUnit       RegistrationUnitOfWork
	searchReader           ProviderSearchReader
	consumerFinder         ConsumerFinder
	userRepository         UserRepository
	categoryFinder         CategoryFinder
	coverageZoneFinder     CoverageZoneFinder
	fileService            FileService
	profileReader          ProviderProfileReader
	identityApprovalReader IdentityApprovalReader
}

func NewService(
	registrationUnit RegistrationUnitOfWork,
	searchReader ProviderSearchReader,
	repository UserRepository,
	categoryFinder CategoryFinder,
	fileService FileService,
	profileReader ProviderProfileReader,
	coverageZoneFinder CoverageZoneFinder,
	consumerFinder ConsumerFinder,
	identityApprovalReaders ...IdentityApprovalReader,
) *Service {
	service := &Service{
		registrationUnit:   registrationUnit,
		searchReader:       searchReader,
		consumerFinder:     consumerFinder,
		userRepository:     repository,
		categoryFinder:     categoryFinder,
		coverageZoneFinder: coverageZoneFinder,
		fileService:        fileService,
		profileReader:      profileReader,
	}
	if len(identityApprovalReaders) > 0 {
		service.identityApprovalReader = identityApprovalReaders[0]
	}
	return service
}

func (s *Service) RegisterProvider(ctx context.Context, authID, email, name, surname string, categoryID int, profilePhotoFileID string, coverageZoneIDs []int) (*Provider, error) {
	if s.userRepository.FindByEmail(email) {
		return nil, validator.ErrEmailAlreadyRegistered
	}

	selectedCategory, err := s.validateCategory(ctx, categoryID)
	if err != nil {
		return nil, err
	}
	if err := selectedCategory.RequireEnabled(); err != nil {
		return nil, err
	}
	coverageZones, err := s.resolveCoverageZones(ctx, coverageZoneIDs)
	if err != nil {
		return nil, err
	}
	provider, err := NewProvider(
		authID,
		email,
		name,
		surname,
		selectedCategory,
		&filedomain.Image{FileID: profilePhotoFileID},
		coverageZones,
	)
	if err != nil {
		return nil, err
	}

	if err := s.validateProfilePhoto(ctx, authID, profilePhotoFileID); err != nil {
		return nil, err
	}

	profilePhotoURL, err := s.fileService.ResolvePublicURL(ctx, profilePhotoFileID)
	if err != nil {
		return nil, fmt.Errorf("resolving provider profile photo url: %w", err)
	}
	provider.SetProfilePhotoURL(profilePhotoURL)

	var savedID int
	var savedCategory *category.Category
	err = s.registrationUnit.Execute(ctx, func(store RegistrationStore) error {
		current, err := store.FindCategory(ctx, categoryID)
		if err != nil {
			return err
		}
		if err := current.RequireEnabled(); err != nil {
			return err
		}
		copyToSave := *provider
		base := *provider.BaseUser
		copyToSave.BaseUser = &base
		copyToSave.Category = current
		savedUser, err := store.SaveUser(ctx, &copyToSave)
		if err != nil {
			return err
		}
		savedID = savedUser.ID()
		savedCategory = current
		return nil
	})
	if err != nil {
		return nil, err
	}
	provider.SetPersistenceID(savedID)
	provider.Category = savedCategory
	return provider, nil
}

func (s *Service) resolveCoverageZones(ctx context.Context, ids []int) ([]coveragezone.CoverageZone, error) {
	zones := make([]coveragezone.CoverageZone, 0, len(ids))
	if err := coveragezone.ValidateUniqueIDs(ids); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return zones, nil
	}
	if s.coverageZoneFinder == nil {
		return nil, ErrCoverageZoneFinderNotConfigured
	}

	for _, id := range ids {
		zone, err := s.coverageZoneFinder.FindByID(ctx, id)
		if err != nil {
			if errors.Is(err, coveragezone.ErrDoesNotExist) {
				return nil, coveragezone.ErrDoesNotExist
			}
			return nil, fmt.Errorf("finding coverage zone %d: %w", id, err)
		}
		if zone == nil {
			return nil, coveragezone.ErrDoesNotExist
		}
		if err := zone.ValidateSelection(); err != nil {
			return nil, err
		}
		zones = append(zones, *zone)
	}

	return zones, nil
}

func (s *Service) FilterProvidersByCategoryID(ctx context.Context, categoryID int) ([]Provider, error) {
	current, err := s.validateCategory(ctx, categoryID)
	if err != nil {
		return nil, err
	}
	if !current.Enabled {
		return []Provider{}, nil
	}

	providers, err := s.userRepository.FindProvidersByCategoryID(categoryID)
	if err != nil {
		return nil, err
	}

	profilePhotoFileIDs := make([]string, 0, len(providers))
	for i := range providers {
		profilePhotoFileIDs = append(profilePhotoFileIDs, providers[i].ProfilePhoto().FileID)
	}

	profilePhotoURLs, err := s.fileService.ResolvePublicURLs(ctx, profilePhotoFileIDs)
	if err != nil {
		return nil, fmt.Errorf("resolving provider profile photo urls: %w", err)
	}

	return WithProfilePhotoURLs(providers, profilePhotoURLs), nil
}

func (s *Service) SearchProvidersByCategoryID(ctx context.Context, authID string, categoryID int) ([]readmodel.ProviderSearchResult, error) {
	current, err := s.validateCategory(ctx, categoryID)
	if err != nil {
		return nil, err
	}
	if !current.Enabled {
		return []readmodel.ProviderSearchResult{}, nil
	}
	if s.searchReader == nil {
		return nil, ErrSearchReaderNotConfigured
	}
	foundConsumer, err := s.consumerFinder.FindConsumerByAuthID(ctx, authID)
	if err != nil {
		return nil, fmt.Errorf("finding consumer for provider search: %w", err)
	}
	results, err := s.searchReader.FindByCategoryAndCoverageZoneID(ctx, categoryID, foundConsumer.CoverageZone().ID)
	if err != nil {
		return nil, fmt.Errorf("finding providers for search: %w", err)
	}
	fileIDs := make([]string, 0, len(results))
	for _, result := range results {
		if result.ProfilePhoto != nil && result.ProfilePhoto.FileID != "" {
			fileIDs = append(fileIDs, result.ProfilePhoto.FileID)
		}
	}
	if len(fileIDs) == 0 {
		return results, nil
	}
	urls, err := s.fileService.ResolvePublicURLs(ctx, fileIDs)
	if err != nil {
		return nil, fmt.Errorf("resolving provider profile photo urls: %w", err)
	}
	for i := range results {
		if results[i].ProfilePhoto != nil {
			results[i].ProfilePhoto.URL = urls[results[i].ProfilePhoto.FileID]
		}
	}
	return results, nil
}

func (s *Service) GetProviderProfile(ctx context.Context, providerID int) (*Provider, error) {
	foundProvider, err := s.userRepository.FindProviderByID(ctx, providerID)
	if err != nil {
		return nil, err
	}

	profilePhoto := foundProvider.ProfilePhoto()
	if profilePhoto == nil {
		return foundProvider, nil
	}
	profilePhotoURL, err := s.fileService.ResolvePublicURL(ctx, profilePhoto.FileID)
	if err != nil {
		return nil, fmt.Errorf("resolving provider profile photo url: %w", err)
	}
	foundProvider.SetProfilePhotoURL(profilePhotoURL)

	return foundProvider, nil
}

func (s *Service) GetProviderProfileDetail(ctx context.Context, providerID int) (*readmodel.Profile, error) {
	if s.profileReader == nil {
		return nil, ErrProfileReaderNotConfigured
	}

	foundProvider, err := s.GetProviderProfile(ctx, providerID)
	if err != nil {
		return nil, err
	}

	ratingStats, err := s.profileReader.FindRatingStatsByProviderID(ctx, providerID)
	if err != nil {
		return nil, fmt.Errorf("finding provider rating stats: %w", err)
	}

	workOrders, err := s.profileReader.FindPaidWorkHistoryByProviderID(ctx, providerID)
	if err != nil {
		return nil, fmt.Errorf("finding provider paid work history: %w", err)
	}
	if workOrders == nil {
		workOrders = []readmodel.WorkOrder{}
	}
	if s.identityApprovalReader == nil {
		return nil, ErrIdentityApprovalReaderNotConfigured
	}
	identityApprovedByProviderID, err := s.identityApprovalReader.FindApprovedByProviderIDs(ctx, []int{foundProvider.ID()})
	if err != nil {
		return nil, fmt.Errorf("finding approved provider identity for profile: %w", err)
	}

	ratingSummary := ratingStats.Summary()
	coverageZones := make([]readmodel.CoverageZone, 0, len(foundProvider.CoverageZones))
	for _, zone := range foundProvider.CoverageZones {
		coverageZones = append(coverageZones, readmodel.CoverageZone{ID: zone.ID, Name: zone.Name})
	}

	return &readmodel.Profile{
		ID:               foundProvider.ID(),
		Name:             foundProvider.Name(),
		Surname:          foundProvider.Surname(),
		ProfilePhoto:     foundProvider.ProfilePhoto(),
		CategoryID:       categoryID(foundProvider),
		CategoryName:     categoryName(foundProvider),
		RatingAverage:    ratingSummary.Average,
		RatingCount:      ratingSummary.Count,
		IdentityVerified: identityApprovedByProviderID[foundProvider.ID()],
		WorkOrders:       workOrders,
		CoverageZones:    coverageZones,
	}, nil
}

func categoryID(foundProvider *Provider) int {
	if foundProvider.Category == nil {
		return 0
	}
	return foundProvider.Category.ID
}

func categoryName(foundProvider *Provider) string {
	if foundProvider.Category == nil {
		return ""
	}
	return foundProvider.Category.Name
}

func (s *Service) validateCategory(ctx context.Context, categoryID int) (*category.Category, error) {
	if categoryID <= 0 {
		return nil, category.ErrIDRequired
	}

	existingCategory, err := s.categoryFinder.FindByID(ctx, categoryID)
	if err != nil {
		return nil, err
	}

	return existingCategory, nil
}

func (s *Service) validateProfilePhoto(ctx context.Context, authID, profilePhotoFileID string) error {
	if profilePhotoFileID == "" {
		return filedomain.ErrProfilePhotoRequired
	}
	err := s.fileService.ValidateProfilePhoto(ctx, authID, profilePhotoFileID)
	if errors.Is(err, filedomain.ErrProfilePhotoRequired) || errors.Is(err, filedomain.ErrProfilePhotoNotAvailable) {
		return err
	}
	if err != nil {
		return filedomain.ErrProfilePhotoNotAvailable
	}
	return nil
}
