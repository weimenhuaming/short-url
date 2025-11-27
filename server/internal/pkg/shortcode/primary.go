package shortcode

// ShortCodeGenerator 短链接生成接口
// 可以根据不同的编码方式写不同的编码器

type ShortCodeGenerator interface {
	CreateShortCode(uint64) string
}
