package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ardanlabs/conf/v3"
	_ "github.com/joho/godotenv/autoload"
)

type Config struct {
	Kafka struct {
		Brokers        []string      `conf:"env:KAFKA_BROKERS,required"`
		Topic          string        `conf:"env:KAFKA_TOPIC,required"`
		ConsumerGroup  string        `conf:"env:KAFKA_CONSUMER_GROUP,default:my-consumer"`
		SessionTimeout time.Duration `conf:"env:KAFKA_SESSION_TIMEOUT,default:10s"`
	}
	TLS struct {
		Enabled  bool   `conf:"env:KAFKA_TLS_ENABLED,default:false"`
		CertFile string `conf:"env:KAFKA_TLS_CERT"`
		KeyFile  string `conf:"env:KAFKA_TLS_KEY"`
		CAFile   string `conf:"env:KAFKA_TLS_CA"`
	}
	Logging struct {
		Level  string `conf:"env:LOG_LEVEL,default:info"`
		Format string `conf:"env:LOG_FORMAT,default:json"`
	}
}

func main() {
	var cfg Config

	help, err := conf.Parse("", &cfg)
	if err != nil {
		if err == conf.ErrHelpWanted {
			fmt.Println(help)
			os.Exit(0)
		}
		log.Fatalf("parsing config: %v", err)
	}

	// Validate TLS config
	if cfg.TLS.Enabled {
		if cfg.TLS.CertFile == "" || cfg.TLS.KeyFile == "" {
			log.Fatal("TLS enabled but KAFKA_TLS_CERT and KAFKA_TLS_KEY not set")
		}
	}

	fmt.Printf("Brokers: %v\n", cfg.Kafka.Brokers)
	fmt.Printf("Topic: %s\n", cfg.Kafka.Topic)
	fmt.Printf("Group: %s\n", cfg.Kafka.ConsumerGroup)
	fmt.Printf("TLS: %v\n", cfg.TLS.Enabled)
}
