package shortcode

// NewSnowURL 返回一个通过雪花算法生成的一个短链接的对象
func NewSnowURL() *SnowShortURL {
	return &SnowShortURL{}
}

type SnowShortURL struct{}

func (s *SnowShortURL) CreateShortCode(UniqueID uint64) string {
	ShortURL := GenerateShortUrl(UniqueID)
	return ShortURL
}
