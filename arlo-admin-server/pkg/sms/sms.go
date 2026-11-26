package sms

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"arlo-admin/internal/config"
	"arlo-admin/pkg/logger"

	"go.uber.org/zap"
)

// Sender 短信发送器
type Sender interface {
	Send(ctx context.Context, phone, code string) error
	Name() string
}

var (
	mu      sync.RWMutex
	current Sender = &DisabledSender{}
)

// Init 按配置初始化全局发送器
func Init(cfg *config.SMSConfig) error {
	if cfg == nil {
		cfg = &config.SMSConfig{Provider: "off"}
	}
	s, err := New(cfg)
	if err != nil {
		return err
	}
	mu.Lock()
	current = s
	mu.Unlock()
	logger.Logger.Info("sms sender ready", zap.String("provider", s.Name()))
	return nil
}

// Send 使用当前配置的渠道发送验证码短信
func Send(ctx context.Context, phone, code string) error {
	mu.RLock()
	s := current
	mu.RUnlock()
	if s == nil {
		return fmt.Errorf("短信发送器未初始化")
	}
	return s.Send(ctx, phone, code)
}

// NormalizeProvider 统一渠道名：off / aliyun / tencent
func NormalizeProvider(provider string) string {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "", "off", "close", "closed", "disabled", "none":
		return "off"
	case "aliyun", "ali", "dysms":
		return "aliyun"
	case "tencent", "qcloud", "tc":
		return "tencent"
	default:
		// 历史脏值一律视为关闭
		return "off"
	}
}

// New 根据 provider 创建发送器
func New(cfg *config.SMSConfig) (Sender, error) {
	switch NormalizeProvider(cfg.Provider) {
	case "off":
		return &DisabledSender{}, nil
	case "aliyun":
		return newAliyunSender(&cfg.Aliyun)
	case "tencent":
		return newTencentSender(&cfg.Tencent)
	default:
		return &DisabledSender{}, nil
	}
}
