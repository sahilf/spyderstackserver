package mongodb

import (
	"context"
	"go.mongodb.org/mongo-driver/mongo/options"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	testMongoURI   = "mongodb://localhost:27017"
	testDatabase   = "test_db"
	testCollection = "test_collection"
	testTimeout    = 10 * time.Second
)

/*
SETUP:

1. Install Docker Desktop

2. Run
	`docker run --name mongodb-local -d -p 27017:27017 mongo:latest`

3. Stop
	`docker stop mongodb-local`

4. Remove
	`docker rm mongodb-local`
*/

func clearDatabaseAndCollection(t *testing.T, dbName string, collectionName string) {
	client, err := mongo.NewClient(options.Client().ApplyURI(testMongoURI))
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()
	require.NoError(t, client.Connect(ctx))
	defer client.Disconnect(ctx)

	db := client.Database(dbName)
	err = db.Collection(collectionName).Drop(ctx)
	require.True(t, err == nil || err == mongo.ErrNilDocument, "Error dropping collection: %v", err)
}

func setupTestClient(t *testing.T) DbClient {
	// Clear the collection before each test
	clearDatabaseAndCollection(t, testDatabase, testCollection)

	client, err := NewMongoDBClient(testMongoURI, testDatabase, testTimeout)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = client.DropCollection(testCollection, nil)
		_ = client.Close()
	})
	return client
}

func TestIntegration_MongoDBClient(t *testing.T) {
	client := setupTestClient(t)

	// Insert One
	doc := map[string]interface{}{"name": "Alice", "age": 30}
	id, err := client.Insert(testCollection, doc, nil)
	require.NoError(t, err)
	require.NotEmpty(t, id)

	// FindOne
	found, err := client.FindOne(testCollection, map[string]interface{}{"name": "Alice"}, nil)
	require.NoError(t, err)
	require.Equal(t, "Alice", found["name"])
	require.EqualValues(t, 30, found["age"])

	// InsertMany
	docs := []interface{}{
		map[string]interface{}{"name": "Bob", "age": 25},
		map[string]interface{}{"name": "Carol", "age": 28},
	}
	ids, err := client.InsertMany(testCollection, docs, nil)
	require.NoError(t, err)
	require.Len(t, ids, 2)

	// Find
	results, err := client.Find(testCollection, map[string]interface{}{}, nil)
	require.NoError(t, err)
	require.Len(t, results, 3)

	// UpdateOne
	modified, err := client.UpdateOne(testCollection, map[string]interface{}{"name": "Alice"},
		bson.M{"$set": map[string]interface{}{"age": 31}}, nil)
	require.NoError(t, err)
	require.EqualValues(t, 1, modified)

	updated, err := client.FindOne(testCollection, map[string]interface{}{"name": "Alice"}, nil)
	require.NoError(t, err)
	require.EqualValues(t, 31, updated["age"])

	// UpdateMany
	modifiedMany, err := client.UpdateMany(testCollection, map[string]interface{}{"age": bson.M{"$gte": 25}},
		bson.M{"$inc": map[string]interface{}{"age": 1}}, nil)
	require.NoError(t, err)
	require.True(t, modifiedMany >= 1)

	// Count
	count, err := client.Count(testCollection, map[string]interface{}{}, nil)
	require.NoError(t, err)
	require.EqualValues(t, 3, count)

	// DeleteOne
	deleted, err := client.DeleteOne(testCollection, map[string]interface{}{"name": "Alice"}, nil)
	require.NoError(t, err)
	require.EqualValues(t, 1, deleted)

	// DeleteMany
	deletedMany, err := client.DeleteMany(testCollection, map[string]interface{}{"age": bson.M{"$gt": 25}}, nil)
	require.NoError(t, err)
	require.True(t, deletedMany >= 1)

	// After all deletes, collection should be empty or have only documents with age <= 25
	remaining, err := client.Find(testCollection, map[string]interface{}{}, nil)
	require.NoError(t, err)
	for _, doc := range remaining {
		require.True(t, doc["age"].(int32) <= 25)
	}
}
