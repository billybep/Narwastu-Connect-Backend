package verse

import (
	"time"

	"app/internal/cache"
)

const defaultVerseCacheTTL = 30 * time.Second

type VerseService struct {
	repo        *VerseRepository
	latestCache *cache.TTLCache[*Verse]
}

func NewVerseService(repo *VerseRepository) *VerseService {
	return &VerseService{
		repo:        repo,
		latestCache: cache.NewTTLCache[*Verse](defaultVerseCacheTTL),
	}
}

// Create new verse
func (s *VerseService) CreateVerse(v *Verse) error {
	if err := s.repo.Create(v); err != nil {
		return err
	}
	if s.latestCache != nil {
		s.latestCache.Invalidate()
	}
	return nil
}

// Get latest verse
func (s *VerseService) GetLatestVerse() (*Verse, error) {
	if s.latestCache != nil {
		if cached, ok := s.latestCache.Get(); ok && cached != nil {
			copyVerse := *cached
			return &copyVerse, nil
		}
	}

	v, err := s.repo.GetLatestVerse()
	if err != nil {
		return nil, err
	}
	if s.latestCache != nil && v != nil {
		copyVerse := *v
		s.latestCache.Set(&copyVerse)
	}
	return v, nil
}

// Like a verse (only once per user)
func (s *VerseService) LikeVerse(userID, verseID uint) error {
	if err := s.repo.LikeVerse(userID, verseID); err != nil {
		return err
	}
	if s.latestCache != nil {
		s.latestCache.Invalidate()
	}
	return nil
}

// Share a verse
func (s *VerseService) ShareVerse(id uint) error {
	if err := s.repo.ShareVerse(id); err != nil {
		return err
	}
	if s.latestCache != nil {
		s.latestCache.Invalidate()
	}
	return nil
}
