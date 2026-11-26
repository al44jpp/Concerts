package structures

import gorm "gorm.io/gorm"

type Artist struct {
	gorm.Model
	Name  string `json:"Name"`
	Genre string `json:"Genre"`
}

type Venue struct {
	gorm.Model
	Id      int
	City    string
	Country string
}

type Conert struct {
	gorm.Model
	Id        int
	Date      string
	Artist_id int
	Venue_id  int
}
