package repository

import (
	"context"

	"CatCafe/internal/domain"

	"gorm.io/gorm"
)

type CatRepository struct {
	DB *gorm.DB
}

func NewCatRepository(db *gorm.DB) *CatRepository {
	return &CatRepository{DB: db}
}

func (r *CatRepository) List(ctx context.Context) ([]domain.Cat, error) {
	var cats []domain.Cat

	err := r.DB.WithContext(ctx).Find(&cats).Error
	return cats, err
}

func (r *CatRepository) Get(ctx context.Context, id uint) (domain.Cat, error) {
	var cat domain.Cat

	err := r.DB.WithContext(ctx).First(&cat, id).Error
	return cat, err
}

func (r *CatRepository) Create(ctx context.Context, cat *domain.Cat) error {
	return r.DB.WithContext(ctx).Create(cat).Error
}

func (r *CatRepository) Update(ctx context.Context, cat *domain.Cat) error {
	return r.DB.WithContext(ctx).Save(cat).Error
}

func (r *CatRepository) Delete(ctx context.Context, id uint) error {
	result := r.DB.WithContext(ctx).Delete(&domain.Cat{}, id)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
