package config

import "os"

type Config struct {
	HTTP        HTTPConfig
	Postgres    PostgresConfig
	TigerBeetle TigerBeetleConfig
	Kafka       KafkaConfig
}

type HTTPConfig struct {
	Addr string
}

type PostgresConfig struct {
	URL string
}

type TigerBeetleConfig struct {
	ClusterID uint64
	Addresses []string
}

type KafkaConfig struct {
	Brokers      []string
	DepositTopic string
	GroupID      string
}

func Load() Config {
	return Config{
		HTTP: HTTPConfig{Addr: getEnv("HTTP_ADDR", ":8080")},
		Postgres: PostgresConfig{
			URL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/ledger?sslmode=disable"),
		},
		TigerBeetle: TigerBeetleConfig{
			ClusterID: 0,
			Addresses: []string{getEnv("TIGERBEETLE_ADDRESS", "3000")},
		},
		Kafka: KafkaConfig{
			Brokers:      []string{getEnv("KAFKA_BROKER", "localhost:9092")},
			DepositTopic: getEnv("KAFKA_DEPOSIT_TOPIC", "deposits"),
			GroupID:      getEnv("KAFKA_GROUP_ID", "easyledger"),
		},
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
