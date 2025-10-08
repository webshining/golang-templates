package models

import "gorm.io/gorm"

type Session struct {
	*gorm.Model
	SessionKey string `gorm:"uniqueIndex"`

	UserID uint
	Logs   []Log
}
