package models

import "gorm.io/gorm"

// PurchaseOrder defines the main transaction record for purchasing
type PurchaseOrder struct {
	gorm.Model
	OrderNo     string  `gorm:"type:varchar(50);uniqueIndex;not null;comment:'Purchase Order number'"`
	SupplierID  uint    `gorm:"comment:'Foreign key linking to Supplier'"`
	UserID      uint    `gorm:"comment:'Foreign key linking to User (Purchaser)'"`
	TotalAmount float64 `gorm:"type:decimal(10,2);comment:'Total purchase amount'"`
	Status      string  `gorm:"type:varchar(20);default:'pending';comment:'Status: pending, received'"`
}
