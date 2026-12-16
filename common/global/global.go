package global

import (
	"sync"

	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

var (
	DB        *gorm.DB
	DBList    = make(map[string]*gorm.DB)
	Redis     redis.UniversalClient
	RedisList = make(map[string]redis.UniversalClient)
	Log       *zap.Logger
	Viper     *viper.Viper
	lock      sync.RWMutex
)

func GetDB(name string) (*gorm.DB, bool) {
	lock.RLock()
	defer lock.RUnlock()
	db, ok := DBList[name]
	return db, ok
}

func SetDB(name string, db *gorm.DB) {
	lock.Lock()
	defer lock.Unlock()
	DBList[name] = db
}

func GetRedis(name string) (redis.UniversalClient, bool) {
	lock.RLock()
	defer lock.RUnlock()
	client, ok := RedisList[name]
	return client, ok
}

func SetRedis(name string, client redis.UniversalClient) {
	lock.Lock()
	defer lock.Unlock()
	RedisList[name] = client
}
