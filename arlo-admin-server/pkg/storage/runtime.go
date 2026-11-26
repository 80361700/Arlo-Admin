package storage

import (
	"strings"
	"sync"

	"arlo-admin/internal/config"
)

// Runtime 可热更新的存储运行时（驱动 / 大小限制 / 扩展名白名单）
type Runtime struct {
	mu      sync.RWMutex
	driver  Driver
	maxSize int64
	allowed map[string]struct{}
}

// Default 全局存储运行时（文件服务读写此实例）
var Default = &Runtime{
	driver:  NewLocalDriver("uploads/"),
	maxSize: 50 << 20,
	allowed: buildExtSet(nil),
}

// DefaultAllowedExts 未配置白名单时的内置默认（不含可执行/脚本类）
var DefaultAllowedExts = []string{
	"jpg", "jpeg", "png", "gif", "webp", "bmp", "ico", "svg",
	"mp3", "wav", "mp4", "webm", "mov", "avi",
	"pdf", "doc", "docx", "xls", "xlsx", "ppt", "pptx", "txt", "csv", "md",
	"zip", "rar", "7z",
}

func buildExtSet(exts []string) map[string]struct{} {
	if len(exts) == 0 {
		exts = DefaultAllowedExts
	}
	set := make(map[string]struct{}, len(exts))
	for _, e := range exts {
		e = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(e), "."))
		if e != "" {
			set[e] = struct{}{}
		}
	}
	return set
}

// Apply 按配置重建驱动与限制
func (r *Runtime) Apply(cfg *config.StorageConfig) error {
	if cfg == nil {
		cfg = &config.StorageConfig{Driver: "local", Local: config.LocalStorageConfig{Path: "uploads/"}}
	}
	cp := *cfg
	if cp.Driver == "" {
		cp.Driver = "local"
	}
	if (cp.Driver == "local") && strings.TrimSpace(cp.Local.Path) == "" {
		cp.Local.Path = "uploads/"
	}
	d, err := NewDriver(&cp)
	if err != nil {
		return err
	}
	maxSize := cp.MaxSize
	if maxSize <= 0 {
		maxSize = 50 << 20
	}
	r.mu.Lock()
	r.driver = d
	r.maxSize = maxSize
	r.allowed = buildExtSet(cp.AllowedExts)
	r.mu.Unlock()
	return nil
}

func (r *Runtime) Driver() Driver {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.driver
}

func (r *Runtime) MaxSize() int64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.maxSize
}

func (r *Runtime) AllowExt(ext string) bool {
	ext = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(ext), "."))
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.allowed[ext]
	return ok
}
