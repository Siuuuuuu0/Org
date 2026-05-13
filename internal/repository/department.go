package repository

import (
	"errors"

	"org-api/internal/models"

	"gorm.io/gorm"
)

type DepartmentRepository interface {
	Create(dep *models.Department) error
	FindByID(id uint) (*models.Department, error)
	Update(dep *models.Department) error
	Delete(id uint) error
	DeleteSubtree(id uint) error
	FindChildren(parentID uint) ([]models.Department, error)
	Exists(id uint) (bool, error)
	NameExistsInParent(name string, parentID *uint, excludeID *uint) (bool, error)
}

type departmentRepository struct {
	db *gorm.DB
}

func NewDepartmentRepository(db *gorm.DB) DepartmentRepository {
	return &departmentRepository{db: db}
}

func (r *departmentRepository) Create(dep *models.Department) error {
	return r.db.Create(dep).Error
}

func (r *departmentRepository) FindByID(id uint) (*models.Department, error) {
	var dep models.Department
	err := r.db.First(&dep, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &dep, err
}

func (r *departmentRepository) Update(dep *models.Department) error {
	return r.db.Save(dep).Error
}

func (r *departmentRepository) Delete(id uint) error {
	result := r.db.Delete(&models.Department{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *departmentRepository) DeleteSubtree(id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var ids []uint
		if err := tx.Raw(`
			WITH RECURSIVE subtree AS (
				SELECT id FROM departments WHERE id = ?
				UNION ALL
				SELECT d.id FROM departments d
				INNER JOIN subtree s ON d.parent_id = s.id
			)
			SELECT id FROM subtree
		`, id).Scan(&ids).Error; err != nil {
			return err
		}

		if len(ids) == 0 {
			return ErrNotFound
		}

		if err := tx.Where("department_id IN ?", ids).Delete(&models.Employee{}).Error; err != nil {
			return err
		}

		return tx.Where("id IN ?", ids).Delete(&models.Department{}).Error
	})
}

func (r *departmentRepository) FindChildren(parentID uint) ([]models.Department, error) {
	var deps []models.Department
	err := r.db.Where("parent_id = ?", parentID).Order("created_at ASC").Find(&deps).Error
	return deps, err
}

func (r *departmentRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&models.Department{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

func (r *departmentRepository) NameExistsInParent(name string, parentID *uint, excludeID *uint) (bool, error) {
	query := r.db.Model(&models.Department{}).Where("LOWER(name) = LOWER(?)", name)

	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}

	if excludeID != nil {
		query = query.Where("id <> ?", *excludeID)
	}

	var count int64
	err := query.Count(&count).Error
	return count > 0, err
}
