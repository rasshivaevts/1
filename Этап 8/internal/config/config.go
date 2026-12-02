package config

import (
	"bufio"
	"log"
	"os"
	"strings"
)

type Config struct {
	Port   string
	DBPath string
}

func Load() *Config {
	// Значения по умолчанию
	cfg := &Config{
		Port:   ":8080",
		DBPath: "expenses.db",
	}

	file, err := os.Open(".env")
	if err != nil {
		log.Println("Файл .env не найден, используем настройки по умолчанию")
		return cfg
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])

		switch key {
		case "PORT":
			cfg.Port = val
		case "DB_PATH":
			cfg.DBPath = val
		}
	}

	return cfg
}