package mongodb

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"

	"job-management-service/internal/config"
)

const connectTimeout = 5 * time.Second
const OperationTimeout = 5 * time.Second
const FindingTimeout = 3 * time.Second

func Connect(ctx context.Context, cfg config.MongoConfig) (*mongo.Database, error) {
	if missing := missingSettings(cfg); len(missing) > 0 {
		return nil, fmt.Errorf("lipsesc variabilele de mediu %s", strings.Join(missing, ", "))
	}

	opts := options.Client().
		// Ii spun programului Go sa se conecteze strict la adresa
		// pe care o primeste de la mine(interbare la lab)
		ApplyURI("mongodb://" + cfg.Addr + "/?directConnection=true").
		SetAuth(options.Credential{
			Username:   cfg.Username,
			Password:   cfg.Password,
			AuthSource: cfg.Database,
		}).
		// O lista nil din Go se scrie [] in loc de null
		SetBSONOptions(&options.BSONOptions{NilSliceAsEmpty: true}).
		SetServerSelectionTimeout(FindingTimeout).
		SetTimeout(OperationTimeout)

	client, err := mongo.Connect(opts)
	if err != nil {
		return nil, fmt.Errorf("configurarea clientului MongoDB: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, fmt.Errorf("MongoDB nu raspunde la %s sau autentificarea a esuat: %w", cfg.Addr, err)
	}
	return client.Database(cfg.Database), nil
}

func missingSettings(cfg config.MongoConfig) []string {
	var missing []string
	if cfg.Database == "" {
		missing = append(missing, "MONGO_DB_NAME")
	}
	if cfg.Username == "" {
		missing = append(missing, "MONGO_APP_USERNAME")
	}
	if cfg.Password == "" {
		missing = append(missing, "MONGO_APP_PASSWORD")
	}
	return missing
}
