package global

import (
	"MyWeb/internal/config"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

var (
	Db  *gorm.DB
	Rdb *redis.Client
)
var Log = logrus.New()
var Cfg = &config.Configuration{}
