package storage

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"arlo-admin/internal/config"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// MinIODriver MinIO / S3 兼容存储
type MinIODriver struct {
	client *minio.Client
	bucket string
}

// NewMinIODriver 创建 MinIO 驱动
func NewMinIODriver(cfg *config.MinIOStorageConfig) (*MinIODriver, error) {
	if cfg == nil {
		return nil, fmt.Errorf("minio config is nil")
	}
	endpoint, useSSL := normalizeMinIOEndpoint(cfg.Endpoint, cfg.UseSSL)
	accessKey := strings.TrimSpace(cfg.AccessKeyID)
	secret := strings.TrimSpace(cfg.AccessKeySecret)
	bucket := strings.TrimSpace(cfg.BucketName)
	if endpoint == "" || accessKey == "" || bucket == "" {
		return nil, fmt.Errorf("minio config incomplete: endpoint/accessKeyId/bucketName required")
	}
	if secret == "" {
		return nil, fmt.Errorf("minio AccessKeySecret 未配置")
	}

	opts := &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secret, ""),
		Secure: useSSL,
		// IP:端口 / 自建 MinIO 必须用 path-style，否则易出现 signature mismatch
		BucketLookup: minio.BucketLookupPath,
	}
	client, err := minio.New(endpoint, opts)
	if err != nil {
		return nil, fmt.Errorf("minio client init failed: %w", err)
	}

	ctx := context.Background()
	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		return nil, fmt.Errorf("minio 连接失败（请核对 Endpoint / AccessKey / Secret，且 Endpoint 勿带路径）: %w", err)
	}
	if !exists {
		if err := client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("minio create bucket %q failed: %w", bucket, err)
		}
	}

	return &MinIODriver{client: client, bucket: bucket}, nil
}

func normalizeMinIOEndpoint(raw string, useSSL bool) (string, bool) {
	ep := strings.TrimSpace(raw)
	lower := strings.ToLower(ep)
	switch {
	case strings.HasPrefix(lower, "https://"):
		ep = ep[len("https://"):]
		useSSL = true
	case strings.HasPrefix(lower, "http://"):
		ep = ep[len("http://"):]
		useSSL = false
	}
	ep = strings.TrimSuffix(ep, "/")
	// 去掉误填的路径，只保留 host:port
	if i := strings.Index(ep, "/"); i >= 0 {
		ep = ep[:i]
	}
	return ep, useSSL
}

// Save 上传到 MinIO
func (d *MinIODriver) Save(ctx context.Context, key string, reader io.Reader) error {
	_, err := d.client.PutObject(ctx, d.bucket, key, reader, -1, minio.PutObjectOptions{
		ContentType: "application/octet-stream",
	})
	if err != nil {
		return fmt.Errorf("minio upload failed: %w", err)
	}
	return nil
}

// Open 从 MinIO 读取
func (d *MinIODriver) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	obj, err := d.client.GetObject(ctx, d.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("minio download failed: %w", err)
	}
	if _, err := obj.Stat(); err != nil {
		_ = obj.Close()
		resp := minio.ToErrorResponse(err)
		if resp.StatusCode == http.StatusNotFound || resp.Code == "NoSuchKey" {
			return nil, fmt.Errorf("minio object not found: %s", key)
		}
		return nil, fmt.Errorf("minio download failed: %w", err)
	}
	return obj, nil
}

// Remove 删除对象（不存在视为成功）
func (d *MinIODriver) Remove(ctx context.Context, key string) error {
	err := d.client.RemoveObject(ctx, d.bucket, key, minio.RemoveObjectOptions{})
	if err != nil {
		resp := minio.ToErrorResponse(err)
		if resp.StatusCode == http.StatusNotFound || resp.Code == "NoSuchKey" {
			return nil
		}
		return fmt.Errorf("minio delete failed: %w", err)
	}
	return nil
}
