package repository

import (
	"org-api/internal/models"

	"gorm.io/gorm"
)

type EmployeeRepository interface {
	Create(employee *models.Employee) error
	FindByDepartmentID(departmentID uint) ([]models.Employee, error)
	ReassignFromDepartments(departmentIDs []uint, targetID uint) error
}

type employeeRepository struct {
	db *gorm.DB
}

func NewEmployeeRepository(db *gorm.DB) EmployeeRepository {
	return &employeeRepository{db: db}
}

func (r *employeeRepository) Create(employee *models.Employee) error {
	return r.db.Create(employee).Error
}

func (r *employeeRepository) FindByDepartmentID(departmentID uint) ([]models.Employee, error) {
	var employees []models.Employee
	err := r.db.Where("department_id = ?", departmentID).
		Order("created_at ASC, full_name ASC").
		Find(&employees).Error
	return employees, err
}

func (r *employeeRepository) ReassignFromDepartments(departmentIDs []uint, targetID uint) error {
	if len(departmentIDs) == 0 {
		return nil
	}
	return r.db.Model(&models.Employee{}).
		Where("department_id IN ?", departmentIDs).
		Update("department_id", targetID).
		Error
}
