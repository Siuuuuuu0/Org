package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"org-api/internal/models"
	"org-api/internal/repository"
)

const (
	MaxNameLen  = 200
	MaxDepth    = 5
	DefaultDepth = 1
)

type OrgService struct {
	departments repository.DepartmentRepository
	employees   repository.EmployeeRepository
}

func NewOrgService(depRepo repository.DepartmentRepository, empRepo repository.EmployeeRepository) *OrgService {
	return &OrgService{
		departments: depRepo,
		employees:   empRepo,
	}
}

func (s *OrgService) CreateDepartment(name string, parentID *uint) (*models.Department, error) {
	name, err := normalizeRequired(name, "name")
	if err != nil {
		return nil, err
	}

	if parentID != nil {
		exists, err := s.departments.Exists(*parentID)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrNotFound
		}
	}

	duplicate, err := s.departments.NameExistsInParent(name, parentID, nil)
	if err != nil {
		return nil, err
	}
	if duplicate {
		return nil, fmt.Errorf("%w: department name must be unique inside one parent", ErrConflict)
	}

	dep := &models.Department{
		Name:     name,
		ParentID: parentID,
	}
	if err := s.departments.Create(dep); err != nil {
		return nil, err
	}
	return dep, nil
}

func (s *OrgService) CreateEmployee(departmentID uint, fullName, position string, hiredAt *time.Time) (*models.Employee, error) {
	fullName, err := normalizeRequired(fullName, "full_name")
	if err != nil {
		return nil, err
	}

	position, err = normalizeRequired(position, "position")
	if err != nil {
		return nil, err
	}

	exists, err := s.departments.Exists(departmentID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}

	employee := &models.Employee{
		DepartmentID: departmentID,
		FullName:     fullName,
		Position:     position,
		HiredAt:      hiredAt,
	}
	if err := s.employees.Create(employee); err != nil {
		return nil, err
	}
	return employee, nil
}

func (s *OrgService) GetDepartmentTree(id uint, depth int, includeEmployees bool) (*models.DepartmentTree, error) {
	if depth < 0 {
		depth = DefaultDepth
	}
	if depth > MaxDepth {
		depth = MaxDepth
	}

	return s.buildTree(id, depth, includeEmployees)
}

func (s *OrgService) UpdateDepartment(id uint, name *string, parentID *uint, parentIDProvided bool) (*models.Department, error) {
	dep, err := s.departments.FindByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if name != nil {
		normalized, err := normalizeRequired(*name, "name")
		if err != nil {
			return nil, err
		}
		dep.Name = normalized
	}

	if parentIDProvided {
		if parentID != nil {
			if *parentID == id {
				return nil, ErrCycle
			}
			exists, err := s.departments.Exists(*parentID)
			if err != nil {
				return nil, err
			}
			if !exists {
				return nil, ErrNotFound
			}
			inSubtree, err := s.isDescendant(*parentID, id)
			if err != nil {
				return nil, err
			}
			if inSubtree {
				return nil, ErrCycle
			}
		}
		dep.ParentID = parentID
	}

	duplicate, err := s.departments.NameExistsInParent(dep.Name, dep.ParentID, &dep.ID)
	if err != nil {
		return nil, err
	}
	if duplicate {
		return nil, fmt.Errorf("%w: department name must be unique inside one parent", ErrConflict)
	}

	if err := s.departments.Update(dep); err != nil {
		return nil, err
	}
	return dep, nil
}

func (s *OrgService) DeleteDepartment(id uint, mode string, reassignToDepartmentID *uint) error {
	exists, err := s.departments.Exists(id)
	if err != nil {
		return err
	}
	if !exists {
		return ErrNotFound
	}

	switch mode {
	case "cascade":
		return s.departments.DeleteSubtree(id)
	case "reassign":
		if reassignToDepartmentID == nil {
			return ErrReassignTarget
		}
		if *reassignToDepartmentID == id {
			return ErrConflict
		}
		targetExists, err := s.departments.Exists(*reassignToDepartmentID)
		if err != nil {
			return err
		}
		if !targetExists {
			return ErrNotFound
		}

		subtreeIDs, err := s.collectSubtreeIDs(id)
		if err != nil {
			return err
		}
		for _, subtreeID := range subtreeIDs {
			if subtreeID == *reassignToDepartmentID {
				return fmt.Errorf("%w: cannot reassign employees to deleted subtree", ErrConflict)
			}
		}
		if err := s.employees.ReassignFromDepartments(subtreeIDs, *reassignToDepartmentID); err != nil {
			return err
		}
		return s.departments.DeleteSubtree(id)
	default:
		return ErrInvalidDeleteMode
	}
}

func (s *OrgService) buildTree(id uint, depth int, includeEmployees bool) (*models.DepartmentTree, error) {
	dep, err := s.departments.FindByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	tree := &models.DepartmentTree{
		Department: *dep,
		Children:   []models.DepartmentTree{},
	}

	if includeEmployees {
		employees, err := s.employees.FindByDepartmentID(id)
		if err != nil {
			return nil, err
		}
		tree.Employees = employees
	}

	if depth <= 0 {
		return tree, nil
	}

	children, err := s.departments.FindChildren(id)
	if err != nil {
		return nil, err
	}

	for _, child := range children {
		childTree, err := s.buildTree(child.ID, depth-1, includeEmployees)
		if err != nil {
			return nil, err
		}
		tree.Children = append(tree.Children, *childTree)
	}

	return tree, nil
}

func (s *OrgService) isDescendant(candidateID uint, rootID uint) (bool, error) {
	children, err := s.departments.FindChildren(rootID)
	if err != nil {
		return false, err
	}

	for _, child := range children {
		if child.ID == candidateID {
			return true, nil
		}
		found, err := s.isDescendant(candidateID, child.ID)
		if err != nil {
			return false, err
		}
		if found {
			return true, nil
		}
	}
	return false, nil
}

func (s *OrgService) collectSubtreeIDs(id uint) ([]uint, error) {
	ids := []uint{id}

	children, err := s.departments.FindChildren(id)
	if err != nil {
		return nil, err
	}

	for _, child := range children {
		childIDs, err := s.collectSubtreeIDs(child.ID)
		if err != nil {
			return nil, err
		}
		ids = append(ids, childIDs...)
	}
	return ids, nil
}

func normalizeRequired(value string, field string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("%w: %s is required", ErrValidation, field)
	}
	if len([]rune(value)) > MaxNameLen {
		return "", fmt.Errorf("%w: %s must be <= 200 chars", ErrValidation, field)
	}
	return value, nil
}
