package bloomfilter

import (
	"MyWeb/internal/global"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// bloomFilter 处理

type BloomFilter struct {
	Rdb *redis.Client
}

func NewBloomFilter() *BloomFilter {
	return &BloomFilter{
		Rdb: global.Rdb,
	}
}

var shortUrlBloomFilterKey = "shortUrlBloomFilter"

// SaveToBloomFilter （布隆过滤器）将短链保存到布隆过滤器
func (c *BloomFilter) SaveToBloomFilter(ctx *gin.Context, shortUrl string) error {
	// shortUrlBloomFilterKey 是这个布隆过滤器的名字
	// shortUrl是存储的值
	Context := ctx.Request.Context()
	err := c.Rdb.BFAdd(Context, shortUrlBloomFilterKey, shortUrl).Err()
	if err != nil {
		return err
	}
	return nil
}

// FindShortUrlFormBF 从布隆过滤器中查询短链是否存在
func (c *BloomFilter) FindShortUrlFormBF(ctx *gin.Context, shortUrl string) (bool, error) {
	Context := ctx.Request.Context()
	exists, err := c.Rdb.BFExists(Context, shortUrlBloomFilterKey, shortUrl).Result()
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (c *BloomFilter) DelShortUrlFormBF(ctx *gin.Context, shortUrl string) error {
	Context := ctx.Request.Context()
	_, err := c.Rdb.Del(Context, shortUrlBloomFilterKey, shortUrl).Result()
	if err != nil {
		return err
	}
	return nil
}
