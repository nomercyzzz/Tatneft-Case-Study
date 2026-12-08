package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func Connect(ctx context.Context, uri string) (*mongo.Client, error) {
	client, err := mongo.Connect(
		options.Client().ApplyURI(uri),
	)

	if err != nil {
		return nil, fmt.Errorf("Connect to mongoDB: %w", err)
	}

	if err = client.Ping(ctx, nil); err != nil {
		closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

		defer cancel()

		if err := client.Disconnect(closeCtx); err != nil {
			log.Println(err)
		}

		return nil, fmt.Errorf("ping MongoDB: %w", err)
	}

	return client, nil
}