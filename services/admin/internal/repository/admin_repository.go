package repository

import (
	"context"
	"errors"
	"strings"

	"talabat/common/errs"
	"talabat/services/admin/internal/model"

	"gorm.io/gorm"
)

type Repository interface {
	CreateAdmin(ctx context.Context, admin *model.Admin) error
	GetAdminByID(ctx context.Context, id string) (*model.Admin, error)
	GetAdminByEmail(ctx context.Context, email string) (*model.Admin, error)
	ListAdmins(ctx context.Context, role string, offset, limit int) ([]model.Admin, int64, error)
	UpdateAdmin(ctx context.Context, admin *model.Admin) error
	DeleteAdmin(ctx context.Context, id string) error

	CreateRole(ctx context.Context, role *model.Role) error
	GetRoleByID(ctx context.Context, id string) (*model.Role, error)
	GetRoleByName(ctx context.Context, name string) (*model.Role, error)
	ListRoles(ctx context.Context, offset, limit int) ([]model.Role, int64, error)
	UpdateRole(ctx context.Context, role *model.Role) error
	DeleteRole(ctx context.Context, id string) error

	CreatePolicy(ctx context.Context, policy *model.Policy) error
	GetPolicyByID(ctx context.Context, id string) (*model.Policy, error)
	FindPolicy(ctx context.Context, role, resource, action string) (*model.Policy, error)
	ListPolicies(ctx context.Context, role, resource string, offset, limit int) ([]model.Policy, int64, error)
	ListAllPolicies(ctx context.Context) ([]model.Policy, error)
	UpdatePolicy(ctx context.Context, policy *model.Policy) error
	DeletePolicy(ctx context.Context, id string) error
	DeletePoliciesByRole(ctx context.Context, role string) error
}

type GormRepository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *GormRepository {
	return &GormRepository{db: db}
}

// Migrate is for development and tests only. Production uses migrations.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&model.Admin{}, &model.Role{}, &model.Policy{})
}

func (r *GormRepository) CreateAdmin(ctx context.Context, admin *model.Admin) error {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Admin{}).Where("email = ?", admin.Email).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errs.ErrAlreadyExists
	}
	if err := r.db.WithContext(ctx).Create(admin).Error; err != nil {
		if isDuplicateError(err) {
			return errs.ErrAlreadyExists
		}
		return err
	}
	return nil
}

func (r *GormRepository) GetAdminByID(ctx context.Context, id string) (*model.Admin, error) {
	var admin model.Admin
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&admin).Error; err != nil {
		return nil, mapNotFound(err)
	}
	return &admin, nil
}

func (r *GormRepository) GetAdminByEmail(ctx context.Context, email string) (*model.Admin, error) {
	var admin model.Admin
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&admin).Error; err != nil {
		return nil, mapNotFound(err)
	}
	return &admin, nil
}

func (r *GormRepository) ListAdmins(ctx context.Context, role string, offset, limit int) ([]model.Admin, int64, error) {
	query := r.db.WithContext(ctx).Model(&model.Admin{})
	if role != "" {
		query = query.Where("role = ?", role)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var admins []model.Admin
	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&admins).Error; err != nil {
		return nil, 0, err
	}
	return admins, total, nil
}

func (r *GormRepository) UpdateAdmin(ctx context.Context, admin *model.Admin) error {
	result := r.db.WithContext(ctx).Model(&model.Admin{}).Where("id = ?", admin.ID).Updates(map[string]any{
		"name":   admin.Name,
		"role":   admin.Role,
		"active": admin.Active,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *GormRepository) DeleteAdmin(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Admin{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *GormRepository) CreateRole(ctx context.Context, role *model.Role) error {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Role{}).Where("name = ?", role.Name).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errs.ErrAlreadyExists
	}
	if err := r.db.WithContext(ctx).Create(role).Error; err != nil {
		if isDuplicateError(err) {
			return errs.ErrAlreadyExists
		}
		return err
	}
	return nil
}

func (r *GormRepository) GetRoleByID(ctx context.Context, id string) (*model.Role, error) {
	var role model.Role
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&role).Error; err != nil {
		return nil, mapNotFound(err)
	}
	return &role, nil
}

func (r *GormRepository) GetRoleByName(ctx context.Context, name string) (*model.Role, error) {
	var role model.Role
	if err := r.db.WithContext(ctx).Where("name = ?", name).First(&role).Error; err != nil {
		return nil, mapNotFound(err)
	}
	return &role, nil
}

func (r *GormRepository) ListRoles(ctx context.Context, offset, limit int) ([]model.Role, int64, error) {
	query := r.db.WithContext(ctx).Model(&model.Role{})
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var roles []model.Role
	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&roles).Error; err != nil {
		return nil, 0, err
	}
	return roles, total, nil
}

func (r *GormRepository) UpdateRole(ctx context.Context, role *model.Role) error {
	result := r.db.WithContext(ctx).Model(&model.Role{}).Where("id = ?", role.ID).Updates(map[string]any{
		"description": role.Description,
		"permissions": role.Permissions,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *GormRepository) DeleteRole(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Role{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *GormRepository) CreatePolicy(ctx context.Context, policy *model.Policy) error {
	if err := r.db.WithContext(ctx).Create(policy).Error; err != nil {
		if isDuplicateError(err) {
			return errs.ErrAlreadyExists
		}
		return err
	}
	return nil
}

func (r *GormRepository) GetPolicyByID(ctx context.Context, id string) (*model.Policy, error) {
	var policy model.Policy
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&policy).Error; err != nil {
		return nil, mapNotFound(err)
	}
	return &policy, nil
}

func (r *GormRepository) FindPolicy(ctx context.Context, role, resource, action string) (*model.Policy, error) {
	var policy model.Policy
	if err := r.db.WithContext(ctx).
		Where("role = ? AND resource = ? AND action = ?", role, resource, action).
		First(&policy).Error; err != nil {
		return nil, mapNotFound(err)
	}
	return &policy, nil
}

func (r *GormRepository) ListPolicies(ctx context.Context, role, resource string, offset, limit int) ([]model.Policy, int64, error) {
	query := r.db.WithContext(ctx).Model(&model.Policy{})
	if role != "" {
		query = query.Where("role = ?", role)
	}
	if resource != "" {
		query = query.Where("resource = ?", resource)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var policies []model.Policy
	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&policies).Error; err != nil {
		return nil, 0, err
	}
	return policies, total, nil
}

func (r *GormRepository) ListAllPolicies(ctx context.Context) ([]model.Policy, error) {
	var policies []model.Policy
	if err := r.db.WithContext(ctx).Order("created_at ASC").Find(&policies).Error; err != nil {
		return nil, err
	}
	return policies, nil
}

func (r *GormRepository) UpdatePolicy(ctx context.Context, policy *model.Policy) error {
	result := r.db.WithContext(ctx).Model(&model.Policy{}).Where("id = ?", policy.ID).Updates(map[string]any{
		"resource": policy.Resource,
		"action":   policy.Action,
	})
	if result.Error != nil {
		if isDuplicateError(result.Error) {
			return errs.ErrAlreadyExists
		}
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *GormRepository) DeletePolicy(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Policy{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *GormRepository) DeletePoliciesByRole(ctx context.Context, role string) error {
	return r.db.WithContext(ctx).Where("role = ?", role).Delete(&model.Policy{}).Error
}

func mapNotFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errs.ErrNotFound
	}
	return err
}

func isDuplicateError(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "unique constraint") ||
		strings.Contains(message, "duplicate entry") ||
		strings.Contains(message, "duplicate key")
}
