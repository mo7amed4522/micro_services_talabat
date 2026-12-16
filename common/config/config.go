package config

import "time"

type Server struct {
	Name     string   `mapstructure:"name" yaml:"name"`
	Env      string   `mapstructure:"env" yaml:"env"`
	GRPC     GRPC     `mapstructure:"grpc" yaml:"grpc"`
	Database Database `mapstructure:"database" yaml:"database"`
	Redis    Redis    `mapstructure:"redis" yaml:"redis"`
	Logger   Logger   `mapstructure:"logger" yaml:"logger"`
	JWT      JWT      `mapstructure:"jwt" yaml:"jwt"`
	Storage  Storage  `mapstructure:"storage" yaml:"storage"`
	Buffer   Buffer   `mapstructure:"buffer" yaml:"buffer"`
}

type GRPC struct {
	Host    string        `mapstructure:"host" yaml:"host"`
	Port    int           `mapstructure:"port" yaml:"port"`
	Timeout time.Duration `mapstructure:"timeout" yaml:"timeout"`
}

type Database struct {
	Driver  string `mapstructure:"driver" yaml:"driver"`
	DSN     string `mapstructure:"dsn" yaml:"dsn"`
	MaxOpen int    `mapstructure:"max_open" yaml:"max_open"`
	MaxIdle int    `mapstructure:"max_idle" yaml:"max_idle"`
}

type Redis struct {
	Addr     string `mapstructure:"addr" yaml:"addr"`
	Username string `mapstructure:"username" yaml:"username"`
	Password string `mapstructure:"password" yaml:"password"`
	DB       int    `mapstructure:"db" yaml:"db"`
}

type Logger struct {
	Level string `mapstructure:"level" yaml:"level"`
	Path  string `mapstructure:"path" yaml:"path"`
}

type JWT struct {
	Secret     string        `mapstructure:"secret" yaml:"secret"`
	Issuer     string        `mapstructure:"issuer" yaml:"issuer"`
	AccessTTL  time.Duration `mapstructure:"access_ttl" yaml:"access_ttl"`
	RefreshTTL time.Duration `mapstructure:"refresh_ttl" yaml:"refresh_ttl"`
}

type Storage struct {
	Driver string       `mapstructure:"driver" yaml:"driver"`
	Local  LocalStorage `mapstructure:"local" yaml:"local"`
	CDN    CDNStorage   `mapstructure:"cdn" yaml:"cdn"`
}

type LocalStorage struct {
	Path      string `mapstructure:"path" yaml:"path"`
	PublicURL string `mapstructure:"public_url" yaml:"public_url"`
}

type CDNStorage struct {
	Provider  string `mapstructure:"provider" yaml:"provider"`
	Endpoint  string `mapstructure:"endpoint" yaml:"endpoint"`
	Bucket    string `mapstructure:"bucket" yaml:"bucket"`
	AccessKey string `mapstructure:"access_key" yaml:"access_key"`
	SecretKey string `mapstructure:"secret_key" yaml:"secret_key"`
	Region    string `mapstructure:"region" yaml:"region"`
	PublicURL string `mapstructure:"public_url" yaml:"public_url"`
}

type Buffer struct {
	Driver string       `mapstructure:"driver" yaml:"driver"`
	Redis  RedisBuffer  `mapstructure:"redis" yaml:"redis"`
	Kafka  KafkaBuffer  `mapstructure:"kafka" yaml:"kafka"`
	Rabbit RabbitBuffer `mapstructure:"rabbitmq" yaml:"rabbitmq"`
}

type RedisBuffer struct {
	Stream        string `mapstructure:"stream" yaml:"stream"`
	ConsumerGroup string `mapstructure:"consumer_group" yaml:"consumer_group"`
	ConsumerName  string `mapstructure:"consumer_name" yaml:"consumer_name"`
}

type KafkaBuffer struct {
	Brokers []string `mapstructure:"brokers" yaml:"brokers"`
	Topic   string   `mapstructure:"topic" yaml:"topic"`
	Group   string   `mapstructure:"group" yaml:"group"`
}

type RabbitBuffer struct {
	URL      string `mapstructure:"url" yaml:"url"`
	Exchange string `mapstructure:"exchange" yaml:"exchange"`
	Queue    string `mapstructure:"queue" yaml:"queue"`
}
