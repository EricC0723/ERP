package models

import (
	"gorm.io/gorm"
)

// User defines the data model for system users/employees
type User struct {
	// gorm.Model automatically provides: ID (Primary Key), CreatedAt, UpdatedAt, DeletedAt
	gorm.Model

	Username string `gorm:"type:varchar(50);uniqueIndex;not null;comment:'Login username'"`
	Password string `gorm:"type:varchar(255);not null;comment:'Hashed password'"`
	RealName string `gorm:"type:varchar(50);comment:'Employee real name'"`
	Role     string `gorm:"type:varchar(20);default:'staff';comment:'Role permission'"`
	Status   int    `gorm:"type:smallint;default:1;comment:'Status (1: active, 0: inactive)'"`
}
