package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readconcern"
	"go.mongodb.org/mongo-driver/v2/mongo/writeconcern"
)

const (
	connectionTimeout = 30
)

func main() {
	// Set up MongoDB connection
	mongoUri := os.Getenv("MONGO_URI")
	if mongoUri == "" {
		mongoUri = "mongodb://localhost:27017,localhost:27018,localhost:27019/?replicaSet=rs0"
	}
	
	fmt.Printf("🔗 Connecting to MongoDB at %s...\n", mongoUri)

	// Create client with timeout
	ctx, cancel := context.WithTimeout(context.Background(), connectionTimeout*time.Second)
	defer cancel()

	opts := options.Client().
		ApplyURI(mongoUri).
		SetConnectTimeout(connectionTimeout * time.Second).
		SetServerSelectionTimeout(connectionTimeout * time.Second)
	
	client, err := mongo.Connect(opts)
	if err != nil {
		log.Fatalf("❌ Failed to connect to MongoDB: %v", err)
	}
	defer func() {
		if err = client.Disconnect(context.Background()); err != nil {
			log.Printf("⚠️  Failed to disconnect: %v", err)
		}
	}()

	// Ping the database
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("❌ Failed to ping MongoDB: %v", err)
	}

	fmt.Println("✅ Successfully connected to MongoDB replica set!")

	// Test basic operations
	testBasicOperations(ctx, client)

	// Test transactions
	testTransactions(ctx, client)

	fmt.Println("🎉 All tests completed successfully!")
}

func testBasicOperations(ctx context.Context, client *mongo.Client) {
	fmt.Println("\n📊 Testing basic operations...")
	
	db := client.Database("testdb")
	collection := db.Collection("basic_test")

	// Clear existing data
	collection.Drop(ctx)

	// Insert a document
	result, err := collection.InsertOne(ctx, map[string]interface{}{
		"test":      "basic_operation",
		"timestamp": time.Now(),
	})
	if err != nil {
		log.Fatalf("❌ Failed to insert document: %v", err)
	}

	fmt.Printf("✅ Inserted document with ID: %v\n", result.InsertedID)

	// Count documents
	count, err := collection.CountDocuments(ctx, map[string]interface{}{})
	if err != nil {
		log.Fatalf("❌ Failed to count documents: %v", err)
	}

	fmt.Printf("✅ Document count: %d\n", count)
}

func testTransactions(ctx context.Context, client *mongo.Client) {
	fmt.Println("\n💸 Testing transactions...")

	db := client.Database("testdb")
	collection := db.Collection("accounts")

	// Clear existing data
	collection.Drop(ctx)

	// Insert initial account data
	initialAccounts := []interface{}{
		map[string]interface{}{"_id": "alice", "name": "Alice", "balance": 1000},
		map[string]interface{}{"_id": "bob", "name": "Bob", "balance": 500},
	}

	_, err := collection.InsertMany(ctx, initialAccounts)
	if err != nil {
		log.Fatalf("❌ Failed to insert initial accounts: %v", err)
	}

	fmt.Println("📊 Initial account balances:")
	printAccounts(ctx, collection)

	// Start a session for transaction
	session, err := client.StartSession()
	if err != nil {
		log.Fatalf("❌ Failed to start session: %v", err)
	}
	defer session.EndSession(ctx)

	// Transaction options
	txnOpts := options.Transaction().
		SetReadConcern(readconcern.Majority()).
		SetWriteConcern(writeconcern.Majority())

	// Perform transaction
	result, err := session.WithTransaction(ctx, func(sc context.Context) (interface{}, error) {
		fmt.Println("🔄 Executing transaction: Transfer $200 from Alice to Bob...")

		// Deduct from Alice
		aliceResult, err := collection.UpdateOne(
			sc,
			map[string]interface{}{"_id": "alice"},
			map[string]interface{}{"$inc": map[string]interface{}{"balance": -200}},
		)
		if err != nil {
			return nil, fmt.Errorf("failed to deduct from Alice: %w", err)
		}

		if aliceResult.ModifiedCount == 0 {
			return nil, fmt.Errorf("alice account not found or not modified")
		}

		// Add to Bob
		bobResult, err := collection.UpdateOne(
			sc,
			map[string]interface{}{"_id": "bob"},
			map[string]interface{}{"$inc": map[string]interface{}{"balance": 200}},
		)
		if err != nil {
			return nil, fmt.Errorf("failed to add to Bob: %w", err)
		}

		if bobResult.ModifiedCount == 0 {
			return nil, fmt.Errorf("bob account not found or not modified")
		}

		return "Transfer successful", nil
	}, txnOpts)

	if err != nil {
		log.Fatalf("❌ Transaction failed: %v", err)
	}

	fmt.Printf("✅ Transaction result: %v\n", result)

	fmt.Println("📊 Final account balances:")
	printAccounts(ctx, collection)

	// Test transaction rollback
	fmt.Println("\n🔙 Testing transaction rollback...")
	testTransactionRollback(ctx, client, collection)
}

func testTransactionRollback(ctx context.Context, client *mongo.Client, collection *mongo.Collection) {
	session, err := client.StartSession()
	if err != nil {
		log.Fatalf("❌ Failed to start rollback session: %v", err)
	}
	defer session.EndSession(ctx)

	txnOpts := options.Transaction().
		SetReadConcern(readconcern.Majority()).
		SetWriteConcern(writeconcern.Majority())

	_, err = session.WithTransaction(ctx, func(sc context.Context) (interface{}, error) {
		fmt.Println("🔄 Attempting invalid transaction (insufficient funds)...")

		// Try to deduct $2000 from Alice (she only has $800)
		aliceDoc := collection.FindOne(sc, map[string]interface{}{"_id": "alice"})
		var alice map[string]interface{}
		if err := aliceDoc.Decode(&alice); err != nil {
			return nil, fmt.Errorf("failed to find Alice: %w", err)
		}

		balance, ok := alice["balance"].(int32)
		if !ok {
			// Try int64
			if balance64, ok := alice["balance"].(int64); ok {
				balance = int32(balance64)
			} else {
				return nil, fmt.Errorf("balance is not a number")
			}
		}

		if balance < 2000 {
			return nil, fmt.Errorf("insufficient funds: Alice has $%d but needs $2000", balance)
		}

		// This should never execute because Alice doesn't have enough money
		_, err := collection.UpdateOne(
			sc,
			map[string]interface{}{"_id": "alice"},
			map[string]interface{}{"$inc": map[string]interface{}{"balance": -2000}},
		)
		return "This should not succeed", err
	}, txnOpts)

	if err != nil {
		fmt.Printf("✅ Transaction correctly rolled back: %v\n", err)
	} else {
		log.Fatal("❌ Transaction should have failed but didn't!")
	}

	fmt.Println("📊 Account balances after rollback (should be unchanged):")
	printAccounts(ctx, collection)
}

func printAccounts(ctx context.Context, collection *mongo.Collection) {
	cursor, err := collection.Find(ctx, map[string]interface{}{})
	if err != nil {
		log.Printf("❌ Failed to find accounts: %v", err)
		return
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var account map[string]interface{}
		if err := cursor.Decode(&account); err != nil {
			log.Printf("❌ Failed to decode account: %v", err)
			continue
		}
		fmt.Printf("   %s (%s): $%v\n", account["_id"], account["name"], account["balance"])
	}
}