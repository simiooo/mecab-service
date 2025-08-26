package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// MeCabClient for the microservice
type MeCabClient struct {
	BaseURL    string
	HTTPClient *http.Client
}

// NewMeCabClient creates a new client instance
func NewMeCabClient(baseURL string) *MeCabClient {
	return &MeCabClient{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// AnalyzeText performs morphological analysis
func (c *MeCabClient) AnalyzeText(text string) (map[string]interface{}, error) {
	return c.doRequest("/analyze", map[string]interface{}{"text": text})
}

// AnalyzeWakati performs word segmentation
func (c *MeCabClient) AnalyzeWakati(text string) (map[string]interface{}, error) {
	return c.doRequest("/analyze/wakati", map[string]interface{}{"text": text})
}

// AnalyzeYomi gets reading pronunciation
func (c *MeCabClient) AnalyzeYomi(text string) (map[string]interface{}, error) {
	return c.doRequest("/analyze/yomi", map[string]interface{}{"text": text})
}

// AnalyzeNBest gets N-best parsing results
func (c *MeCabClient) AnalyzeNBest(text string, n int) (map[string]interface{}, error) {
	return c.doRequest("/analyze/nbest", map[string]interface{}{"text": text, "n_best": n})
}

// HealthCheck checks service health
func (c *MeCabClient) HealthCheck() (map[string]interface{}, error) {
	resp, err := c.HTTPClient.Get(c.BaseURL + "/health")
	if err != nil {
		return nil, fmt.Errorf("health check failed: %w", err)
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

// doRequest performs HTTP request
func (c *MeCabClient) doRequest(endpoint string, data interface{}) (map[string]interface{}, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.HTTPClient.Post(c.BaseURL+endpoint, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("request failed with status %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

func main() {
	client := NewMeCabClient("http://localhost:8081")

	fmt.Println("Testing MeCab Microservice Client")
	fmt.Println("=================================")

	// Health check
	fmt.Println("\n1. Health Check:")
	health, err := client.HealthCheck()
	if err != nil {
		log.Fatalf("Health check failed: %v", err)
	}
	fmt.Printf("   Status: %s\n", health["status"])
	fmt.Printf("   Version: %s\n", health["version"])

	// Test text
	testText := "日本語の文章を形態素解析します"

	// Analyze text
	fmt.Println("\n2. Morphological Analysis:")
	result, err := client.AnalyzeText(testText)
	if err != nil {
		log.Fatalf("Analysis failed: %v", err)
	}
	fmt.Printf("   Original: %s\n", result["original_text"])
	fmt.Printf("   Tokens: %d\n", len(result["results"].([]interface{})))

	// Word segmentation
	fmt.Println("\n3. Word Segmentation (Wakati):")
	wakati, err := client.AnalyzeWakati(testText)
	if err != nil {
		log.Fatalf("Wakati failed: %v", err)
	}
	fmt.Printf("   Result: %s\n", wakati["wakati"])

	// Reading pronunciation
	fmt.Println("\n4. Reading Pronunciation (Yomi):")
	yomi, err := client.AnalyzeYomi(testText)
	if err != nil {
		log.Fatalf("Yomi failed: %v", err)
	}
	fmt.Printf("   Result: %s\n", yomi["yomi"])

	// N-best analysis
	fmt.Println("\n5. N-Best Analysis:")
	nbestText := "今日もしないとね"
	nbest, err := client.AnalyzeNBest(nbestText, 2)
	if err != nil {
		log.Fatalf("N-best failed: %v", err)
	}
	fmt.Printf("   Original: %s\n", nbest["original_text"])
	fmt.Printf("   N-Best: %d\n", nbest["n_best"])
	fmt.Printf("   Results: %d alternatives\n", len(nbest["results"].([]interface{})))

	fmt.Println("\n✅ All tests completed successfully!")
	fmt.Println("\nUsage examples:")
	fmt.Println("  - Basic analysis: POST /analyze")
	fmt.Println("  - Word segmentation: POST /analyze/wakati")
	fmt.Println("  - Reading pronunciation: POST /analyze/yomi")
	fmt.Println("  - N-best results: POST /analyze/nbest")
	fmt.Println("  - Health check: GET /health")
}
