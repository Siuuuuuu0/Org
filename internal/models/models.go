package models

import "time"

type Department struct {
	ID        uint       `json:"id" gorm:"primaryKey"`
	Name      string     `json:"name" gorm:"size:200;not null"`
	ParentID  *uint      `json:"parent_id" gorm:"index"`
	CreatedAt time.Time  `json:"created_at"`

	Employees []Employee   `json:"-" gorm:"constraint:OnDelete:CASCADE;"`
	Children  []Department `json:"-" gorm:"foreignKey:ParentID;constraint:OnDelete:CASCADE;"`
}

type Employee struct {
	ID           uint       `json:"id" gorm:"primaryKey"`
	DepartmentID uint       `json:"department_id" gorm:"not null;index"`
	FullName     string     `json:"full_name" gorm:"size:200;not null"`
	Position     string     `json:"position" gorm:"size:200;not null"`
	HiredAt      *time.Time `json:"hired_at"`
	CreatedAt    time.Time  `json:"created_at"`
}

type DepartmentTree struct {
	Department Department       `json:"department"`
	Employees  []Employee       `json:"employees,omitempty"`
	Children   []DepartmentTree `json:"children"`
}
