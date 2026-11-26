package handlers

import (
	"api/structures"

	"gorm.io/gorm"
)

func Read_artist(db *gorm.DB, id int) (structures.Artist, bool) {
	var art structures.Artist
	result := db.Where("id = ?", id).First(&art)
	return art, result.Error == nil
}

func Read_artist_all(db *gorm.DB) ([]structures.Artist, bool) {
	artists := []structures.Artist{}
	result := db.Find(&artists)
	return artists, result.Error == nil
}

func Delete_artist(db *gorm.DB, id uint) bool {
	art := structures.Artist{ID: id}
	result := db.Delete(&art)
	return result.Error == nil
}

func Create_artist(db *gorm.DB, artist structures.Artist) bool {
	result := db.Create(&artist)
	return result.Error == nil
}

func Edit_artist(db *gorm.DB, id uint, new structures.Artist) bool {
	new.ID = id
	result := db.Save(&new)
	return result.Error == nil
}
