package utils

import (
	"context"
	"os"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var client *mongo.Client

func init() {
	MONGODB_URI := os.Getenv("MONGODB_URI")
	mongoClient, err := mongo.Connect(context.Background(), options.Client().ApplyURI(MONGODB_URI))
	if err != nil {
		panic(err)
	}
	client = mongoClient
}

func GetCollection(collectionName string) *mongo.Collection {
	return client.Database("signa").Collection(collectionName)
}
