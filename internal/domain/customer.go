package domain

import (
    "time"

    "github.com/google/uuid"
)

type Customer struct {
    ID              uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
    CustomerName    string    `gorm:"size:255;not null" json:"customerName"`
    Mobile          string    `gorm:"size:20" json:"mobile"`
    AccountNo       string    `gorm:"size:50;uniqueIndex;not null" json:"accountNo"`
    BranchName      string    `gorm:"size:100" json:"branchName"`
    ProductName     string    `gorm:"size:100" json:"productName"`
    CustomerID      string    `gorm:"size:50" json:"customerId"`
    BranchCode      string    `gorm:"size:20" json:"branchCode"`
    CustomerBalance float64   `gorm:"type:numeric(18,2);default:0" json:"customerBalance"`
    CreatedAt       time.Time `gorm:"autoCreateTime" json:"createdAt"`
    UpdatedAt       time.Time `gorm:"autoUpdateTime" json:"updatedAt"`

    Transactions []Transaction `gorm:"foreignKey:CustomerAccountNo;references:AccountNo" json:"transactions,omitempty"`
    Rating       Rating        `gorm:"constraint:OnDelete:CASCADE" json:"rating,omitempty"`
}
