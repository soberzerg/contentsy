package usecases

import (
	"contentsy/models"
	"contentsy/repositories"
)

type PostUseCase struct {
	postRepo repositories.PostRepository
}

func NewPostUseCase(postRepo repositories.PostRepository) *PostUseCase {
	return &PostUseCase{postRepo: postRepo}
}

type CreatePostInput struct {
	OwnerID uint   `json:"-"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Type    string `json:"type"`
}

type UpdatePostInput struct {
	Title   *string `json:"title"`
	Content *string `json:"content"`
	Type    *string `json:"type"`
	Status  *string `json:"status"`
}

func (uc *PostUseCase) Create(input CreatePostInput) (*models.Post, error) {
	postType := models.PostTypeText
	if input.Type != "" {
		pt := models.PostType(input.Type)
		if models.IsValidPostType(pt) {
			postType = pt
		}
	}

	post := &models.Post{
		OwnerID: input.OwnerID,
		Title:   input.Title,
		Content: input.Content,
		Type:    postType,
		Status:  "draft",
	}

	if err := uc.postRepo.Create(post); err != nil {
		return nil, err
	}

	return post, nil
}

func (uc *PostUseCase) Update(id uint, ownerID uint, input UpdatePostInput) (*models.Post, error) {
	post, err := uc.postRepo.GetByID(id)
	if err != nil || post.ID == 0 {
		return nil, ErrNotFound
	}
	if post.OwnerID != ownerID {
		return nil, ErrUnauthorized
	}

	if input.Title != nil {
		post.Title = *input.Title
	}
	if input.Content != nil {
		post.Content = *input.Content
	}
	if input.Type != nil {
		pt := models.PostType(*input.Type)
		if models.IsValidPostType(pt) {
			post.Type = pt
		}
	}
	if input.Status != nil {
		post.Status = *input.Status
	}

	if err := uc.postRepo.Update(post); err != nil {
		return nil, err
	}

	return post, nil
}

func (uc *PostUseCase) Delete(id uint, ownerID uint) error {
	post, err := uc.postRepo.GetByID(id)
	if err != nil || post.ID == 0 {
		return ErrNotFound
	}
	if post.OwnerID != ownerID {
		return ErrUnauthorized
	}

	return uc.postRepo.Delete(post)
}

func (uc *PostUseCase) List(filter repositories.PostFilter) ([]models.Post, int64, error) {
	return uc.postRepo.GetByOwner(filter)
}

func (uc *PostUseCase) GetByID(id uint, ownerID uint) (*models.Post, error) {
	post, err := uc.postRepo.GetByIDWithAttachments(id)
	if err != nil || post.ID == 0 {
		return nil, ErrNotFound
	}
	if post.OwnerID != ownerID {
		return nil, ErrUnauthorized
	}
	return post, nil
}