package config

import (
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App      AppConfig
	HTTP     HTTPConfig
	Postgres PostgresConfig
	Redis    RedisConfig
	Kafka    KafkaConfig
	Logger   LoggerConfig
}

type AppConfig struct {
	Name    string
	Env     string
	Version string
}

type HTTPConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

type PostgresConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
	MaxConns int32
	MinConns int32
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
	PoolSize int
}

type KafkaConfig struct {
	Brokers  []string
	Producer ProducerConfig
	Consumer ConsumerConfig
	Topics   TopicConfig
}

type ProducerConfig struct {
	IDempotent   bool
	RequiredAcks int16
	MaxRetries   int
}

type ConsumerConfig struct {
	GroupID    string
	AutoCommit bool
}

type TopicConfig struct {
	OrderCreated      string
	InventoryReserved string
	OrderFailed       string
}

type LoggerConfig struct {
	Level string
	JSON  bool
}

var GlobalConfig *Config

func Load(envPath string) (*Config, error) {
	viper.AutomaticEnv() // ← сначала включаем чтение env-переменных
	viper.SetConfigType("env")

	// Пытаемся загрузить .env файл, но НЕ падаем, если его нет
	if envPath != "" {
		viper.SetConfigFile(envPath)
		if err := viper.ReadInConfig(); err != nil {
			// Логируем, но не возвращаем ошибку — env-переменные уже доступны
			// Можно добавить логгер сюда, если нужно
		}
	}

	// Устанавливаем дефолты для обязательных полей
	viper.SetDefault("APP_NAME", "shopstream")
	viper.SetDefault("APP_ENV", "development")
	viper.SetDefault("APP_VERSION", "1.0.0")
	viper.SetDefault("HTTP_PORT", "8081")
	viper.SetDefault("HTTP_READ_TIMEOUT", 30)
	viper.SetDefault("HTTP_WRITE_TIMEOUT", 30)
	viper.SetDefault("POSTGRES_PORT", "5432")
	viper.SetDefault("POSTGRES_SSL_MODE", "disable")
	viper.SetDefault("POSTGRES_MAX_CONNS", 10)
	viper.SetDefault("POSTGRES_MIN_CONNS", 2)
	viper.SetDefault("REDIS_PORT", "6379")
	viper.SetDefault("REDIS_DB", 0)
	viper.SetDefault("REDIS_POOL_SIZE", 10)
	viper.SetDefault("KAFKA_PRODUCER_IDEMPOTENT", true)
	viper.SetDefault("KAFKA_PRODUCER_REQUIRED_ACKS", -1)
	viper.SetDefault("KAFKA_PRODUCER_MAX_RETRIES", 3)
	viper.SetDefault("KAFKA_CONSUMER_AUTO_COMMIT", true)
	viper.SetDefault("LOGGER_LEVEL", "info")
	viper.SetDefault("LOGGER_JSON", false)

	cfg := &Config{
		App: AppConfig{
			Name:    viper.GetString("APP_NAME"),
			Env:     viper.GetString("APP_ENV"),
			Version: viper.GetString("APP_VERSION"),
		},
		HTTP: HTTPConfig{
			Port:         viper.GetString("HTTP_PORT"),
			ReadTimeout:  viper.GetDuration("HTTP_READ_TIMEOUT") * time.Second,
			WriteTimeout: viper.GetDuration("HTTP_WRITE_TIMEOUT") * time.Second,
		},
		Postgres: PostgresConfig{
			Host:     viper.GetString("POSTGRES_HOST"),
			Port:     viper.GetString("POSTGRES_PORT"),
			User:     viper.GetString("POSTGRES_USER"),
			Password: viper.GetString("POSTGRES_PASSWORD"),
			DBName:   viper.GetString("POSTGRES_DB"),
			SSLMode:  viper.GetString("POSTGRES_SSL_MODE"),
			MaxConns: viper.GetInt32("POSTGRES_MAX_CONNS"),
			MinConns: viper.GetInt32("POSTGRES_MIN_CONNS"),
		},
		Redis: RedisConfig{
			Host:     viper.GetString("REDIS_HOST"),
			Port:     viper.GetString("REDIS_PORT"),
			Password: viper.GetString("REDIS_PASSWORD"),
			DB:       viper.GetInt("REDIS_DB"),
			PoolSize: viper.GetInt("REDIS_POOL_SIZE"),
		},
		Kafka: KafkaConfig{
			Brokers: viper.GetStringSlice("KAFKA_BROKERS"),
			Producer: ProducerConfig{
				IDempotent:   viper.GetBool("KAFKA_PRODUCER_IDEMPOTENT"),
				RequiredAcks: int16(viper.GetInt("KAFKA_PRODUCER_REQUIRED_ACKS")),
				MaxRetries:   viper.GetInt("KAFKA_PRODUCER_MAX_RETRIES"),
			},
			Consumer: ConsumerConfig{
				GroupID:    viper.GetString("KAFKA_CONSUMER_GROUP_ID"),
				AutoCommit: viper.GetBool("KAFKA_CONSUMER_AUTO_COMMIT"),
			},
			Topics: TopicConfig{
				OrderCreated:      viper.GetString("KAFKA_TOPIC_ORDER_CREATED"),
				InventoryReserved: viper.GetString("KAFKA_TOPIC_INVENTORY_RESERVED"),
				OrderFailed:       viper.GetString("KAFKA_TOPIC_ORDER_FAILED"),
			},
		},
		Logger: LoggerConfig{
			Level: viper.GetString("LOGGER_LEVEL"),
			JSON:  viper.GetBool("LOGGER_JSON"),
		},
	}

	GlobalConfig = cfg
	return cfg, nil
}
