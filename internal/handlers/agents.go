package handlers

import (
	"crypto/tls"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"context"
	"risk/internal/db"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
)

func FetchAgents(c *gin.Context) {
	fetchAgentURL := os.Getenv("AGENT_API") + "/agentsAll"

	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(fetchAgentURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch agents", "details": err.Error()})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.JSON(resp.StatusCode, gin.H{"error": "Non-200 response from agent service"})
		return
	}

	var responseData map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&responseData); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse JSON from response", "details": err.Error()})
		return
	}

	agentsRaw, ok := responseData["agents"]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No 'agents' key in response"})
		return
	}

	agentsSlice, ok := agentsRaw.([]interface{})
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "'agents' is not an array"})
		return
	}

	t := time.Now()
	collection := db.MongoClient.Database("riskDB").Collection("agents")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	upserted := []string{}
	for _, agentRaw := range agentsSlice {
		agent, ok := agentRaw.(map[string]interface{})
		if !ok {
			continue // skip invalid agent
		}
		name, ok := agent["name"].(string)
		if !ok || name == "" {
			continue // skip agents without valid name
		}
		// Remove createdAt/updatedAt to avoid overwriting
		delete(agent, "createdAt")
		delete(agent, "updatedAt")

		filter := bson.M{"name": name}
		var existing bson.M
		err := collection.FindOne(ctx, filter).Decode(&existing)
		if err != nil { // Not found, insert new
			agent["createdAt"] = t
			agent["updatedAt"] = t
			_, err := collection.InsertOne(ctx, agent)
			if err == nil {
				upserted = append(upserted, name)
			}
			continue
		}
		// Found, update only provided fields, keep others as is
		updateFields := bson.M{}
		for k, v := range agent {
			updateFields[k] = v
		}
		updateFields["updatedAt"] = t
		update := bson.M{"$set": updateFields}
		_, err = collection.UpdateOne(ctx, filter, update)
		if err == nil {
			upserted = append(upserted, name)
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "Agents upserted successfully", "upserted_agents": upserted})
}

// GetAgents fetches all agents from the MongoDB collection and returns them as JSON
func GetAgents(c *gin.Context) {
	collection := db.MongoClient.Database("riskDB").Collection("agents")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch agents from MongoDB", "details": err.Error()})
		return
	}
	defer cursor.Close(ctx)

	agents := make([]bson.M, 0)
	for cursor.Next(ctx) {
		var agent bson.M
		if err := cursor.Decode(&agent); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode agent", "details": err.Error()})
			return
		}
		agents = append(agents, agent)
	}
	if err := cursor.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Cursor error", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"agents": agents})
}
