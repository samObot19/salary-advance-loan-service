package domain

import (
    "time"

    "github.com/google/uuid"
)

type Transaction struct {
    ID                  uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
    ExternalID          string    `gorm:"size:100;uniqueIndex" json:"externalId"`
    FromAccount         string    `gorm:"size:50;index" json:"fromAccount"`
    ToAccount           string    `gorm:"size:50" json:"toAccount"`
    Amount              float64   `gorm:"type:numeric(18,2);not null" json:"amount"`
    Remark              string    `gorm:"type:text" json:"remark"`
    TransactionType     string    `gorm:"size:100" json:"transactionType"`
    RequestID           string    `gorm:"size:100" json:"requestId"`
    Reference           string    `gorm:"size:100" json:"reference"`
    ThirdPartyReference *string   `gorm:"size:100" json:"thirdPartyReference,omitempty"`
    InstitutionID       *string   `gorm:"size:100" json:"institutionId,omitempty"`
    ClearedBalance      *float64  `gorm:"type:numeric(18,2)" json:"clearedBalance,omitempty"`
    TransactionDate     time.Time `gorm:"not null" json:"transactionDate"`
    BillerID            *string   `gorm:"size:100" json:"billerId,omitempty"`

    CustomerAccountNo string   `gorm:"size:50;index" json:"customerAccountNo"`
    Customer          Customer `gorm:"foreignKey:CustomerAccountNo;references:AccountNo;constraint:OnDelete:SET NULL" json:"-"`
}
