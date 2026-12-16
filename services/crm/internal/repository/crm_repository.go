package repository

import (
	"context"
	"errors"

	"talabat/common/errs"
	"talabat/services/crm/internal/model"

	"gorm.io/gorm"
)

type Repository interface {
	CreateLead(ctx context.Context, lead *model.Lead) error
	GetLeadByID(ctx context.Context, id string) (*model.Lead, error)
	// ListLeads filters by status and assignedTo when they are not empty.
	ListLeads(ctx context.Context, status, assignedTo string, offset, limit int) ([]model.Lead, int64, error)
	UpdateLead(ctx context.Context, lead *model.Lead) error
	DeleteLead(ctx context.Context, id string) error
	CreateInteraction(ctx context.Context, interaction *model.Interaction) error
	// ListInteractions filters by leadID when it is not empty.
	ListInteractions(ctx context.Context, leadID string, offset, limit int) ([]model.Interaction, int64, error)
}

type GormRepository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

// Migrate is for development and tests only. Production uses migrations.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&model.Lead{}, &model.Interaction{})
}

func (r *GormRepository) CreateLead(ctx context.Context, lead *model.Lead) error {
	return r.db.WithContext(ctx).Create(lead).Error
}

func (r *GormRepository) GetLeadByID(ctx context.Context, id string) (*model.Lead, error) {
	var lead model.Lead
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&lead).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &lead, nil
}

func (r *GormRepository) ListLeads(ctx context.Context, status, assignedTo string, offset, limit int) ([]model.Lead, int64, error) {
	dbQuery := r.db.WithContext(ctx).Model(&model.Lead{})
	if status != "" {
		dbQuery = dbQuery.Where("status = ?", status)
	}
	if assignedTo != "" {
		dbQuery = dbQuery.Where("assigned_to = ?", assignedTo)
	}
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var leads []model.Lead
	if err := dbQuery.Order("created_at DESC").Offset(offset).Limit(limit).Find(&leads).Error; err != nil {
		return nil, 0, err
	}
	return leads, total, nil
}

func (r *GormRepository) UpdateLead(ctx context.Context, lead *model.Lead) error {
	result := r.db.WithContext(ctx).Model(&model.Lead{}).Where("id = ?", lead.ID).Updates(map[string]any{
		"name":        lead.Name,
		"email":       lead.Email,
		"phone":       lead.Phone,
		"company":     lead.Company,
		"status":      lead.Status,
		"assigned_to": lead.AssignedTo,
		"updated_at":  lead.UpdatedAt,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *GormRepository) DeleteLead(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Lead{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *GormRepository) CreateInteraction(ctx context.Context, interaction *model.Interaction) error {
	return r.db.WithContext(ctx).Create(interaction).Error
}

func (r *GormRepository) ListInteractions(ctx context.Context, leadID string, offset, limit int) ([]model.Interaction, int64, error) {
	dbQuery := r.db.WithContext(ctx).Model(&model.Interaction{})
	if leadID != "" {
		dbQuery = dbQuery.Where("lead_id = ?", leadID)
	}
	var total int64
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var interactions []model.Interaction
	if err := dbQuery.Order("created_at DESC").Offset(offset).Limit(limit).Find(&interactions).Error; err != nil {
		return nil, 0, err
	}
	return interactions, total, nil
}
