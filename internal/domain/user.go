package domain

import (
    "time"
    "errors"
    "github.com/google/uuid"
)

type User struct {
    ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
    Username  string    `gorm:"uniqueIndex;size:100;not null" json:"username"`
    Password  string    `gorm:"size:255;not null" json:"password"`
    Role      string    `gorm:"type:varchar(20);not null;check:role IN ('admin','uploader','user')" json:"role"`
    CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
    UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

var ErrInvalidCredentials = errors.New("invalid credentials")

func ParseUUID(id string) (uuid.UUID, error) {
    return uuid.Parse(id)
}
