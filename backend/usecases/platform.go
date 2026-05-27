package usecases

import (
	"contentsy/models"
	"contentsy/repositories"
)

type PlatformUseCase struct {
	platformRepo repositories.PlatformRepository
	accountRepo  repositories.PlatformAccountRepository
}

func NewPlatformUseCase(
	platformRepo repositories.PlatformRepository,
	accountRepo repositories.PlatformAccountRepository,
) *PlatformUseCase {
	return &PlatformUseCase{
		platformRepo: platformRepo,
		accountRepo:  accountRepo,
	}
}

type CreatePlatformInput struct {
	Name    string `json:"name"`
	Code    string `json:"code"`
	IconURL string `json:"icon_url"`
	Color   string `json:"color"`
}

type CreatePlatformAccountInput struct {
	OwnerID      uint   `json:"-"`
	PlatformID   uint   `json:"platform_id"`
	Username     string `json:"username"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresAt    string `json:"expires_at"`
	IsActive     bool   `json:"is_active"`
}

func (uc *PlatformUseCase) ListPlatforms() ([]models.Platform, error) {
	return uc.platformRepo.GetAll()
}

func (uc *PlatformUseCase) CreatePlatform(input CreatePlatformInput) (*models.Platform, error) {
	platform := &models.Platform{
		Name:    input.Name,
		Code:    input.Code,
		IconURL: input.IconURL,
		Color:   input.Color,
	}

	if err := uc.platformRepo.Create(platform); err != nil {
		return nil, err
	}

	return platform, nil
}

func (uc *PlatformUseCase) ListAccounts(ownerID uint) ([]models.PlatformAccount, error) {
	return uc.accountRepo.GetByOwner(repositories.PlatformAccountFilter{OwnerID: ownerID})
}

func (uc *PlatformUseCase) CreateAccount(input CreatePlatformAccountInput) (*models.PlatformAccount, error) {
	// Verify platform exists
	_, err := uc.platformRepo.GetByID(input.PlatformID)
	if err != nil {
		return nil, ErrNotFound
	}

	account := &models.PlatformAccount{
		OwnerID:     input.OwnerID,
		PlatformID:  input.PlatformID,
		Username:    input.Username,
		AccessToken: input.AccessToken,
		IsActive:    input.IsActive,
	}

	if input.RefreshToken != "" {
		account.RefreshToken = input.RefreshToken
	}

	if err := uc.accountRepo.Create(account); err != nil {
		return nil, err
	}

	return account, nil
}

func (uc *PlatformUseCase) UpdateAccount(id uint, ownerID uint, input CreatePlatformAccountInput) (*models.PlatformAccount, error) {
	account, err := uc.accountRepo.GetByID(id)
	if err != nil || account.ID == 0 {
		return nil, ErrNotFound
	}
	if account.OwnerID != ownerID {
		return nil, ErrUnauthorized
	}

	if input.Username != "" {
		account.Username = input.Username
	}
	if input.AccessToken != "" {
		account.AccessToken = input.AccessToken
	}
	if input.RefreshToken != "" {
		account.RefreshToken = input.RefreshToken
	}
	account.IsActive = input.IsActive

	if err := uc.accountRepo.Update(account); err != nil {
		return nil, err
	}

	return account, nil
}

func (uc *PlatformUseCase) DeleteAccount(id uint, ownerID uint) error {
	account, err := uc.accountRepo.GetByID(id)
	if err != nil || account.ID == 0 {
		return ErrNotFound
	}
	if account.OwnerID != ownerID {
		return ErrUnauthorized
	}

	return uc.accountRepo.Delete(account)
}