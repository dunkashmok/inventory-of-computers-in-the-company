package models

import "time"

type Computer struct {
	ID              int        `json:"id"`
	InventoryNumber string     `json:"inventory_number"`
	Hostname        string     `json:"hostname"`
	Manufacturer    *string    `json:"manufacturer,omitempty"`
	Model           *string    `json:"model,omitempty"`
	CPU             *string    `json:"cpu,omitempty"`
	RAMGb           *int       `json:"ram_gb,omitempty"`
	StorageGb       *int       `json:"storage_gb,omitempty"`
	OS              *string    `json:"os,omitempty"`
	Status          string     `json:"status"`
	LocationID      *int       `json:"location_id,omitempty"`
	EmployeeID      *int       `json:"employee_id,omitempty"`
	PurchaseDate    *time.Time `json:"purchase_date,omitempty"`
	WarrantyUntil   *time.Time `json:"warranty_until,omitempty"`
	Notes           *string    `json:"notes,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}