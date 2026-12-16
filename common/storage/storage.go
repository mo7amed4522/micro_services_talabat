package storage

import (
	"context"
	"errors"
	"io"
)

var ErrInvalidStorage = errors.New("invalid storage configuration")

type Object struct {
	Key      string
	URL      string
	MimeType string
	Size     int64
}

type Store interface {
	Put(ctx context.Context, key string, contentType string, reader io.Reader) (*Object, error)
	Get(ctx context.Context, key string) ([]byte, error)
	Delete(ctx context.Context, key string) error
	URL(key string) string
}

type Config struct {
	Env       string
	Driver    string
	LocalPath string
	PublicURL string
	CDN       CDNConfig
}

type CDNConfig struct {
	Provider  string
	Endpoint  string
	Bucket    string
	AccessKey string
	SecretKey string
	Region    string
	PublicURL string
}

func New(cfg Config) (Store, error) {
	if cfg.Env == "dev" || cfg.Driver == "local" {
		if cfg.Driver != "" && cfg.Driver != "local" {
			return nil, ErrInvalidStorage
		}
		return NewLocal(cfg.LocalPath, cfg.PublicURL)
	}
	if cfg.Env == "prod" {
		switch cfg.CDN.Provider {
		case "aliyun_oss", "aws_s3", "minio", "qiniu", "cos":
			return nil, errors.New("production CDN provider implementation must be registered in the upload service")
		default:
			return nil, errors.New("unsupported production CDN provider")
		}
	}
	return nil, ErrInvalidStorage
}
