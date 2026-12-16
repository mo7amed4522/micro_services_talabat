package buffer

import "fmt"

func New(cfg FactoryConfig) (Broker, error) {
	switch cfg.Driver {
	case "", "memory":
		return NewMemoryBroker(), nil
	case "redis_streams", "redis":
		return NewRedisStreamsBroker(
			cfg.RedisAddr,
			cfg.RedisUsername,
			cfg.RedisPassword,
			cfg.RedisDB,
			cfg.Stream,
			cfg.ConsumerGroup,
			cfg.ConsumerName,
		)
	case "kafka":
		return NewKafkaBroker(cfg.KafkaBrokers, cfg.KafkaTopic, cfg.KafkaGroup)
	case "rabbitmq":
		return NewRabbitMQBroker(cfg.RabbitURL, cfg.RabbitExchange, cfg.RabbitQueue)
	default:
		return nil, fmt.Errorf("unsupported buffer driver %q", cfg.Driver)
	}
}
