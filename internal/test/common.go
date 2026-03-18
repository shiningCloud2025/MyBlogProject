package test

import (
	"testing"

	"github.com/BurntSushi/toml"

	"MyBlogProject/pkg/email"
	"MyBlogProject/pkg/mongo"
	"MyBlogProject/pkg/mysql"
	"MyBlogProject/pkg/redis"
	"MyBlogProject/pkg/sms"
	"MyBlogProject/pkg/tencentoss"
)

type Config struct {
	MySQL   mysql.MySQLConfig   `toml:"mysql"`
	Redis   redis.RedisConfig   `toml:"redis"`
	MongoDB mongo.MongoDBConfig `toml:"mongodb"`

	// 对象存储
	TencentOSS tencentoss.TencentOSSConfig `toml:"tencentoss"`

	// 邮件：管理端 / 用户端
	EmailAdmin email.Config `toml:"email_admin"`
	EmailUser  email.Config `toml:"email_user"`

	// 短信：管理端 / 用户端
	SMSAdmin sms.SMSConfig `toml:"sms_admin"`
	SMSUser  sms.SMSConfig `toml:"sms_user"`
}

// Load 加载默认配置 configs/config.toml
func Load(t *testing.T) *Config {
	t.Helper()

	var cfg Config
	if _, err := toml.DecodeFile("configs/config.toml", &cfg); err != nil {
		t.Fatalf("读取测试配置失败 [configs/config.toml]: %v", err)
	}
	return &cfg
}
