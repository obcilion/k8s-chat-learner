package store

import (
	"context"
	"docker-chat/models"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"
)

func GetClients(redisClient *redis.Client, ctx context.Context) ([]models.Client, error) {
    clientIds, err := redisClient.SMembers(ctx, redisAllClientsKey()).Result()
    if err != nil {
        return nil, fmt.Errorf("failed to get client ids: %w", err)
    }

    clients := make([]models.Client, 0, len(clientIds))
    for _, id := range clientIds {
        clientJSON, err := redisClient.Get(ctx, redisClientKey(id)).Result()
        if err != nil {
            return nil, fmt.Errorf("failed to get client %s: %w", id, err)
        }

        var client models.Client
        if err := json.Unmarshal([]byte(clientJSON), &client); err != nil {
            return nil, fmt.Errorf("failed to unmarshal client %s: %w", id, err)
        }

        clients = append(clients, client)
    }

    return clients, nil
}

func SetClient(redisClient *redis.Client, ctx context.Context, client models.Client) error {
	clientJSON, err := json.Marshal(client)
	if(err != nil) {
		return fmt.Errorf("failed to marshal client json: %w", err)
	}

	if err := redisClient.Set(ctx, redisClientKey(client.Id), clientJSON, 0).Err(); err != nil {
        return fmt.Errorf("failed to set redis client: %w", err)
    }
    
    if err := redisClient.SAdd(ctx, redisAllClientsKey(), client.Id).Err(); err != nil {
        return fmt.Errorf("failed to add client to redis set: %w", err)
    }

	return nil
}

// Keys

func redisClientKey(cliendId string) string {
	return fmt.Sprintf("clients:%s", cliendId)
}

func redisAllClientsKey() string {
	return "clients:all"
}

