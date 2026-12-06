package platform

import "github.com/google/uuid"

type Platform struct {
	ID   uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name string    `gorm:"type:varchar(50);not null" json:"name"`
}

func (Platform) TableName() string { return "platforms" }
