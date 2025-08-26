package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
	"gopkg.in/natefinch/lumberjack.v2"
)

// Morph represents a single morphological analysis result
type Morph struct {
	Surface       string `json:"surface"`
	Pos           string `json:"pos"`
	PosDetail1    string `json:"pos_detail_1"`
	PosDetail2    string `json:"pos_detail_2"`
	PosDetail3    string `json:"pos_detail_3"`
	Conjugation   string `json:"conjugation"`
	ConjForm      string `json:"conj_form"`
	BaseForm      string `json:"base_form"`
	Reading       string `json:"reading"`
	Pronunciation string `json:"pronunciation"`
}

// AnalysisRequest represents the request for morphological analysis
type AnalysisRequest struct {
	Text   string `json:"text" validate:"required"`
	Format string `json:"format,omitempty"` // "default", "wakati", "yomi", "chasen"
	NBest  int    `json:"n_best,omitempty"` // number of best results to return
}

// AnalysisResponse represents the response from morphological analysis
type AnalysisResponse struct {
	OriginalText string  `json:"original_text"`
	Results      []Morph `json:"results"`
	Formatted    string  `json:"formatted,omitempty"` // for wakati/yomi format
}

// HealthResponse represents health check response
type HealthResponse struct {
	Status    string `json:"status"`
	Version   string `json:"version"`
	Timestamp string `json:"timestamp"`
}

// BatchRequest represents batch processing request
type BatchRequest struct {
	Texts []string `json:"texts" validate:"required,min=1"`
}

// BatchResponse represents batch processing response
type BatchResponse struct {
	Results []AnalysisResponse `json:"results"`
}

var (
	mecabMutex sync.Mutex
	logger     *zap.Logger
)

func main() {
	// Initialize logger
	initLogger()
	defer logger.Sync()

	// Check if mecab is available
	if !isMeCabAvailable() {
		logger.Fatal("MeCab is not available. Please install MeCab first.")
	}

	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Health check endpoint
	e.GET("/health", healthCheck)

	// Morphological analysis endpoints
	e.POST("/analyze", analyzeText)
	e.POST("/analyze/wakati", analyzeWakati)
	e.POST("/analyze/yomi", analyzeYomi)
	e.POST("/analyze/chasen", analyzeChasen)
	e.POST("/analyze/nbest", analyzeNBest)

	// Batch processing endpoint
	e.POST("/analyze/batch", analyzeBatch)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	logger.Info("MeCab microservice starting", zap.String("port", port))
	if err := e.Start(":" + port); err != nil {
		logger.Fatal("Failed to start server", zap.Error(err))
	}
}

func initLogger() {
	// Configure lumberjack for log rotation
	lumberjackLogger := &lumberjack.Logger{
		Filename:   "logs/mecab-service.log",
		MaxSize:    100, // megabytes
		MaxBackups: 3,
		MaxAge:     28, // days
		Compress:   true,
	}

	// Create zap logger configuration
	config := zap.NewProductionConfig()
	config.OutputPaths = []string{lumberjackLogger.Filename, "stdout"}
	config.ErrorOutputPaths = []string{lumberjackLogger.Filename, "stderr"}

	var err error
	logger, err = config.Build()
	if err != nil {
		log.Fatal("Failed to initialize logger:", err)
	}
}

func isMeCabAvailable() bool {
	cmd := exec.Command("mecab", "--version")
	if err := cmd.Run(); err != nil {
		logger.Error("MeCab not available", zap.Error(err))
		return false
	}
	return true
}

func healthCheck(c echo.Context) error {
	// Get MeCab version
	cmd := exec.Command("mecab", "--version")
	output, err := cmd.Output()
	version := "unknown"
	if err == nil {
		version = strings.TrimSpace(string(output))
	}

	return c.JSON(http.StatusOK, HealthResponse{
		Status:    "healthy",
		Version:   version,
		Timestamp: time.Now().Format(time.RFC3339),
	})
}

func analyzeText(c echo.Context) error {
	var req AnalysisRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request format"})
	}

	if req.Text == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Text is required"})
	}

	mecabMutex.Lock()
	defer mecabMutex.Unlock()

	cmd := exec.Command("mecab")
	cmd.Stdin = strings.NewReader(req.Text)
	output, err := cmd.Output()
	if err != nil {
		logger.Error("MeCab execution failed", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "MeCab execution failed"})
	}

	results := parseMeCabOutput(string(output))

	response := AnalysisResponse{
		OriginalText: req.Text,
		Results:      results,
	}

	return c.JSON(http.StatusOK, response)
}

func analyzeWakati(c echo.Context) error {
	var req AnalysisRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request format"})
	}

	if req.Text == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Text is required"})
	}

	mecabMutex.Lock()
	defer mecabMutex.Unlock()

	cmd := exec.Command("mecab", "-O", "wakati")
	cmd.Stdin = strings.NewReader(req.Text)
	output, err := cmd.Output()
	if err != nil {
		logger.Error("MeCab wakati execution failed", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "MeCab execution failed"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"original_text": req.Text,
		"wakati":        strings.TrimSpace(string(output)),
	})
}

func analyzeYomi(c echo.Context) error {
	var req AnalysisRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request format"})
	}

	if req.Text == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Text is required"})
	}

	mecabMutex.Lock()
	defer mecabMutex.Unlock()

	cmd := exec.Command("mecab", "-O", "yomi")
	cmd.Stdin = strings.NewReader(req.Text)
	output, err := cmd.Output()
	if err != nil {
		logger.Error("MeCab yomi execution failed", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "MeCab execution failed"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"original_text": req.Text,
		"yomi":          strings.TrimSpace(string(output)),
	})
}

func analyzeChasen(c echo.Context) error {
	var req AnalysisRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request format"})
	}

	if req.Text == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Text is required"})
	}

	mecabMutex.Lock()
	defer mecabMutex.Unlock()

	cmd := exec.Command("mecab", "-O", "chasen")
	cmd.Stdin = strings.NewReader(req.Text)
	output, err := cmd.Output()
	if err != nil {
		logger.Error("MeCab chasen execution failed", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "MeCab execution failed"})
	}

	// Parse ChaSen format output
	results := parseChasenOutput(string(output))

	return c.JSON(http.StatusOK, map[string]interface{}{
		"original_text": req.Text,
		"results":       results,
		"raw_output":    string(output),
	})
}

func analyzeNBest(c echo.Context) error {
	var req AnalysisRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request format"})
	}

	if req.Text == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Text is required"})
	}

	if req.NBest <= 0 {
		req.NBest = 2
	}
	if req.NBest > 10 {
		req.NBest = 10
	}

	mecabMutex.Lock()
	defer mecabMutex.Unlock()

	cmd := exec.Command("mecab", fmt.Sprintf("-N%d", req.NBest))
	cmd.Stdin = strings.NewReader(req.Text)
	output, err := cmd.Output()
	if err != nil {
		logger.Error("MeCab N-best execution failed", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "MeCab execution failed"})
	}

	// Parse N-best output
	nbestResults := parseNBestOutput(string(output), req.NBest)

	return c.JSON(http.StatusOK, map[string]interface{}{
		"original_text": req.Text,
		"n_best":        req.NBest,
		"results":       nbestResults,
	})
}

func analyzeBatch(c echo.Context) error {
	var req BatchRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request format"})
	}

	if len(req.Texts) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Empty batch"})
	}

	var results []AnalysisResponse

	for _, text := range req.Texts {
		if text == "" {
			continue
		}

		mecabMutex.Lock()
		cmd := exec.Command("mecab")
		cmd.Stdin = strings.NewReader(text)
		output, err := cmd.Output()
		mecabMutex.Unlock()

		if err != nil {
			logger.Error("MeCab batch execution failed", zap.String("text", text), zap.Error(err))
			continue
		}

		morphResults := parseMeCabOutput(string(output))
		results = append(results, AnalysisResponse{
			OriginalText: text,
			Results:      morphResults,
		})
	}

	return c.JSON(http.StatusOK, BatchResponse{Results: results})
}

// parseMeCabOutput parses the standard MeCab output format
func parseMeCabOutput(output string) []Morph {
	var results []Morph
	lines := strings.Split(strings.TrimSpace(output), "\n")

	for _, line := range lines {
		if line == "EOS" || line == "" {
			continue
		}

		parts := strings.Split(line, "\t")
		if len(parts) < 2 {
			continue
		}

		features := strings.Split(parts[1], ",")
		morph := Morph{
			Surface: parts[0],
		}

		if len(features) > 0 {
			morph.Pos = features[0]
		}
		if len(features) > 1 {
			morph.PosDetail1 = features[1]
		}
		if len(features) > 2 {
			morph.PosDetail2 = features[2]
		}
		if len(features) > 3 {
			morph.PosDetail3 = features[3]
		}
		if len(features) > 4 {
			morph.Conjugation = features[4]
		}
		if len(features) > 5 {
			morph.ConjForm = features[5]
		}
		if len(features) > 6 {
			morph.BaseForm = features[6]
		}
		if len(features) > 7 {
			morph.Reading = features[7]
		}
		if len(features) > 8 {
			morph.Pronunciation = features[8]
		}

		results = append(results, morph)
	}

	return results
}

// parseChasenOutput parses ChaSen compatible format
func parseChasenOutput(output string) []Morph {
	// ChaSen format is similar but with different field order
	// Implementation would be similar to parseMeCabOutput with adjusted field mapping
	return parseMeCabOutput(output) // For simplicity, using same parser
}

// parseNBestOutput parses N-best output format
func parseNBestOutput(output string, nBest int) [][]Morph {
	var allResults [][]Morph
	blocks := strings.Split(strings.TrimSpace(output), "EOS\n")

	for _, block := range blocks {
		block = strings.TrimSpace(block)
		if block == "" {
			continue
		}
		results := parseMeCabOutput(block + "\nEOS")
		allResults = append(allResults, results)
	}

	return allResults
}
