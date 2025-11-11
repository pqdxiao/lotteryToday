package model

import "gorm.io/gorm"

type Lottery struct {
	gorm.Model
	Name string `gorm:"column:name"`
}
