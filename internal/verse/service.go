package verse

type VerseService struct {
	repo *VerseRepository
}

func NewVerseService(repo *VerseRepository) *VerseService {
	return &VerseService{repo: repo}
}

// Create new verse
func (s *VerseService) CreateVerse(v *Verse) error {
	return s.repo.Create(v)
}

// Get latest verse
func (s *VerseService) GetLatestVerse() (*Verse, error) {
	return s.repo.GetLatestVerse()
}

// Like a verse (only once per user)
func (s *VerseService) LikeVerse(userID, verseID uint) error {
	return s.repo.LikeVerse(userID, verseID)
}

// Share a verse
func (s *VerseService) ShareVerse(id uint) error {
	return s.repo.ShareVerse(id)
}
