package models

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model

	Username    string `gorm:"type:varchar(50);uniqueIndex;not null;comment:'Login username'"`
	Password    string `gorm:"type:varchar(255);not null;comment:'Hashed password'"`
	RealName    string `gorm:"type:varchar(50);comment:'Employee real name'"`
	IsSuperUser bool   `gorm:"default:false;comment:'Superuser status'"`
	IsStaff     bool   `gorm:"default:false;comment:'Staff status'"`
	Role        string `gorm:"type:varchar(20);default:'staff';comment:'Role permission'"`
	Permissions string `gorm:"type:varchar(20);default:'staff';comment:'Role permission'"`
	IsActive    bool   `gorm:"default:true;comment:'Active status'"`
}
