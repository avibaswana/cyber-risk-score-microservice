package db

import (
	"context"
	"log"
	"os"
	"time"

	"risk/internal/models"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/bson"
)

var collection *mongo.Collection


func InitMongo() {
	uri := os.Getenv("MONGO_URI")
	dbName := os.Getenv("DB_NAME")
	collectionName := os.Getenv("COLLECTION_NAME")

	if uri == "" || dbName == "" || collectionName == "" {
		log.Fatal("Missing one or more MongoDB environment variables (MONGO_URI, DB_NAME, COLLECTION_NAME)")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatalf("MongoDB ping failed: %v", err)
	}

	collection = client.Database(dbName).Collection(collectionName)
	log.Println("MongoDB connected successfully")
}


func StoreRiskScore(score models.RiskScore) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := collection.InsertOne(ctx, score)
	if err != nil {
		log.Printf("Failed to insert risk score for asset %s: %v", score.AssetID, err)
	}
	return err
}

func GetAllRiskScores() ([]models.RiskScore, error) {
	var results []models.RiskScore

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var risk models.RiskScore
		if err := cursor.Decode(&risk); err != nil {
			log.Printf("Error decoding risk: %v", err)
			continue
		}
		results = append(results, risk)
	}

	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return results, nil
}


func ClearAllRiskScores() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := collection.DeleteMany(ctx, bson.M{})
	return err
}








