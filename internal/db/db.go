package db

import (
	"minus_screen_report/pkg/lib/app"
	"minus_screen_report/pkg/lib/config"
	"minus_screen_report/pkg/lib/mysql"
	"minus_screen_report/pkg/lib/redis"
)

var (
	fDBAddr = config.String("api.mysql.addr", "127.0.0.1:3306", "mysql addr")
	fDBName = config.String("api.mysql.name", "", "mysql db name")
	fDBUser = config.String("api.mysql.user", "", "mysql db user")
	fDBPwd  = config.String("api.mysql.pwd", "", "mysql db password")

	fSysRedisAddr   = config.String("sys.redis.addr", "127.0.0.1:6041", "redis addr")
	fSysRedisPwd    = config.String("sys.redis.pwd", "", "redis password")
	fSysRedisPrefix = config.String("sys.redis.prefix", "ms/sys/", "redis prefix")

	CDNUrl = config.String("server.cdnurl", "http://127.0.0.1:82/", "cdn url")

	dbInits = []func(){}
	db      *mysql.DB

	sysRedis *redis.Client
)

func init() {
	app.OnStart(func() {
		db, _ = mysql.Open(*fDBAddr, *fDBUser, *fDBPwd, *fDBName)

		sysRedis = redis.Connect(&redis.Server{
			Prefix: *fSysRedisPrefix,
			Addr:   *fSysRedisAddr,
			Pwd:    *fSysRedisPwd,
		})

		for _, fn := range dbInits {
			fn()
		}
	})
}

func AfterDbOpen(fn func()) {
	dbInits = append(dbInits, fn)
}

func DB() *mysql.DB { return db }

func SysRedis() *redis.Client {
	return sysRedis
}

func GetCDNUrl() string {
	return *CDNUrl
}
