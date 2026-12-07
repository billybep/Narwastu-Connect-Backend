package verse

import (
	"errors"

	"gorm.io/gorm"
)

type VerseRepository struct {
	db *gorm.DB
}

func NewVerseRepository(db *gorm.DB) *VerseRepository {
	return &VerseRepository{db: db}
}

func (r *VerseRepository) Create(v *Verse) error {
	return r.db.Create(v).Error
}

func (r *VerseRepository) GetLatestVerse() (*Verse, error) {
	var verse Verse

	// Ambil 1 verse terbaru
	err := r.db.
		Order("id DESC").
		First(&verse).Error
	if err != nil {
		return nil, err
	}

	// Hitung likes dari verse_likes
	var count int64
	err = r.db.Model(&VerseLike{}).
		Where("verse_id = ?", verse.ID).
		Count(&count).Error
	if err != nil {
		return nil, err
	}
	verse.Likes = count

	return &verse, nil
}

func (r *VerseRepository) LikeVerse(userID, verseID uint) error {
	// cek verse ada
	var v Verse
	if err := r.db.First(&v, verseID).Error; err != nil {
		return errors.New("verse not found")
	}

	// cek apakah user sudah like
	var existing VerseLike
	if err := r.db.Where("verse_id = ? AND user_id = ?", verseID, userID).First(&existing).Error; err == nil {
		return errors.New("already liked")
	}

	// insert like baru
	like := VerseLike{VerseID: verseID, UserID: userID}
	if err := r.db.Create(&like).Error; err != nil {
		return err
	}

	// increment counter
	return r.db.Model(&v).Update("likes", gorm.Expr("likes + ?", 1)).Error
}

func (r *VerseRepository) ShareVerse(id uint) error {
	var v Verse
	if err := r.db.First(&v, id).Error; err != nil {
		return errors.New("verse not found")
	}
	return r.db.Model(&v).Update("shares", gorm.Expr("shares + ?", 1)).Error
}
