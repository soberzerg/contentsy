package repositories

import (
	"contentsy/models"
	"time"

	"gorm.io/gorm"
)

type PublicationFilter struct {
	OwnerID     uint
	PostID      uint
	PlatformID  uint
	Status      string
	StartDate   *time.Time
	EndDate     *time.Time
	Limit       int
	Offset      int
}

type PublicationRepository interface {
	GetByID(id uint) (*models.Publication, error)
	GetByOwner(filter PublicationFilter) ([]models.Publication, int64, error)
	Create(publication *models.Publication) error
	Update(publication *models.Publication) error
	Delete(publication *models.Publication) error
	GetByScheduledRange(ownerID uint, start, end time.Time) ([]models.Publication, error)
	GetPendingForPublish() ([]models.Publication, error)
}

type publicationRepo struct {
	db *gorm.DB
}

func NewPublicationRepository(db *gorm.DB) PublicationRepository {
	return &publicationRepo{db: db}
}

func (r *publicationRepo) GetByID(id uint) (*models.Publication, error) {
	var p models.Publication
	result := r.db.First(&p, id)
	return &p, result.Error
}

func (r *publicationRepo) GetByOwner(filter PublicationFilter) ([]models.Publication, int64, error) {
	query := r.db.Model(&models.Publication{}).Where("owner_id = ?", filter.OwnerID)

	if filter.PostID > 0 {
		query = query.Where("post_id = ?", filter.PostID)
	}
	if filter.PlatformID > 0 {
		query = query.Where("platform_id = ?", filter.PlatformID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.StartDate != nil {
		query = query.Where("scheduled_at >= ?", *filter.StartDate)
	}
	if filter.EndDate != nil {
		query = query.Where("scheduled_at <= ?", *filter.EndDate)
	}

	var total int64
	query.Count(&total)

	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	var pubs []models.Publication
	err := query.Preload("Post").Preload("Platform").Find(&pubs).Error
	return pubs, total, err
}

func (r *publicationRepo) Create(publication *models.Publication) error {
	return r.db.Create(publication).Error
}

func (r *publicationRepo) Update(publication *models.Publication) error {
	return r.db.Save(publication).Error
}

func (r *publicationRepo) Delete(publication *models.Publication) error {
	return r.db.Delete(publication).Error
}

func (r *publicationRepo) GetByScheduledRange(ownerID uint, start, end time.Time) ([]models.Publication, error) {
	var pubs []models.Publication
	err := r.db.Where("owner_id = ? AND scheduled_at >= ? AND scheduled_at <= ? AND status = ?",
		ownerID, start, end, "scheduled").
		Preload("Post").Preload("Platform").Find(&pubs).Error
	return pubs, err
}

func (r *publicationRepo) GetPendingForPublish() ([]models.Publication, error) {
	var pubs []models.Publication
	err := r.db.Where("status = ? AND scheduled_at IS NOT NULL AND scheduled_at <= ?",
		"scheduled", time.Now()).
		Preload("Post").Preload("Platform").Find(&pubs).Error
	return pubs, err
}