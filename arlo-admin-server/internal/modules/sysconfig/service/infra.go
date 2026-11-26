package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"arlo-admin/internal/config"
	"arlo-admin/internal/modules/sysconfig/dto"
	"arlo-admin/pkg/sms"
	"arlo-admin/pkg/storage"

	"gorm.io/gorm"
)

const (
	KindStorage = "storage"
	KindSMS     = "sms"
	secretMask  = "****"
)

// storageJSON 落库 JSON 结构（与后台表单对应）
type storageJSON struct {
	Driver      string   `json:"driver"`
	MaxSize     int64    `json:"maxSize"`
	AllowedExts []string `json:"allowedExts"`
	LocalPath   string   `json:"localPath"`
	OSS         struct {
		Endpoint        string `json:"endpoint"`
		AccessKeyID     string `json:"accessKeyId"`
		AccessKeySecret string `json:"accessKeySecret"`
		BucketName      string `json:"bucketName"`
	} `json:"oss"`
	MinIO struct {
		Endpoint        string `json:"endpoint"`
		AccessKeyID     string `json:"accessKeyId"`
		AccessKeySecret string `json:"accessKeySecret"`
		BucketName      string `json:"bucketName"`
		UseSSL          bool   `json:"useSSL"`
	} `json:"minio"`
}

type smsJSON struct {
	Provider       string `json:"provider"`
	CodeTTL        string `json:"codeTTL"`
	ResendInterval string `json:"resendInterval"`
	Aliyun         struct {
		AccessKeyID     string `json:"accessKeyId"`
		AccessKeySecret string `json:"accessKeySecret"`
		SignName        string `json:"signName"`
		TemplateCode    string `json:"templateCode"`
	} `json:"aliyun"`
	Tencent struct {
		SecretID   string `json:"secretId"`
		SecretKey  string `json:"secretKey"`
		SdkAppID   string `json:"sdkAppId"`
		SignName   string `json:"signName"`
		TemplateID string `json:"templateId"`
	} `json:"tencent"`
}

// LoadInfraFromDB 启动时用 DB 覆盖 YAML 兜底配置并热更新
func (s *ConfigService) LoadInfraFromDB(ctx context.Context) error {
	if err := s.loadStorageFromDB(ctx); err != nil {
		return err
	}
	return s.loadSMSFromDB(ctx)
}

func (s *ConfigService) loadStorageFromDB(ctx context.Context) error {
	raw, err := s.getResourceRaw(ctx, KindStorage)
	if err != nil || strings.TrimSpace(raw) == "" || raw == "{}" {
		return applyStorageRuntime(&config.GlobalConfig.Storage)
	}
	var sj storageJSON
	if err := json.Unmarshal([]byte(raw), &sj); err != nil {
		return fmt.Errorf("解析 storage 资源配置失败: %w", err)
	}
	cfg := storageJSONToConfig(&sj)
	config.GlobalConfig.Storage = *cfg
	return applyStorageRuntime(cfg)
}

func (s *ConfigService) loadSMSFromDB(ctx context.Context) error {
	raw, err := s.getResourceRaw(ctx, KindSMS)
	if err != nil || strings.TrimSpace(raw) == "" || raw == "{}" {
		return sms.Init(&config.GlobalConfig.SMS)
	}
	var sj smsJSON
	if err := json.Unmarshal([]byte(raw), &sj); err != nil {
		return fmt.Errorf("解析 sms 资源配置失败: %w", err)
	}
	cfg, err := smsJSONToConfig(&sj)
	if err != nil {
		return err
	}
	config.GlobalConfig.SMS = *cfg
	return sms.Init(cfg)
}

func (s *ConfigService) getResourceRaw(ctx context.Context, kind string) (string, error) {
	if s.resourceRepo == nil {
		return "", nil
	}
	row, err := s.resourceRepo.FindByKind(ctx, kind)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", err
	}
	return row.Content, nil
}

// GetInfra 返回脱敏后的基础设施配置
func (s *ConfigService) GetInfra(ctx context.Context) (*dto.InfraResponse, error) {
	st := config.GlobalConfig.Storage
	sm := config.GlobalConfig.SMS

	// 优先读 DB 完整值（含密钥）再脱敏；DB 空则用内存
	if raw, err := s.getResourceRaw(ctx, KindStorage); err == nil && strings.TrimSpace(raw) != "" && raw != "{}" {
		var sj storageJSON
		if json.Unmarshal([]byte(raw), &sj) == nil {
			st = *storageJSONToConfig(&sj)
		}
	}
	if raw, err := s.getResourceRaw(ctx, KindSMS); err == nil && strings.TrimSpace(raw) != "" && raw != "{}" {
		var sj smsJSON
		if json.Unmarshal([]byte(raw), &sj) == nil {
			if cfg, err := smsJSONToConfig(&sj); err == nil {
				sm = *cfg
			}
		}
	}

	ossSecret := strings.TrimSpace(st.OSS.AccessKeySecret)
	minioSecret := strings.TrimSpace(st.MinIO.AccessKeySecret)
	aliSecret := strings.TrimSpace(sm.Aliyun.AccessKeySecret)
	txSecret := strings.TrimSpace(sm.Tencent.SecretKey)

	allowed := st.AllowedExts
	if len(allowed) == 0 {
		allowed = append([]string(nil), storage.DefaultAllowedExts...)
	}

	return &dto.InfraResponse{
		Storage: dto.StorageConfigView{
			Driver:      st.Driver,
			MaxSize:     st.MaxSize,
			AllowedExts: allowed,
			LocalPath:   displayLocalPath(st.Local.Path),
			OSS: dto.OSSView{
				Endpoint:        st.OSS.Endpoint,
				AccessKeyID:     st.OSS.AccessKeyID,
				AccessKeySecret: maskIfSet(ossSecret),
				BucketName:      st.OSS.BucketName,
				SecretSet:       ossSecret != "",
			},
			MinIO: dto.MinIOView{
				Endpoint:        st.MinIO.Endpoint,
				AccessKeyID:     st.MinIO.AccessKeyID,
				AccessKeySecret: maskIfSet(minioSecret),
				BucketName:      st.MinIO.BucketName,
				UseSSL:          st.MinIO.UseSSL,
				SecretSet:       minioSecret != "",
			},
		},
		SMS: dto.SMSConfigView{
			Provider:       sms.NormalizeProvider(sm.Provider),
			CodeTTL:        formatDuration(sm.CodeTTL),
			ResendInterval: formatDuration(sm.ResendInterval),
			Aliyun: dto.AliyunView{
				AccessKeyID:     sm.Aliyun.AccessKeyID,
				AccessKeySecret: maskIfSet(aliSecret),
				SignName:        sm.Aliyun.SignName,
				TemplateCode:    sm.Aliyun.TemplateCode,
				SecretSet:       aliSecret != "",
			},
			Tencent: dto.TencentView{
				SecretID:   sm.Tencent.SecretID,
				SecretKey:  maskIfSet(txSecret),
				SdkAppID:   sm.Tencent.AppID,
				SignName:   sm.Tencent.SignName,
				TemplateID: sm.Tencent.TemplateID,
				SecretSet:  txSecret != "",
			},
		},
	}, nil
}

// UpdateStorage 保存文件存储并热更新
func (s *ConfigService) UpdateStorage(ctx context.Context, req *dto.UpdateStorageRequest) error {
	existing, _ := s.getResourceRaw(ctx, KindStorage)
	var old storageJSON
	if strings.TrimSpace(existing) != "" && existing != "{}" {
		_ = json.Unmarshal([]byte(existing), &old)
	} else {
		old = configToStorageJSON(&config.GlobalConfig.Storage)
	}

	sj := storageJSON{
		Driver:      req.Driver,
		MaxSize:     req.MaxSize,
		AllowedExts: req.AllowedExts,
		LocalPath:   strings.TrimSpace(req.LocalPath),
	}
	sj.OSS.Endpoint = strings.TrimSpace(req.OSS.Endpoint)
	sj.OSS.AccessKeyID = strings.TrimSpace(req.OSS.AccessKeyID)
	sj.OSS.BucketName = strings.TrimSpace(req.OSS.BucketName)
	sj.OSS.AccessKeySecret = mergeSecret(req.OSS.AccessKeySecret, old.OSS.AccessKeySecret)

	sj.MinIO.Endpoint = strings.TrimSpace(req.MinIO.Endpoint)
	sj.MinIO.AccessKeyID = strings.TrimSpace(req.MinIO.AccessKeyID)
	sj.MinIO.BucketName = strings.TrimSpace(req.MinIO.BucketName)
	sj.MinIO.UseSSL = req.MinIO.UseSSL
	sj.MinIO.AccessKeySecret = mergeSecret(req.MinIO.AccessKeySecret, old.MinIO.AccessKeySecret)

	if sj.Driver == "local" && sj.LocalPath == "" {
		return fmt.Errorf("本地存储路径不能为空")
	}
	if sj.Driver == "oss" {
		if sj.OSS.Endpoint == "" || sj.OSS.AccessKeyID == "" || sj.OSS.BucketName == "" {
			return fmt.Errorf("OSS 配置不完整")
		}
		if sj.OSS.AccessKeySecret == "" {
			return fmt.Errorf("OSS AccessKeySecret 未配置")
		}
	}
	if sj.Driver == "minio" {
		if sj.MinIO.Endpoint == "" || sj.MinIO.AccessKeyID == "" || sj.MinIO.BucketName == "" {
			return fmt.Errorf("MinIO 配置不完整")
		}
		if sj.MinIO.AccessKeySecret == "" {
			return fmt.Errorf("MinIO AccessKeySecret 未配置")
		}
	}

	cfg := storageJSONToConfig(&sj)
	if err := applyStorageRuntime(cfg); err != nil {
		return fmt.Errorf("应用存储配置失败: %w", err)
	}

	raw, err := json.Marshal(sj)
	if err != nil {
		return err
	}
	if err := s.upsertResource(ctx, KindStorage, string(raw)); err != nil {
		return err
	}
	config.GlobalConfig.Storage = *cfg
	return nil
}

// UpdateSMS 保存短信配置并热更新
func (s *ConfigService) UpdateSMS(ctx context.Context, req *dto.UpdateSMSRequest) error {
	existing, _ := s.getResourceRaw(ctx, KindSMS)
	var old smsJSON
	if strings.TrimSpace(existing) != "" && existing != "{}" {
		_ = json.Unmarshal([]byte(existing), &old)
	} else {
		old = configToSMSJSON(&config.GlobalConfig.SMS)
	}

	provider := sms.NormalizeProvider(req.Provider)
	codeTTL := strings.TrimSpace(req.CodeTTL)
	resendInterval := strings.TrimSpace(req.ResendInterval)
	if provider == "off" {
		// 关闭时沿用原间隔，缺省则用默认值（表单不再展示）
		if codeTTL == "" {
			codeTTL = old.CodeTTL
		}
		if resendInterval == "" {
			resendInterval = old.ResendInterval
		}
		if codeTTL == "" {
			codeTTL = "300s"
		}
		if resendInterval == "" {
			resendInterval = "60s"
		}
	} else {
		if _, err := time.ParseDuration(codeTTL); err != nil {
			return fmt.Errorf("验证码有效期格式错误，请填写秒数")
		}
		if _, err := time.ParseDuration(resendInterval); err != nil {
			return fmt.Errorf("重发间隔格式错误，请填写秒数")
		}
	}

	sj := smsJSON{
		Provider:       provider,
		CodeTTL:        codeTTL,
		ResendInterval: resendInterval,
	}
	sj.Aliyun.AccessKeyID = strings.TrimSpace(req.Aliyun.AccessKeyID)
	sj.Aliyun.SignName = strings.TrimSpace(req.Aliyun.SignName)
	sj.Aliyun.TemplateCode = strings.TrimSpace(req.Aliyun.TemplateCode)
	sj.Aliyun.AccessKeySecret = mergeSecret(req.Aliyun.AccessKeySecret, old.Aliyun.AccessKeySecret)

	sj.Tencent.SecretID = strings.TrimSpace(req.Tencent.SecretID)
	sj.Tencent.SdkAppID = strings.TrimSpace(req.Tencent.SdkAppID)
	sj.Tencent.SignName = strings.TrimSpace(req.Tencent.SignName)
	sj.Tencent.TemplateID = strings.TrimSpace(req.Tencent.TemplateID)
	sj.Tencent.SecretKey = mergeSecret(req.Tencent.SecretKey, old.Tencent.SecretKey)

	switch sj.Provider {
	case "off":
		// 关闭无需校验密钥与间隔表单项
	case "aliyun":
		if sj.Aliyun.AccessKeyID == "" {
			return fmt.Errorf("请填写阿里云 AccessKey ID")
		}
		if sj.Aliyun.AccessKeySecret == "" {
			return fmt.Errorf("请填写阿里云 AccessKey Secret")
		}
		if sj.Aliyun.SignName == "" {
			return fmt.Errorf("请填写阿里云短信签名")
		}
		if sj.Aliyun.TemplateCode == "" {
			return fmt.Errorf("请填写阿里云模板 Code")
		}
	case "tencent":
		if sj.Tencent.SecretID == "" {
			return fmt.Errorf("请填写腾讯云 SecretId")
		}
		if sj.Tencent.SecretKey == "" {
			return fmt.Errorf("请填写腾讯云 SecretKey")
		}
		if sj.Tencent.SdkAppID == "" {
			return fmt.Errorf("请填写腾讯云 SdkAppId")
		}
		if sj.Tencent.SignName == "" {
			return fmt.Errorf("请填写腾讯云短信签名")
		}
		if sj.Tencent.TemplateID == "" {
			return fmt.Errorf("请填写腾讯云模板 ID")
		}
	default:
		return fmt.Errorf("不支持的短信服务商: %s", sj.Provider)
	}

	cfg, err := smsJSONToConfig(&sj)
	if err != nil {
		return err
	}
	if err := sms.Init(cfg); err != nil {
		return fmt.Errorf("应用短信配置失败: %w", err)
	}

	raw, err := json.Marshal(sj)
	if err != nil {
		return err
	}
	if err := s.upsertResource(ctx, KindSMS, string(raw)); err != nil {
		return err
	}
	config.GlobalConfig.SMS = *cfg
	return nil
}

func (s *ConfigService) upsertResource(ctx context.Context, kind, content string) error {
	if s.resourceRepo == nil {
		return fmt.Errorf("资源配置仓储未初始化")
	}
	return s.resourceRepo.UpsertByKind(ctx, kind, content)
}

func applyStorageRuntime(cfg *config.StorageConfig) error {
	cp := *cfg
	if cp.Driver == "" {
		cp.Driver = "local"
	}
	if cp.Driver == "local" {
		cp.Local.Path = resolveLocalPath(cp.Local.Path)
	}
	return storage.Default.Apply(&cp)
}

func resolveLocalPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		p = "uploads/"
	}
	if filepath.IsAbs(p) {
		return p
	}
	root := config.ProjectRoot
	if root == "" {
		if wd, err := os.Getwd(); err == nil {
			root = wd
		}
	}
	if root == "" {
		return p
	}
	abs := filepath.Join(root, p)
	_ = os.MkdirAll(abs, 0o755)
	return abs
}

// displayLocalPath 表单展示用：项目根下的绝对路径还原为相对路径
func displayLocalPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return "uploads/"
	}
	root := strings.TrimSpace(config.ProjectRoot)
	if root == "" || !filepath.IsAbs(p) {
		return p
	}
	rel, err := filepath.Rel(root, p)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return p
	}
	return filepath.ToSlash(rel)
}

func mergeSecret(incoming, existing string) string {
	incoming = strings.TrimSpace(incoming)
	if incoming == "" || incoming == secretMask {
		return existing
	}
	return incoming
}

func maskIfSet(secret string) string {
	if secret == "" {
		return ""
	}
	return secretMask
}

func formatDuration(d time.Duration) string {
	if d <= 0 {
		return ""
	}
	// 统一按秒输出，便于后台表单只填数字
	sec := int64(d / time.Second)
	if sec < 1 {
		sec = 1
	}
	return fmt.Sprintf("%ds", sec)
}

func storageJSONToConfig(sj *storageJSON) *config.StorageConfig {
	cfg := &config.StorageConfig{
		Driver:      sj.Driver,
		MaxSize:     sj.MaxSize,
		AllowedExts: sj.AllowedExts,
		Local:       config.LocalStorageConfig{Path: sj.LocalPath},
		OSS: config.OSSStorageConfig{
			Endpoint:        sj.OSS.Endpoint,
			AccessKeyID:     sj.OSS.AccessKeyID,
			AccessKeySecret: sj.OSS.AccessKeySecret,
			BucketName:      sj.OSS.BucketName,
		},
		MinIO: config.MinIOStorageConfig{
			Endpoint:        sj.MinIO.Endpoint,
			AccessKeyID:     sj.MinIO.AccessKeyID,
			AccessKeySecret: sj.MinIO.AccessKeySecret,
			BucketName:      sj.MinIO.BucketName,
			UseSSL:          sj.MinIO.UseSSL,
		},
	}
	if cfg.Driver == "" {
		cfg.Driver = "local"
	}
	return cfg
}

func configToStorageJSON(cfg *config.StorageConfig) storageJSON {
	sj := storageJSON{
		Driver:      cfg.Driver,
		MaxSize:     cfg.MaxSize,
		AllowedExts: cfg.AllowedExts,
		LocalPath:   cfg.Local.Path,
	}
	sj.OSS.Endpoint = cfg.OSS.Endpoint
	sj.OSS.AccessKeyID = cfg.OSS.AccessKeyID
	sj.OSS.AccessKeySecret = cfg.OSS.AccessKeySecret
	sj.OSS.BucketName = cfg.OSS.BucketName
	sj.MinIO.Endpoint = cfg.MinIO.Endpoint
	sj.MinIO.AccessKeyID = cfg.MinIO.AccessKeyID
	sj.MinIO.AccessKeySecret = cfg.MinIO.AccessKeySecret
	sj.MinIO.BucketName = cfg.MinIO.BucketName
	sj.MinIO.UseSSL = cfg.MinIO.UseSSL
	return sj
}

func smsJSONToConfig(sj *smsJSON) (*config.SMSConfig, error) {
	ttl, err := time.ParseDuration(sj.CodeTTL)
	if err != nil {
		return nil, fmt.Errorf("codeTTL 无效: %w", err)
	}
	resend, err := time.ParseDuration(sj.ResendInterval)
	if err != nil {
		return nil, fmt.Errorf("resendInterval 无效: %w", err)
	}
	return &config.SMSConfig{
		Provider:       sms.NormalizeProvider(sj.Provider),
		CodeTTL:        ttl,
		ResendInterval: resend,
		Aliyun: config.AliyunSMSConfig{
			AccessKeyID:     sj.Aliyun.AccessKeyID,
			AccessKeySecret: sj.Aliyun.AccessKeySecret,
			SignName:        sj.Aliyun.SignName,
			TemplateCode:    sj.Aliyun.TemplateCode,
		},
		Tencent: config.TencentSMSConfig{
			SecretID:   sj.Tencent.SecretID,
			SecretKey:  sj.Tencent.SecretKey,
			AppID:      sj.Tencent.SdkAppID,
			SignName:   sj.Tencent.SignName,
			TemplateID: sj.Tencent.TemplateID,
		},
	}, nil
}

func configToSMSJSON(cfg *config.SMSConfig) smsJSON {
	sj := smsJSON{
		Provider:       sms.NormalizeProvider(cfg.Provider),
		CodeTTL:        formatDuration(cfg.CodeTTL),
		ResendInterval: formatDuration(cfg.ResendInterval),
	}
	if sj.CodeTTL == "" {
		sj.CodeTTL = "300s"
	}
	if sj.ResendInterval == "" {
		sj.ResendInterval = "60s"
	}
	sj.Aliyun.AccessKeyID = cfg.Aliyun.AccessKeyID
	sj.Aliyun.AccessKeySecret = cfg.Aliyun.AccessKeySecret
	sj.Aliyun.SignName = cfg.Aliyun.SignName
	sj.Aliyun.TemplateCode = cfg.Aliyun.TemplateCode
	sj.Tencent.SecretID = cfg.Tencent.SecretID
	sj.Tencent.SecretKey = cfg.Tencent.SecretKey
	sj.Tencent.SdkAppID = cfg.Tencent.AppID
	sj.Tencent.SignName = cfg.Tencent.SignName
	sj.Tencent.TemplateID = cfg.Tencent.TemplateID
	return sj
}
