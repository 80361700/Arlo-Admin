package config

import (
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Casbin   CasbinConfig   `mapstructure:"casbin"`
	Log LogConfig `mapstructure:"log"`
	// Storage / SMS 由后台「资源配置」落库热更新；YAML 不再配置，启动用代码默认值
	Storage StorageConfig `mapstructure:"-"`
	SMS     SMSConfig     `mapstructure:"-"`
}

// SMSConfig 会员短信验证码（运行时；provider: off | aliyun | tencent）
type SMSConfig struct {
	Provider       string           `json:"provider"`
	CodeTTL        time.Duration    `json:"codeTTL"`
	ResendInterval time.Duration    `json:"resendInterval"`
	Aliyun         AliyunSMSConfig  `json:"aliyun"`
	Tencent        TencentSMSConfig `json:"tencent"`
}

// AliyunSMSConfig 阿里云短信（dysmsapi）
type AliyunSMSConfig struct {
	AccessKeyID      string `json:"accessKeyId"`
	AccessKeySecret  string `json:"accessKeySecret"`
	SignName         string `json:"signName"`
	TemplateCode     string `json:"templateCode"`
	TemplateParamKey string `json:"templateParamKey"` // 默认 code
	RegionID         string `json:"regionId"`         // 默认 cn-hangzhou
}

// TencentSMSConfig 腾讯云短信
type TencentSMSConfig struct {
	SecretID   string `json:"secretId"`
	SecretKey  string `json:"secretKey"`
	AppID      string `json:"appId"` // SmsSdkAppId
	SignName   string `json:"signName"`
	TemplateID string `json:"templateId"`
	Region     string `json:"region"` // 默认 ap-guangzhou
}

type ServerConfig struct {
	Port         int           `mapstructure:"port"`
	Mode         string        `mapstructure:"mode"`
	ReadTimeout  time.Duration `mapstructure:"readTimeout"`
	WriteTimeout time.Duration `mapstructure:"writeTimeout"`
	EnableSwagger bool         `mapstructure:"enableSwagger"` // 是否开启 Swagger；空则 debug 开启、release 关闭
	CorsOrigins  []string      `mapstructure:"corsOrigins"`   // 跨域白名单：空=禁止；含 *=全部；否则仅列出的 Origin
}

type DatabaseConfig struct {
	Driver          string        `mapstructure:"driver"`
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	DBName          string        `mapstructure:"dbname"`
	Charset         string        `mapstructure:"charset"`
	MaxIdleConns    int           `mapstructure:"maxIdleConns"`
	MaxOpenConns    int           `mapstructure:"maxOpenConns"`
	ConnMaxLifetime time.Duration `mapstructure:"connMaxLifetime"`
	LogLevel        int           `mapstructure:"logLevel"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"poolSize"`
}

type JWTConfig struct {
	Secret        string        `mapstructure:"secret"`
	AccessExpire  time.Duration `mapstructure:"accessExpire"`
	RefreshExpire time.Duration `mapstructure:"refreshExpire"`
	Issuer        string        `mapstructure:"issuer"`
}

type CasbinConfig struct {
	ModelPath string `mapstructure:"modelPath"`
}

type LogConfig struct {
	Level      string `mapstructure:"level"`
	FilePath   string `mapstructure:"filePath"`
	MaxSize    int    `mapstructure:"maxSize"`
	MaxBackups int    `mapstructure:"maxBackups"`
	MaxAge     int    `mapstructure:"maxAge"`
	Compress   bool   `mapstructure:"compress"`
	Format     string `mapstructure:"format"`
}

// StorageConfig 文件存储配置（运行时）
type StorageConfig struct {
	Driver      string             `json:"driver"` // local / oss / minio
	MaxSize     int64              `json:"maxSize"`
	AllowedExts []string           `json:"allowedExts"`
	Local       LocalStorageConfig `json:"local"`
	OSS         OSSStorageConfig   `json:"oss"`
	MinIO       MinIOStorageConfig `json:"minio"`
}

// LocalStorageConfig 本地存储配置
type LocalStorageConfig struct {
	Path string `json:"path"`
}

// OSSStorageConfig 阿里云OSS配置
type OSSStorageConfig struct {
	Endpoint        string `json:"endpoint"`
	AccessKeyID     string `json:"accessKeyId"`
	AccessKeySecret string `json:"accessKeySecret"`
	BucketName      string `json:"bucketName"`
}

// MinIOStorageConfig MinIO（S3 兼容）配置
type MinIOStorageConfig struct {
	Endpoint        string `json:"endpoint"`
	AccessKeyID     string `json:"accessKeyId"`
	AccessKeySecret string `json:"accessKeySecret"`
	BucketName      string `json:"bucketName"`
	UseSSL          bool   `json:"useSSL"`
}

// DefaultStorageConfig DB 未配置时的本地存储默认
func DefaultStorageConfig() StorageConfig {
	return StorageConfig{
		Driver:  "local",
		MaxSize: 50 << 20,
		Local:   LocalStorageConfig{Path: "uploads/"},
		// AllowedExts 空表示运行时用内置默认白名单；后台展示时再补全
	}
}

// DefaultSMSConfig DB 未配置时的短信默认（关闭）
func DefaultSMSConfig() SMSConfig {
	return SMSConfig{
		Provider:       "off",
		CodeTTL:        5 * time.Minute,
		ResendInterval: 60 * time.Second,
		Aliyun: AliyunSMSConfig{
			TemplateParamKey: "code",
			RegionID:         "cn-hangzhou",
		},
		Tencent: TencentSMSConfig{
			Region: "ap-guangzhou",
		},
	}
}

var GlobalConfig *Config

// ProjectRoot 项目根目录（配置文件所在目录的上一级），用于解析相对存储路径
var ProjectRoot string

// Load 加载配置
// 1. 先加载 config.yaml（含所有默认值）
// 2. 如果指定了 prodPath，再合并 config.prod.yaml（仅覆盖不同的项）
func Load(basePath string, prodPath string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(basePath)
	v.SetConfigType("yaml")

	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}

	// 生产环境：合并 prod 配置（只覆盖 config.prod.yaml 中有的项，其余保留 config.yaml 默认值）
	if prodPath != "" {
		prodV := viper.New()
		prodV.SetConfigFile(prodPath)
		prodV.SetConfigType("yaml")
		if err := prodV.ReadInConfig(); err == nil {
			v.MergeConfigMap(prodV.AllSettings())
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	cfg.Storage = DefaultStorageConfig()
	cfg.SMS = DefaultSMSConfig()

	GlobalConfig = &cfg
	return &cfg, nil
}
