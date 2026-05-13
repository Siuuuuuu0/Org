package tests

import (
	"testing"

	"org-api/internal/models"
	"org-api/internal/repository"
	"org-api/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeDepartmentRepo struct {
	items  map[uint]models.Department
	nextID uint
}

func newFakeDepartmentRepo() *fakeDepartmentRepo {
	return &fakeDepartmentRepo{items: map[uint]models.Department{}, nextID: 1}
}

func (r *fakeDepartmentRepo) Create(dep *models.Department) error {
	dep.ID = r.nextID
	r.nextID++
	r.items[dep.ID] = *dep
	return nil
}

func (r *fakeDepartmentRepo) FindByID(id uint) (*models.Department, error) {
	dep, ok := r.items[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return &dep, nil
}

func (r *fakeDepartmentRepo) Update(dep *models.Department) error {
	if _, ok := r.items[dep.ID]; !ok {
		return repository.ErrNotFound
	}
	r.items[dep.ID] = *dep
	return nil
}

func (r *fakeDepartmentRepo) Delete(id uint) error {
	if _, ok := r.items[id]; !ok {
		return repository.ErrNotFound
	}
	delete(r.items, id)
	return nil
}

func (r *fakeDepartmentRepo) DeleteSubtree(id uint) error {
	ids := []uint{id}
	for i := 0; i < len(ids); i++ {
		for _, dep := range r.items {
			if dep.ParentID != nil && *dep.ParentID == ids[i] {
				ids = append(ids, dep.ID)
			}
		}
	}
	for _, id := range ids {
		delete(r.items, id)
	}
	return nil
}

func (r *fakeDepartmentRepo) FindChildren(parentID uint) ([]models.Department, error) {
	result := []models.Department{}
	for _, dep := range r.items {
		if dep.ParentID != nil && *dep.ParentID == parentID {
			result = append(result, dep)
		}
	}
	return result, nil
}

func (r *fakeDepartmentRepo) Exists(id uint) (bool, error) {
	_, ok := r.items[id]
	return ok, nil
}

func (r *fakeDepartmentRepo) NameExistsInParent(name string, parentID *uint, excludeID *uint) (bool, error) {
	for _, dep := range r.items {
		if excludeID != nil && dep.ID == *excludeID {
			continue
		}
		if dep.Name != name {
			continue
		}
		if dep.ParentID == nil && parentID == nil {
			return true, nil
		}
		if dep.ParentID != nil && parentID != nil && *dep.ParentID == *parentID {
			return true, nil
		}
	}
	return false, nil
}

type fakeEmployeeRepo struct {
	items  map[uint]models.Employee
	nextID uint
}

func newFakeEmployeeRepo() *fakeEmployeeRepo {
	return &fakeEmployeeRepo{items: map[uint]models.Employee{}, nextID: 1}
}

func (r *fakeEmployeeRepo) Create(employee *models.Employee) error {
	employee.ID = r.nextID
	r.nextID++
	r.items[employee.ID] = *employee
	return nil
}

func (r *fakeEmployeeRepo) FindByDepartmentID(departmentID uint) ([]models.Employee, error) {
	result := []models.Employee{}
	for _, employee := range r.items {
		if employee.DepartmentID == departmentID {
			result = append(result, employee)
		}
	}
	return result, nil
}

func (r *fakeEmployeeRepo) ReassignFromDepartments(departmentIDs []uint, targetID uint) error {
	set := map[uint]bool{}
	for _, id := range departmentIDs {
		set[id] = true
	}
	for id, employee := range r.items {
		if set[employee.DepartmentID] {
			employee.DepartmentID = targetID
			r.items[id] = employee
		}
	}
	return nil
}

func TestCreateDepartmentTrimsName(t *testing.T) {
	deps := newFakeDepartmentRepo()
	employees := newFakeEmployeeRepo()
	svc := service.NewOrgService(deps, employees)

	dep, err := svc.CreateDepartment("  Backend  ", nil)

	require.NoError(t, err)
	assert.Equal(t, "Backend", dep.Name)
}

func TestMoveDepartmentInsideOwnSubtreeReturnsCycleError(t *testing.T) {
	deps := newFakeDepartmentRepo()
	employees := newFakeEmployeeRepo()
	svc := service.NewOrgService(deps, employees)

	root, err := svc.CreateDepartment("Root", nil)
	require.NoError(t, err)

	child, err := svc.CreateDepartment("Child", &root.ID)
	require.NoError(t, err)

	_, err = svc.UpdateDepartment(root.ID, nil, &child.ID, true)

	require.Error(t, err)
	assert.ErrorIs(t, err, service.ErrCycle)
}

func TestGetTreeRespectsDepth(t *testing.T) {
	deps := newFakeDepartmentRepo()
	employees := newFakeEmployeeRepo()
	svc := service.NewOrgService(deps, employees)

	root, _ := svc.CreateDepartment("Root", nil)
	child, _ := svc.CreateDepartment("Child", &root.ID)
	_, _ = svc.CreateDepartment("Grandchild", &child.ID)

	tree, err := svc.GetDepartmentTree(root.ID, 1, true)

	require.NoError(t, err)
	require.Len(t, tree.Children, 1)
	assert.Empty(t, tree.Children[0].Children)
}
