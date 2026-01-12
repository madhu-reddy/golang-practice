package main

import (
	"fmt"
	"log"
	"time"

	_ "github.com/joho/godotenv/autoload"
	"github.com/ardanlabs/conf/v3"
)

type Config struct {
	SnipeIT struct {
		BaseURL  string        `conf:"env:SNIPEIT_BASE_URL"`
		APIToken string        `conf:"env:SNIPEIT_API_TOKEN"`
		Timeout  time.Duration `conf:"default:30s,env:SNIPEIT_TIMEOUT"`
		CacheTTL time.Duration `conf:"default:8h,env:SNIPEIT_CREDS_CACHE_TTL"`
	}
}

func main() {
	var cfg Config

	_, err := conf.Parse("", &cfg)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("BaseURL:  %s\n", cfg.SnipeIT.BaseURL)
	fmt.Printf("APIToken: %s\n", cfg.SnipeIT.APIToken)
	fmt.Printf("Timeout:  %s\n", cfg.SnipeIT.Timeout)
	fmt.Printf("CacheTTL: %s\n", cfg.SnipeIT.CacheTTL)
}
