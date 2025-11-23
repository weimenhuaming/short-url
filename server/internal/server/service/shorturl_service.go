package service

import (
	"MyWeb/internal/dao/models"
	"MyWeb/internal/dao/redis"
	"MyWeb/internal/dao/redis/bloomfilter"
	"MyWeb/internal/pkg/shortcode"
	"MyWeb/internal/server/repositories"
	"errors"
	"github.com/gin-gonic/gin"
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
	Cache              *redis.Cache
	shortCodeGenerator shortCodeGenerator
}

func NewUrlService(Db *gorm.DB) *UrlService {
	return &UrlService{
		defaultDuration:    1 * time.Hour,
		baseURL:            "http://localhost:8080", // 处理器的地址 就是基础路径
		shortCodeGenerator: shortcode.NewSnowURL(),  // 短链接生成器
		query:              repositories.NewUrlMapRepoUse(Db),
		BloomFilter:        bloomfilter.NewBloomFilter(),
		Cache:              redis.NewCache(),
	}
}

// CreateURL 请求处理函数 -> 处理并返回响应
func (s *UrlService) CreateURL(c *gin.Context, req models.UrlRequest) (*models.UrlResponse, error) {
	// 处理请求数据
	var UrlMap models.UrlMap

	//判断用户是否自定义后缀
	if req.CustomCode != "" {
		shortUrl := req.CustomCode
		//1.先判断bloomFilter有没有这个
		_, err := s.BloomFilter.FindShortUrlFormBF(c, shortUrl)
		if err == nil {
			//布隆过滤器说有，就需要查数据库
			//2.判断在数据库是否存在这个短链,存在则直接return,不在写入数据库
			if err := s.query.FindShortURL(shortUrl); err != nil {
				// 错误说明，数据库有
				return nil, err
			}
			UrlMap.ShortUrl = shortUrl
			UrlMap.UserDefined = true
		}
	} else {
		// 2.用户不自定义，则算法生成
		shortUrl, err := s.getShortURL(0)
		if err != nil {
			return nil, err
		}
		UrlMap.ShortUrl = shortUrl
		UrlMap.UserDefined = false
	}

	//处理过期时间
	if req.UsedTime == nil {
		UrlMap.ExpiresAt = time.Now().Add(s.defaultDuration)
	} else {
		UrlMap.ExpiresAt = time.Now().Add(time.Hour * time.Duration(*req.UsedTime))
	}

	// 插入数据库
	UrlMap.LongUrl = req.LongUrl
	UrlMap.GetNowTime()
	if err := s.query.CreateShortURL(&UrlMap); err != nil {
		return nil, err
	}

	//存入缓存
	//在此之前先插入布隆过滤器
	err := s.BloomFilter.SaveToBloomFilter(c, UrlMap.ShortUrl)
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

func (s *UrlService) GetLongURL(c *gin.Context, ShortUrl string) (string, error) {
	//先查BloomFilter
	//ok,errBloo := s.bloomfilter.FindShortUrlFormBloomFilter(c, ShortUrl)
	//if errBloo != nil {
	//	return "", errBloo
	//}
	//if ok {
	//	就查询缓存，否则就不查询缓存
	//}
	// 查询缓存（redis），判断是否存在
	CaSL, err := s.Cache.GetURL(c, ShortUrl)
	if err != nil {
		return "", err
	}
	if CaSL != nil {
		return CaSL.LongURL, nil
	}

	// 查询磁盘（mysql），获取
	urlMap, err2 := s.query.FindLongURL(ShortUrl)
	if err2 != nil {
		return "", err2
	} else {
		// 缓存没有，但是磁盘有，就将他再次存入缓存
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
