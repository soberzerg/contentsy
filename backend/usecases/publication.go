package usecases

import (
	"contentsy/models"
	"contentsy/repositories"
	"time"
)

type SchedulePublicationInput struct {
	OwnerID          uint   `json:"-"`
	PostID           uint   `json:"post_id"`
	PlatformID       uint   `json:"platform_id"`
	PlatformAccountID uint   `json:"platform_account_id"`
	ScheduledAt      string `json:"scheduled_at"`
}

type PublishNowInput struct {
	OwnerID          uint   `json:"-"`
	PostID           uint   `json:"post_id"`
	PlatformID       uint   `json:"platform_id"`
	PlatformAccountID uint   `json:"platform_account_id"`
}

type PublicationUseCase struct {
	pubRepo       repositories.PublicationRepository
	postRepo      repositories.PostRepository
	platformRepo  repositories.PlatformRepository
	accountRepo   repositories.PlatformAccountRepository
}

func NewPublicationUseCase(
	pubRepo repositories.PublicationRepository,
	postRepo repositories.PostRepository,
	platformRepo repositories.PlatformRepository,
	accountRepo repositories.PlatformAccountRepository,
) *PublicationUseCase {
	return &PublicationUseCase{
		pubRepo:      pubRepo,
		postRepo:     postRepo,
		platformRepo: platformRepo,
		accountRepo:  accountRepo,
	}
}

func (uc *PublicationUseCase) SchedulePublication(input SchedulePublicationInput) (*models.Publication, error) {
	// Verify post belongs to owner
	post, err := uc.postRepo.GetByID(input.PostID)
	if err != nil || post.ID == 0 {
		return nil, ErrNotFound
	}
	if post.OwnerID != input.OwnerID {
		return nil, ErrUnauthorized
	}

	// Verify platform exists
	_, err = uc.platformRepo.GetByID(input.PlatformID)
	if err != nil {
		return nil, ErrNotFound
	}

	scheduledAt, err := time.Parse(time.RFC3339, input.ScheduledAt)
	if err != nil {
		return nil, ErrInvalidInput
	}

	pub := &models.Publication{
		OwnerID:           input.OwnerID,
		PostID:            input.PostID,
		PlatformID:        input.PlatformID,
		PlatformAccountID: input.PlatformAccountID,
		ScheduledAt:       &scheduledAt,
		Status:            "scheduled",
	}

	if err := uc.pubRepo.Create(pub); err != nil {
		return nil, err
	}

	// Update post status to scheduled
	post.Status = "scheduled"
	uc.postRepo.Update(post)

	return pub, nil
}

func (uc *PublicationUseCase) PublishNow(input PublishNowInput) (*models.Publication, error) {
	post, err := uc.postRepo.GetByID(input.PostID)
	if err != nil || post.ID == 0 {
		return nil, ErrNotFound
	}
	if post.OwnerID != input.OwnerID {
		return nil, ErrUnauthorized
	}

	platform, err := uc.platformRepo.GetByID(input.PlatformID)
	if err != nil {
		return nil, ErrNotFound
	}

	account, err := uc.accountRepo.GetByID(input.PlatformAccountID)
	if err != nil {
		return nil, ErrNotFound
	}
	_ = account

	now := time.Now()
	pub := &models.Publication{
		OwnerID:           input.OwnerID,
		PostID:            input.PostID,
		PlatformID:        input.PlatformID,
		PlatformAccountID: input.PlatformAccountID,
		PublishedAt:       &now,
		Status:            "published",
	}

	if err := uc.pubRepo.Create(pub); err != nil {
		return nil, err
	}

	// Update post status
	post.Status = "published"
	uc.postRepo.Update(post)

	pub.Platform = *platform
	return pub, nil
}

func (uc *PublicationUseCase) GetCalendar(ownerID uint, startDate, endDate string) ([]models.Publication, error) {
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, ErrInvalidInput
	}
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, ErrInvalidInput
	}
	end = end.Add(24*time.Hour - time.Second)

	return uc.pubRepo.GetByScheduledRange(ownerID, start, end)
}

func (uc *PublicationUseCase) List(filter repositories.PublicationFilter) ([]models.Publication, int64, error) {
	return uc.pubRepo.GetByOwner(filter)
}