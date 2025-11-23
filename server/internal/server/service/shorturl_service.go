package service

import (
	"MyWeb/internal/dao/models"
	myredis "MyWeb/internal/dao/redis"
	"MyWeb/internal/dao/redis/bloomfilter"
	"MyWeb/internal/global"
	"MyWeb/internal/pkg/shortcode"
	"MyWeb/internal/server/repositories"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"time"
)

// shortCodeGenerator 短链接生成接口
type shortCodeGenerator interface {
	CreateShortCode() string
}

// ======================================================================================

type UrlService struct {
	baseURL            string
	defaultDuration    time.Duration
	query              *repositories.UrlMapRepoUse
	BloomFilter        *bloomfilter.BloomFilter
	Cache              *myredis.Cache
	shortCodeGenerator shortCodeGenerator
}

func NewUrlService(Db *gorm.DB) *UrlService {
	return &UrlService{
		defaultDuration:    1 * time.Hour,
		baseURL:            "http://localhost:8080", // 处理器的地址 就是基础路径
		shortCodeGenerator: shortcode.NewSnowURL(),  // 短链接生成器
		query:              repositories.NewUrlMapRepoUse(Db),
		BloomFilter:        bloomfilter.NewBloomFilter(),
		Cache:              myredis.NewCache(),
	}
}

// CreateURL 请求处理函数 -> 处理并返回响应
func (s *UrlService) CreateURL(c *gin.Context, req models.UrlRequest) (*models.UrlResponse, error) {
	// 处理请求数据
	var UrlMap models.UrlMap

	// 算法生成短链接
	shortUrl, err := s.getShortURL(0)
	if err != nil {
		return nil, err
	}

	// 虽然是使用雪花ID生成的短链，但仍然要检查是否重复
	err = s.query.FindShortURL(shortUrl)
	if err != nil {
		return nil, err
	}

	// 处理最后的数据的结构
	UrlMap.ShortUrl = shortUrl
	UrlMap.LongUrl = req.LongUrl
	UrlMap.CreatedAt = time.Now()
	if req.UsedTime == nil {
		UrlMap.ExpiresAt = time.Now().Add(s.defaultDuration)
	} else {
		UrlMap.ExpiresAt = time.Now().Add(time.Hour * time.Duration(*req.UsedTime))
	}

	// 插入数据库
	if err := s.query.CreateShortURL(&UrlMap); err != nil {
		return nil, err
	}

	// 存入缓存 在此之前先插入布隆过滤器
	err = s.BloomFilter.SaveToBloomFilter(c, UrlMap.ShortUrl)
	if err != nil {
		return nil, err
	}
	SL := &models.CacheSL{
		ShortURL:  UrlMap.ShortUrl,
		LongURL:   UrlMap.LongUrl,
		ExpiredAt: UrlMap.ExpiresAt,
	}

	if err := s.Cache.SetURL(c, SL); err != nil {
		return nil, err
	}

	// 处理响应
	return &models.UrlResponse{
		// 只在resp的时候对其加上基础链接即可
		ExpiresAt: UrlMap.ExpiresAt,
		ShortUrl:  s.baseURL + "/" + UrlMap.ShortUrl,
	}, nil
}

func (s *UrlService) QueryURL(c *gin.Context, ShortUrl string) (string, error) {
	// 先查BloomFilter
	exists, err := s.BloomFilter.FindShortUrlFormBF(c, ShortUrl)
	if err != nil {
		return "", errors.New("布隆过滤器查询失败" + err.Error())
	}
	if !exists {
		return "", errors.New("短链不存在") // 直接拦截，不往下走
	}

	// 查询缓存（redis），判断是否存在,带有过期处理
	CaSL, err := s.Cache.GetURL(c, ShortUrl)
	if err != nil {
		// “缓存异常”
		if !errors.Is(err, redis.Nil) {
			return "", errors.New("缓存查询失败：" + err.Error()) // 真异常，返回错误
		}
	}
	if CaSL != nil {
		return CaSL.LongURL, nil
	}

	// 查询磁盘（mysql）:判断是否存在
	urlMap, err := s.query.FindLongURL(ShortUrl)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 不存在就删除布隆过滤器中的记录
			// 数据库不存在短链：删除布隆过滤器无效标记
			if err := s.BloomFilter.DelShortUrlFormBF(c, ShortUrl); err != nil {
				global.Log.Printf("布隆过滤器删除无效短链失败，shortUrl=%s, err=%v", ShortUrl, err)
			}
			return "", errors.New("数据库中不存在该短链")
		}
		return "", errors.New("数据库查询失败：" + err.Error())
	}

	// 判断是否过期
	if s.query.IsExpiredAt(&models.UrlMap{ExpiresAt: urlMap.ExpiresAt}) {
		if err := s.BloomFilter.DelShortUrlFormBF(c, ShortUrl); err != nil {
			global.Log.Printf("布隆过滤器删除无效短链失败，shortUrl=%s, err=%v", ShortUrl, err)
		}
		return "", errors.New("该短链已失效")
	}

	// 回写缓存（未过期）
	SL := &models.CacheSL{
		ShortURL:  urlMap.ShortUrl,
		LongURL:   urlMap.LongUrl,
		ExpiredAt: urlMap.ExpiresAt,
	}
	if err2 := s.Cache.SetURL(c, SL); err2 != nil {
		return "", err2
	}
	return urlMap.LongUrl, nil
}

// 递归生成短链，直到生成不重复的短链为止
func (s *UrlService) getShortURL(n int) (string, error) {
	if n > 5 {
		return "", errors.New("重试次数过多,生成的短链重复率过高")
	}

	shortURL := s.shortCodeGenerator.CreateShortCode()
	if err := s.query.FindShortURL(shortURL); err == nil {
		return shortURL, nil
	}

	return s.getShortURL(n + 1)
}
