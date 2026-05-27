package repositories

import (
	"contentsy/models"

	"gorm.io/gorm"
)

type AttachmentRepository interface {
	GetByID(id uint) (*models.Attachment, error)
	GetByPostID(postID uint) ([]models.Attachment, error)
	Create(attachment *models.Attachment) error
	Update(attachment *models.Attachment) error
	Delete(attachment *models.Attachment) error
}

type attachmentRepo struct {
	db *gorm.DB
}

func NewAttachmentRepository(db *gorm.DB) AttachmentRepository {
	return &attachmentRepo{db: db}
}

func (r *attachmentRepo) GetByID(id uint) (*models.Attachment, error) {
	var a models.Attachment
	result := r.db.First(&a, id)
	return &a, result.Error
}

func (r *attachmentRepo) GetByPostID(postID uint) ([]models.Attachment, error) {
	var attachments []models.Attachment
	err := r.db.Where("post_id = ?", postID).Order("position ASC").Find(&attachments).Error
	return attachments, err
}

func (r *attachmentRepo) Create(attachment *models.Attachment) error {
	return r.db.Create(attachment).Error
}

func (r *attachmentRepo) Update(attachment *models.Attachment) error {
	return r.db.Save(attachment).Error
}

func (r *attachmentRepo) Delete(attachment *models.Attachment) error {
	return r.db.Delete(attachment).Error
}