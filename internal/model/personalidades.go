package model

type Personalidade struct {
	ID       int    `json:"id" gorm:"primaryKey"`
	Nome     string `json:"nome"`
	Historia string `json:"historia"`
}
