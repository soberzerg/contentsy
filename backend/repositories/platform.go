package repositories

import (
	"contentsy/models"

	"gorm.io/gorm"
)

type PlatformRepository interface {
	GetByID(id uint) (*models.Platform, error)
	GetAll() ([]models.Platform, error)
	Create(platform *models.Platform) error
	Update(platform *models.Platform) error
	Delete(platform *models.Platform) error
	GetByCode(code string) (*models.Platform, error)
}

type platformRepo struct {
	db *gorm.DB
}

func NewPlatformRepository(db *gorm.DB) PlatformRepository {
	return &platformRepo{db: db}
}

func (r *platformRepo) GetByID(id uint) (*models.Platform, error) {
	var p models.Platform
	result := r.db.First(&p, id)
	return &p, result.Error
}

func (r *platformRepo) GetAll() ([]models.Platform, error) {
	var platforms []models.Platform
	err := r.db.Find(&platforms).Error
	return platforms, err
}

func (r *platformRepo) GetByCode(code string) (*models.Platform, error) {
	var p models.Platform
	result := r.db.Where("code = ?", code).First(&p)
	return &p, result.Error
}

func (r *platformRepo) Create(platform *models.Platform) error {
	return r.db.Create(platform).Error
}

func (r *platformRepo) Update(platform *models.Platform) error {
	return r.db.Save(platform).Error
}

func (r *platformRepo) Delete(platform *models.Platform) error {
	return r.db.Delete(platform).Error
}