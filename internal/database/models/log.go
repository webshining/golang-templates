package models

import "gorm.io/gorm"

type Log struct {
	*gorm.Model
	Method string
	Path   string

	SessionID uint
}
