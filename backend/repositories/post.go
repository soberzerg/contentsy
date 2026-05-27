package repositories

import (
	"contentsy/models"
	"time"

	"gorm.io/gorm"
)

type PostFilter struct {
	OwnerID   uint
	Search    string
	Status    string
	Type      string
	StartDate *time.Time
	EndDate   *time.Time
	SortBy    string
	SortOrder string
	Limit     int
	Offset    int
}

type PostRepository interface {
	GetByID(id uint) (*models.Post, error)
	GetByOwner(filter PostFilter) ([]models.Post, int64, error)
	Create(post *models.Post) error
	Update(post *models.Post) error
	Delete(post *models.Post) error
	GetByIDWithAttachments(id uint) (*models.Post, error)
}

type postRepo struct {
	db *gorm.DB
}

func NewPostRepository(db *gorm.DB) PostRepository {
	return &postRepo{db: db}
}

func (r *postRepo) GetByID(id uint) (*models.Post, error) {
	var post models.Post
	result := r.db.First(&post, id)
	return &post, result.Error
}

func (r *postRepo) GetByIDWithAttachments(id uint) (*models.Post, error) {
	var post models.Post
	result := r.db.Preload("Attachments").Preload("Publications").First(&post, id)
	return &post, result.Error
}

func (r *postRepo) GetByOwner(filter PostFilter) ([]models.Post, int64, error) {
	query := r.db.Model(&models.Post{}).Where("owner_id = ?", filter.OwnerID)

	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where("title ILIKE ? OR content ILIKE ?", search, search)
	}

	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	if filter.Type != "" {
		query = query.Where("type = ?", filter.Type)
	}

	if filter.StartDate != nil {
		query = query.Where("created_at >= ?", *filter.StartDate)
	}

	if filter.EndDate != nil {
		query = query.Where("created_at <= ?", *filter.EndDate)
	}

	var total int64
	query.Count(&total)

	if filter.SortBy != "" {
		order := filter.SortOrder
		if order == "" {
			order = "desc"
		}
		query = query.Order(filter.SortBy + " " + order)
	} else {
		query = query.Order("created_at desc")
	}

	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	var posts []models.Post
	err := query.Find(&posts).Error
	return posts, total, err
}

func (r *postRepo) Create(post *models.Post) error {
	return r.db.Create(post).Error
}

func (r *postRepo) Update(post *models.Post) error {
	return r.db.Save(post).Error
}

func (r *postRepo) Delete(post *models.Post) error {
	return r.db.Delete(post).Error
}