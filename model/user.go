package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserStatus string
type AccountType string

const (
	UserStatusActive   UserStatus = "ACTIVE"
	UserStatusInactive UserStatus = "INACTIVE"
	UserStatusBlocked  UserStatus = "BLOCKED"
	UserStatusPending  UserStatus = "PENDING"
	UserStatusInvited  UserStatus = "INVITED"

	AccountTypeUser  AccountType = "USER"
	AccountTypeAdmin AccountType = "ADMIN"
)

type Users struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	Email         string    `gorm:"uniqureIndex;not null"`
	Password      string    `json:"-"`
	UserName      string
	AccountType   AccountType `gorm:"type:varchar(20);default:'USER'"`
	Status        UserStatus  `gorm:"type:varchar(20);default:'PENDING'"`
	EmailVerified bool        `gorm:"default:false"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     gorm.DeletedAt `gorm:"index"`
}

func (Users) TableName() string { return "users" }
