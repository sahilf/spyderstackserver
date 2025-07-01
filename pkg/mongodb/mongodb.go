package mongodb

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	mongoClientInstance DbClient
	once                sync.Once
)

// DbClient is the interface for interacting with MongoDB
type DbClient interface {
	Insert(collection string, document interface{}, ctx context.Context) (string, error)
	InsertMany(collection string, documents []interface{}, ctx context.Context) ([]string, error)
	FindOne(collection string, filter map[string]interface{}, ctx context.Context, opts ...*options.FindOneOptions) (map[string]interface{}, error)
	Find(collection string, filter map[string]interface{}, ctx context.Context, opts ...*options.FindOptions) ([]map[string]interface{}, error)
	Distinct(collection string, field string, filter map[string]interface{}, ctx context.Context, opts ...*options.DistinctOptions) ([]interface{}, error)
	UpdateOne(collection string, filter map[string]interface{}, update map[string]interface{}, ctx context.Context, opts ...*options.UpdateOptions) (int64, error)
	UpdateMany(collection string, filter map[string]interface{}, update map[string]interface{}, ctx context.Context, opts ...*options.UpdateOptions) (int64, error)
	DeleteOne(collection string, filter map[string]interface{}, ctx context.Context, opts ...*options.DeleteOptions) (int64, error)
	DeleteMany(collection string, filter map[string]interface{}, ctx context.Context, opts ...*options.DeleteOptions) (int64, error)
	Count(collection string, filter map[string]interface{}, ctx context.Context, opts ...*options.CountOptions) (int64, error)
	DropCollection(collection string, ctx context.Context) error
	Close() error
}

// mongoDBClient is the concrete implementation of DbClient
type mongoDBClient struct {
	client     *mongo.Client
	database   *mongo.Database
	cancelFunc context.CancelFunc
}

// NewMongoDBClient initializes and returns a new MongoDB client (no auth)
func NewMongoDBClient(uri, database string, timeout time.Duration) (DbClient, error) {
	return NewMongoDBClientWithAuth(uri, database, "", "", timeout)
}

// NewMongoDBClientWithAuth initializes and returns a new MongoDB client with username/password authentication if provided.
// If username or password is empty, it connects without authentication.
func NewMongoDBClientWithAuth(uri, database, username, password string, timeout time.Duration) (DbClient, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	var initErr error
	once.Do(func() {
		clientOpts := options.Client().ApplyURI(uri)
		if username != "" && password != "" {
			cred := options.Credential{
				Username:   username,
				Password:   password,
				AuthSource: "admin", //TODO make this configurable if needed
			}
			clientOpts.SetAuth(cred)
		}

		client, err := mongo.Connect(ctx, clientOpts)
		if err != nil {
			cancel()
			initErr = fmt.Errorf("failed to connect to MongoDB: %w", err)
			return
		}

		// Test connection
		if err := client.Ping(ctx, nil); err != nil {
			cancel()
			initErr = fmt.Errorf("failed to ping MongoDB: %w", err)
		}
		mongoClientInstance = &mongoDBClient{
			client:     client,
			database:   client.Database(database),
			cancelFunc: cancel,
		}
	})
	if initErr != nil {
		return nil, initErr
	}

	return mongoClientInstance, nil
}

// Insert inserts a single document into a collection and returns the inserted ID
func (m *mongoDBClient) Insert(collection string, document interface{}, ctx context.Context) (string, error) {
	result, err := m.database.Collection(collection).InsertOne(ctx, document)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%v", result.InsertedID), nil
}

// InsertMany inserts multiple documents into a collection and returns the inserted IDs
func (m *mongoDBClient) InsertMany(collection string, documents []interface{}, ctx context.Context) ([]string, error) {
	result, err := m.database.Collection(collection).InsertMany(ctx, documents)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(result.InsertedIDs))
	for i, id := range result.InsertedIDs {
		ids[i] = fmt.Sprintf("%v", id)
	}
	return ids, nil
}

// FindOne fetches a single document matching the filter
func (m *mongoDBClient) FindOne(collection string, filter map[string]interface{}, ctx context.Context, opts ...*options.FindOneOptions) (map[string]interface{}, error) {
	var result map[string]interface{}
	err := m.database.Collection(collection).FindOne(ctx, ToBsonD(filter), opts...).Decode(&result)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return result, nil
}

// Find fetches multiple documents matching the filter
func (m *mongoDBClient) Find(collection string, filter map[string]interface{}, ctx context.Context, opts ...*options.FindOptions) ([]map[string]interface{}, error) {
	cursor, err := m.database.Collection(collection).Find(ctx, ToBsonD(filter), opts...)
	if err != nil {
		return nil, err
	}
	defer func(cursor *mongo.Cursor, ctx context.Context) {
		err := cursor.Close(ctx)
		if err != nil {
			//TODO: use logger package
			log.Printf("Error closing cursor: %v", err)
		}
	}(cursor, ctx)

	var results []map[string]interface{}
	for cursor.Next(ctx) {
		var doc map[string]interface{}
		if err := cursor.Decode(&doc); err != nil {
			return nil, err
		}
		results = append(results, doc)
	}
	return results, nil
}

func (m *mongoDBClient) Distinct(collection string, field string, filter map[string]interface{}, ctx context.Context, opts ...*options.DistinctOptions) ([]interface{}, error) {
	results, err := m.database.Collection(collection).Distinct(ctx, field, ToBsonD(filter), opts...)
	if err != nil {
		return nil, err
	}
	return results, nil
}

// UpdateOne updates a single document and returns the number of modified documents
func (m *mongoDBClient) UpdateOne(collection string, filter map[string]interface{}, update map[string]interface{}, ctx context.Context,
	opts ...*options.UpdateOptions) (int64, error) {
	result, err := m.database.Collection(collection).UpdateOne(ctx, ToBsonD(filter), update, opts...)
	if err != nil {
		return 0, err
	}
	return result.ModifiedCount, nil
}

// UpdateMany updates multiple documents and returns the number of modified documents
func (m *mongoDBClient) UpdateMany(collection string, filter map[string]interface{}, update map[string]interface{}, ctx context.Context,
	opts ...*options.UpdateOptions) (int64, error) {
	result, err := m.database.Collection(collection).UpdateMany(ctx, ToBsonD(filter), update, opts...)
	if err != nil {
		return 0, err
	}
	return result.ModifiedCount, nil
}

// DeleteOne deletes a single document and returns the number of deleted documents
func (m *mongoDBClient) DeleteOne(collection string, filter map[string]interface{}, ctx context.Context,
	opts ...*options.DeleteOptions) (int64, error) {
	result, err := m.database.Collection(collection).DeleteOne(ctx, ToBsonD(filter), opts...)
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}

// DeleteMany deletes multiple documents and returns the number of deleted documents
func (m *mongoDBClient) DeleteMany(collection string, filter map[string]interface{}, ctx context.Context,
	opts ...*options.DeleteOptions) (int64, error) {
	result, err := m.database.Collection(collection).DeleteMany(ctx, ToBsonD(filter), opts...)
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}

// Count counts documents matching the filter
func (m *mongoDBClient) Count(collection string, filter map[string]interface{}, ctx context.Context,
	opts ...*options.CountOptions) (int64, error) {
	count, err := m.database.Collection(collection).CountDocuments(ctx, ToBsonD(filter), opts...)
	if err != nil {
		return 0, err
	}
	return count, nil
}

// DropCollection drops a collection
func (m *mongoDBClient) DropCollection(collection string, ctx context.Context) error {
	return m.database.Collection(collection).Drop(ctx)
}

// Close closes the MongoDB client
func (m *mongoDBClient) Close() error {
	m.cancelFunc()
	return m.client.Disconnect(nil)
}

// ToBsonD Helper function to convert a map[string]interface{} to bson.D
func ToBsonD(filter map[string]interface{}) bson.D {
	if filter == nil || len(filter) == 0 {
		return bson.D{}
	}
	var bsonFilter bson.D
	for key, value := range filter {
		bsonFilter = append(bsonFilter, bson.E{Key: key, Value: value})
	}
	return bsonFilter
}
