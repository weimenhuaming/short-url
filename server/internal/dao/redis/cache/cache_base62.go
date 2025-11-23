package cache

import (
	"MyWeb/internal/dao/models"
	"MyWeb/internal/global"
	"encoding/json"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"time"
)

func NewShortCache() *ShortCache {
	return &ShortCache{
		Rdb: global.Rdb,
	}
}

type ShortCache struct {
	Rdb *redis.Client
}

func (c *ShortCache) SetURL(ctx *gin.Context, CaSL *models.CacheSL) error {
	// 转化为一个json数据的切片
	data, err := json.Marshal(CaSL)
	if err != nil {
		return errors.New("缓存:json解析失败")
	}
	if err = c.Rdb.Set(ctx, CaSL.ShortURL, data, time.Until(CaSL.ExpiredAt)).Err(); err != nil {
		return errors.New("缓存插入失败")
	}
	return nil
}

func (c *ShortCache) GetURL(ctx *gin.Context, shortUrl string) (*models.CacheSL, error) {
	data, err := c.Rdb.Get(ctx, shortUrl).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	// 查询不到数据
	if err != nil {
		return nil, errors.New("缓存中不存在该短链")
	}

	// 反序列化
	var CaSL models.CacheSL
	err = json.Unmarshal(data, &CaSL)

	if err != nil {
		return nil, errors.New("缓存反序列化失败")
	}
	return &CaSL, nil
}
