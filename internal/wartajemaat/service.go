package wartajemaat

import (
	"mime/multipart"
	"time"

	"app/internal/cache"
	supabase "app/internal/storage"

	"gorm.io/gorm"
)

const defaultWartaCacheTTL = 60 * time.Second

type Service struct {
	db          *gorm.DB
	storage     *supabase.Client
	latestCache *cache.TTLCache[*WartaJemaat]
}

func NewService(db *gorm.DB, storage *supabase.Client) *Service {
	return &Service{
		db:          db,
		storage:     storage,
		latestCache: cache.NewTTLCache[*WartaJemaat](defaultWartaCacheTTL),
	}
}

func (s *Service) GetLatest() (*WartaJemaat, error) {
	if s.latestCache != nil {
		if cached, ok := s.latestCache.Get(); ok && cached != nil {
			copyWarta := *cached
			return &copyWarta, nil
		}
	}

	var warta WartaJemaat
	err := s.db.Order("created_at DESC").Limit(1).First(&warta).Error
	if err != nil {
		return nil, err
	}
	if s.latestCache != nil {
		copyWarta := warta
		s.latestCache.Set(&copyWarta)
	}
	return &warta, nil
}

func (s *Service) UploadWarta(file multipart.File, fileHeader *multipart.FileHeader) (*WartaJemaat, error) {
	// Upload ke Supabase
	url, err := s.storage.UploadWartaJemaat(file, fileHeader)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	record := &WartaJemaat{
		Title: fileHeader.Filename,
		URL:   url,
		Year:  now.Year(),
		Month: int(now.Month()),
	}

	if err := s.db.Create(record).Error; err != nil {
		return nil, err
	}

	if s.latestCache != nil {
		s.latestCache.Invalidate()
	}

	return record, nil
}
