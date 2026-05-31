package model

import "time"

type Policy struct {
	ID          string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Scope       string    `gorm:"type:varchar(20);not null"`
	AccountType string    `gorm:"type:varchar(50);not null;default:'*'"`
	ProjectRole string    `gorm:"type:varchar(50);not null;default:'*'"`
	Method      string    `gorm:"type:varchar(10);not null"`
	PathPrefix  string    `gorm:"type:varchar(255);not null"`
	Effect      string    `gorm:"type:varchar(10);not null"`
	IsActive    bool      `gorm:"not null;default:true"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime"`
}

func (Policy) TableName() string { return "policies" }
