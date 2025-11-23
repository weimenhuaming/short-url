package models

import (
	"time"
)

// UrlMap 这个是表结构：
//
//	字段分别是id，长链，短链，创建时间，过期时间
type UrlMap struct {
	ID        int64     `gorm:"primary_key;column:id"`
	LongUrl   string    `json:"long_url" gorm:"not null;column:long_url"`
	ShortUrl  string    `json:"short_url" gorm:"not null;unique;column:short_url"`
	CreatedAt time.Time `gorm:"column:created_at"`
	ExpiresAt time.Time `json:"expires_at" gorm:"column:expires_at"`
}

func (u *UrlMap) TableName() string {
	return "url_map"
}

// UrlRequest 还需要涉及json数据的序列化和反序列化，其实使用一个匿名结构体就行
// 字段含义 ：长链，用户自定义，有效时间
type UrlRequest struct {
	LongUrl  string `json:"long_url" validate:"required,url"`
	UsedTime *int   `json:"used_time,omitempty" validate:"omitempty,min=1,max=10" label:"有效时间"`
}

// 为什么是 *int 原因是这个有效时间我们要知道是传入的0还是nil

// UrlResponse 字段含义：返回短链和过期时间
type UrlResponse struct {
	ShortUrl  string    `json:"short_url"`
	ExpiresAt time.Time `json:"expires_at"`
}

//======================================================================================================================

// CacheSL todo 还要写一个缓存结构
type CacheSL struct {
	ShortURL  string    `json:"short_url"`
	LongURL   string    `json:"long_url"`
	ExpiredAt time.Time `json:"expires_at" gorm:"column:expires_at"`
}
