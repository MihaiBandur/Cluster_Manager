package config

import (
	"os"
	"strings"
)

type Config struct {
	Port         string
	AuthGRPCAddr string

	Mongo MongoConfig

	AllowedOrigins []string // folderul fisierelor de scripturi
	ScriptsDir     string
	// IPCSocketPath si JobStatusURL: socketul executorului din student-kit si link-ul catre
	// Job Status Service. Daca lipseste oricare, serviciul raspunde cu task-uri mock (SP 1.3).
	IPCSocketPath string
	JobStatusURL  string
	TLS           TLSConfig
	LogFile       string
}

type TLSConfig struct {
	CertFile string
	KeyFile  string
}

type MongoConfig struct {
	Addr     string
	Database string
	Username string
	Password string
}

func Load() Config {
	return Config{
		Port:           GetEnv("PORT", "8080"),
		AuthGRPCAddr:   GetEnv("AUTH_GRPC_ADDR", "127.0.0.1:50051"),
		AllowedOrigins: splitList(GetEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173")),
		ScriptsDir:     GetEnv("SCRIPTS_DIR", "data/scripts"),
		IPCSocketPath:  os.Getenv("IPC_SOCKET_PATH"),
		JobStatusURL:   os.Getenv("JOB_STATUS_URL"),
		Mongo:          LoadMongoConfig(),
		TLS:            LoadTLSConfig(),
		LogFile:        os.Getenv("LOG_FILE"),
	}
}

func GetEnv(key string, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

func splitList(value string) []string {
	var items []string
	for item := range strings.SplitSeq(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			items = append(items, item)
		}
	}
	return items
}

func LoadTLSConfig() TLSConfig {
	return TLSConfig{CertFile: os.Getenv("TLS_CERT_FILE"), KeyFile: os.Getenv("TLS_KEY_FILE")}
}

func LoadMongoConfig() MongoConfig {
	return MongoConfig{
		Addr:     GetEnv("MONGO_ADDR", "127.0.0.1:27017"),
		Database: os.Getenv("MONGO_DB_NAME"),
		Username: os.Getenv("MONGO_APP_USERNAME"),
		Password: readSecret("MONGO_APP_PASSWORD"),
	}
}

func readSecret(key string) string {
	if path := os.Getenv(key + "_FILE"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return ""
		}
		return strings.TrimRight(string(data), "\n")
	}
	return os.Getenv(key)
}
