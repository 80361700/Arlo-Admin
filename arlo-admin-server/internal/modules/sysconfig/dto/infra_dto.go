package dto

// InfraResponse 基础设施配置（密钥已脱敏）
type InfraResponse struct {
	Storage StorageConfigView `json:"storage"`
	SMS     SMSConfigView     `json:"sms"`
}

// StorageConfigView 文件存储配置视图
type StorageConfigView struct {
	Driver      string    `json:"driver"`
	MaxSize     int64     `json:"maxSize"`
	AllowedExts []string  `json:"allowedExts"`
	LocalPath   string    `json:"localPath"`
	OSS         OSSView   `json:"oss"`
	MinIO       MinIOView `json:"minio"`
}

// OSSView OSS 配置视图（密钥脱敏）
type OSSView struct {
	Endpoint        string `json:"endpoint"`
	AccessKeyID     string `json:"accessKeyId"`
	AccessKeySecret string `json:"accessKeySecret"` // 已配置时返回占位 ****
	BucketName      string `json:"bucketName"`
	SecretSet       bool   `json:"secretSet"`
}

// MinIOView MinIO 配置视图（密钥脱敏）
type MinIOView struct {
	Endpoint        string `json:"endpoint"`
	AccessKeyID     string `json:"accessKeyId"`
	AccessKeySecret string `json:"accessKeySecret"`
	BucketName      string `json:"bucketName"`
	UseSSL          bool   `json:"useSSL"`
	SecretSet       bool   `json:"secretSet"`
}

// SMSConfigView 短信配置视图
type SMSConfigView struct {
	Provider       string      `json:"provider"`
	CodeTTL        string      `json:"codeTTL"`        // 如 5m
	ResendInterval string      `json:"resendInterval"` // 如 60s
	Aliyun         AliyunView  `json:"aliyun"`
	Tencent        TencentView `json:"tencent"`
}

// AliyunView 阿里云短信视图
type AliyunView struct {
	AccessKeyID     string `json:"accessKeyId"`
	AccessKeySecret string `json:"accessKeySecret"`
	SignName        string `json:"signName"`
	TemplateCode    string `json:"templateCode"`
	SecretSet       bool   `json:"secretSet"`
}

// TencentView 腾讯云短信视图
type TencentView struct {
	SecretID   string `json:"secretId"`
	SecretKey  string `json:"secretKey"`
	SdkAppID   string `json:"sdkAppId"`
	SignName   string `json:"signName"`
	TemplateID string `json:"templateId"`
	SecretSet  bool   `json:"secretSet"`
}

// UpdateStorageRequest 更新文件存储
type UpdateStorageRequest struct {
	Driver      string   `json:"driver" binding:"required,oneof=local oss minio"`
	MaxSize     int64    `json:"maxSize" binding:"required,min=1"`
	AllowedExts []string `json:"allowedExts"`
	LocalPath   string   `json:"localPath"`
	OSS         struct {
		Endpoint        string `json:"endpoint"`
		AccessKeyID     string `json:"accessKeyId"`
		AccessKeySecret string `json:"accessKeySecret"` // 留空不改
		BucketName      string `json:"bucketName"`
	} `json:"oss"`
	MinIO struct {
		Endpoint        string `json:"endpoint"`
		AccessKeyID     string `json:"accessKeyId"`
		AccessKeySecret string `json:"accessKeySecret"` // 留空不改
		BucketName      string `json:"bucketName"`
		UseSSL          bool   `json:"useSSL"`
	} `json:"minio"`
}

// UpdateSMSRequest 更新短信配置
type UpdateSMSRequest struct {
	Provider       string `json:"provider" binding:"required,oneof=off aliyun tencent"`
	CodeTTL        string `json:"codeTTL"`        // 开启短信时必填，如 300s
	ResendInterval string `json:"resendInterval"` // 开启短信时必填，如 60s
	Aliyun         struct {
		AccessKeyID     string `json:"accessKeyId"`
		AccessKeySecret string `json:"accessKeySecret"` // 留空不改
		SignName        string `json:"signName"`
		TemplateCode    string `json:"templateCode"`
	} `json:"aliyun"`
	Tencent struct {
		SecretID   string `json:"secretId"`
		SecretKey  string `json:"secretKey"` // 留空不改
		SdkAppID   string `json:"sdkAppId"`
		SignName   string `json:"signName"`
		TemplateID string `json:"templateId"`
	} `json:"tencent"`
}
