package jobrequest

import (
	"context"
	"errors"
	"fmt"

	"github.com/LoResuelvo/loresuelvo-api/internal/domain/clock"
	"github.com/LoResuelvo/loresuelvo-api/internal/domain/consumer"
	"github.com/LoResuelvo/loresuelvo-api/internal/domain/conversation"
	filedomain "github.com/LoResuelvo/loresuelvo-api/internal/domain/file"
	readmodel "github.com/LoResuelvo/loresuelvo-api/internal/domain/job_request/read_model"
	"github.com/LoResuelvo/loresuelvo-api/internal/domain/notification"
	"github.com/LoResuelvo/loresuelvo-api/internal/domain/provider"
)

type Service struct {
	creationUnit           CreationUnitOfWork
	repository             Repository
	userRepository         UserRepository
	conversationRepository ConversationRepository
	fileService            FileService
	clock                  clock.Clock
	notificationRepository NotificationStore
	notificator            notification.Notificator
}

func NewService(
	creationUnit CreationUnitOfWork,
	repository Repository,
	userRepository UserRepository,
	conversationRepository ConversationRepository,
	fileService FileService,
	clock clock.Clock,
	notificationRepository NotificationStore,
	notificator notification.Notificator,
) *Service {
	return &Service{
		creationUnit:           creationUnit,
		repository:             repository,
		userRepository:         userRepository,
		conversationRepository: conversationRepository,
		fileService:            fileService,
		clock:                  clock,
		notificationRepository: notificationRepository,
		notificator:            notificator,
	}
}

func (s *Service) Create(ctx context.Context, consumerAuthID string, providerID int, title, description string, imageFileIDs []string) (*JobRequest, error) {
	foundConsumer, err := s.consumerForJobRequest(ctx, consumerAuthID)
	if err != nil {
		return nil, err
	}
	consumerID := foundConsumer.ID()

	if err := s.ensureProviderExists(providerID); err != nil {
		return nil, err
	}

	if err := s.ensureNoOpenJobRequest(consumerID, providerID); err != nil {
		return nil, err
	}

	pendingConversation, err := conversation.NewPendingConversation(consumerID, providerID)
	if err != nil {
		return nil, err
	}
	images, err := s.jobRequestImages(ctx, consumerAuthID, imageFileIDs)
	if err != nil {
		return nil, err
	}

	jobRequest, err := New(consumerID, providerID, title, description, images)
	if err != nil {
		return nil, err
	}
	captureCurrentConsumerAddress(jobRequest, foundConsumer)
	jobRequest.CreatedOn = s.clock.Now().UTC()

	return s.saveNewRequest(ctx, *jobRequest, pendingConversation)
}

func (s *Service) jobRequestImages(ctx context.Context, consumerAuthID string, imageFileIDs []string) ([]filedomain.Image, error) {
	if len(imageFileIDs) == 0 {
		return []filedomain.Image{}, nil
	}
	images, err := s.fileService.PrepareJobRequestImages(ctx, consumerAuthID, imageFileIDs)
	if errors.Is(err, filedomain.ErrJobRequestImageNotAvailable) {
		return nil, ErrJobRequestImageNotAvailable
	}
	if err != nil {
		return nil, fmt.Errorf("validating job request images: %w", err)
	}
	return images, nil
}

func (s *Service) CreateFromChatbotAssessment(ctx context.Context, consumerAuthID string, chatbotConversationID, providerID int) (*JobRequest, error) {
	foundConsumer, err := s.consumerForJobRequest(ctx, consumerAuthID)
	if err != nil {
		return nil, err
	}
	consumerID := foundConsumer.ID()
	foundConversation, err := s.conversationRepository.FindByID(ctx, chatbotConversationID)
	if err != nil {
		return nil, err
	}
	chatbotConversation, ok := foundConversation.(*conversation.ChatBotConversation)
	if !ok || chatbotConversation.ConsumerID != consumerID {
		return nil, ErrChatbotConversationAccessDenied
	}
	assessment := chatbotConversation.CurrentAssessment
	if assessment == nil || assessment.Outcome == conversation.AssessmentCollectingInformation {
		return nil, ErrAssessmentNeedsMoreInformation
	}
	if !assessment.RequiresProfessional() || assessment.ProblemCategoryID == nil {
		return nil, ErrAssessmentNotContactable
	}
	foundProvider, err := s.userRepository.FindProviderByID(ctx, providerID)
	if err != nil {
		if errors.Is(err, provider.ErrDoesNotExist) {
			return nil, ErrProviderDoesNotExist
		}
		return nil, err
	}
	if !foundProvider.HasCategory(*assessment.ProblemCategoryID) {
		return nil, ErrProviderCategoryMismatch
	}
	if err := s.ensureNoOpenJobRequest(consumerID, providerID); err != nil {
		return nil, err
	}
	jobRequest, err := NewFromAssessment(consumerID, providerID, *assessment)
	if err != nil {
		return nil, err
	}
	captureCurrentConsumerAddress(jobRequest, foundConsumer)
	jobRequest.CreatedOn = s.clock.Now().UTC()
	pendingConversation, err := conversation.NewPendingConversation(consumerID, providerID)
	if err != nil {
		return nil, err
	}
	return s.saveNewRequest(ctx, *jobRequest, pendingConversation)
}

func (s *Service) GetJobRequests(ctx context.Context, userAuthID string) ([]readmodel.JobRequestSummary, error) {
	jobRequests, err := s.repository.FindByUserAuthID(userAuthID)
	if err != nil {
		return nil, err
	}
	for index := range jobRequests {
		if err := s.resolveSummaryImages(ctx, &jobRequests[index]); err != nil {
			return nil, err
		}
	}
	return jobRequests, nil
}

func (s *Service) GetConversationJobRequest(
	ctx context.Context,
	userAuthID string,
	conversationID int,
) (*readmodel.JobRequestSummary, error) {
	jobRequest, err := s.repository.FindOpenByConversationIDForUser(conversationID, userAuthID)
	if err != nil {
		return nil, err
	}
	if err := s.resolveSummaryImages(ctx, jobRequest); err != nil {
		return nil, err
	}
	return jobRequest, nil
}

func (s *Service) resolveSummaryImages(ctx context.Context, jobRequest *readmodel.JobRequestSummary) error {
	resolvedImages, err := s.fileService.ResolveJobRequestImages(ctx, fileImagesFromReadModelImages(jobRequest.Images))
	if errors.Is(err, filedomain.ErrJobRequestImageNotAvailable) {
		return ErrJobRequestImageNotAvailable
	}
	if err != nil {
		return fmt.Errorf("resolving job request images: %w", err)
	}
	jobRequest.Images = readModelImagesFromFileImages(resolvedImages)
	return nil
}

func (s *Service) Accept(ctx context.Context, providerAuthID string, jobRequestID int) (*JobRequest, error) {
	jobRequest, err := s.repository.FindByID(jobRequestID)
	if err != nil {
		return nil, err
	}

	providerID, err := s.userRepository.FindIDByAuthID(providerAuthID)
	if err != nil {
		return nil, ErrOnlyAssignedProviderCanAcceptJobRequest
	}

	if err := jobRequest.Accept(providerID); err != nil {
		return nil, err
	}

	linkedConversation, err := s.conversationRepository.FindByID(ctx, jobRequest.ConversationID)
	if err != nil {
		return nil, err
	}

	if err := linkedConversation.Activate(); err != nil {
		return nil, err
	}

	if _, err := s.conversationRepository.SaveConversation(ctx, linkedConversation); err != nil {
		return nil, err
	}

	if err := s.repository.SaveStatus(ctx, *jobRequest); err != nil {
		return nil, err
	}

	return jobRequest, nil
}

func (s *Service) consumerForJobRequest(ctx context.Context, consumerAuthID string) (*consumer.Consumer, error) {
	foundConsumer, err := s.userRepository.FindConsumerByAuthID(ctx, consumerAuthID)
	if err != nil || foundConsumer == nil {
		return nil, ErrOnlyConsumerCanCreateJobRequest
	}

	return foundConsumer, nil
}

func captureCurrentConsumerAddress(jobRequest *JobRequest, foundConsumer *consumer.Consumer) {
	address := foundConsumer.Address()
	if address.Validate() == nil {
		jobRequest.CaptureServiceAddress(address)
	}
}

func (s *Service) ensureProviderExists(providerID int) error {
	if providerID <= 0 {
		return ErrProviderRequired
	}

	exists, err := s.userRepository.ExistsProviderByID(providerID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrProviderDoesNotExist
	}

	return nil
}

func (s *Service) ensureNoOpenJobRequest(consumerID, providerID int) error {
	exists, err := s.repository.ExistsBetweenWithAnyStatus(consumerID, providerID, OpenStatuses())
	if err != nil {
		return err
	}
	if exists {
		return ErrAlreadyExists
	}

	return nil
}

func (s *Service) saveNewRequest(ctx context.Context, request JobRequest, pendingConversation conversation.Conversation) (*JobRequest, error) {
	var saved *JobRequest
	err := s.creationUnit.Execute(ctx, func(store CreationStore) error {
		currentCategory, err := store.FindProviderCategory(ctx, request.ProviderID)
		if errors.Is(err, provider.ErrDoesNotExist) {
			return ErrProviderDoesNotExist
		}
		if err != nil {
			return err
		}
		if err := currentCategory.RequireEnabled(); err != nil {
			return err
		}
		saved, err = store.SaveWithConversation(ctx, request, pendingConversation)
		return err
	})
	if err != nil {
		return nil, err
	}

	savedNotification, err := s.notificationRepository.Save(ctx, saved.CreateReceivedNotification(s.clock))
	if err != nil {
		return nil, err
	}
	if s.notificator != nil {
		if err := s.notificator.Notify(ctx, savedNotification); err != nil {
			return nil, err
		}
	}
	return saved, nil
}
