package models

import "gorm.io/gorm"

// SalesOrder defines the main transaction record for sales
type SalesOrder struct {
	gorm.Model
	OrderNo     string  `gorm:"type:varchar(50);uniqueIndex;not null;comment:'Order number (e.g., SO20260813001)'"`
	CustomerID  uint    `gorm:"comment:'Foreign key linking to Customer'"`
	UserID      uint    `gorm:"comment:'Foreign key linking to User (Salesperson)'"`
	TotalAmount float64 `gorm:"type:decimal(10,2);comment:'Total order amount'"`
	Status      string  `gorm:"type:varchar(20);default:'pending';comment:'Status: pending, paid, shipped'"`
}
