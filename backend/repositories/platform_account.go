package repositories

import (
	"contentsy/models"

	"gorm.io/gorm"
)

type PlatformAccountFilter struct {
	OwnerID    uint
	PlatformID uint
	IsActive   *bool
}

type PlatformAccountRepository interface {
	GetByID(id uint) (*models.PlatformAccount, error)
	GetByOwner(filter PlatformAccountFilter) ([]models.PlatformAccount, error)
	Create(account *models.PlatformAccount) error
	Update(account *models.PlatformAccount) error
	Delete(account *models.PlatformAccount) error
	GetByPlatformAndUsername(platformID uint, username string) (*models.PlatformAccount, error)
}

type platformAccountRepo struct {
	db *gorm.DB
}

func NewPlatformAccountRepository(db *gorm.DB) PlatformAccountRepository {
	return &platformAccountRepo{db: db}
}

func (r *platformAccountRepo) GetByID(id uint) (*models.PlatformAccount, error) {
	var a models.PlatformAccount
	result := r.db.Preload("Platform").First(&a, id)
	return &a, result.Error
}

func (r *platformAccountRepo) GetByOwner(filter PlatformAccountFilter) ([]models.PlatformAccount, error) {
	query := r.db.Where("owner_id = ?", filter.OwnerID)

	if filter.PlatformID > 0 {
		query = query.Where("platform_id = ?", filter.PlatformID)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}

	var accounts []models.PlatformAccount
	err := query.Preload("Platform").Find(&accounts).Error
	return accounts, err
}

func (r *platformAccountRepo) GetByPlatformAndUsername(platformID uint, username string) (*models.PlatformAccount, error) {
	var a models.PlatformAccount
	result := r.db.Where("platform_id = ? AND username = ?", platformID, username).First(&a)
	return &a, result.Error
}

func (r *platformAccountRepo) Create(account *models.PlatformAccount) error {
	return r.db.Create(account).Error
}

func (r *platformAccountRepo) Update(account *models.PlatformAccount) error {
	return r.db.Save(account).Error
}

func (r *platformAccountRepo) Delete(account *models.PlatformAccount) error {
	return r.db.Delete(account).Error
}