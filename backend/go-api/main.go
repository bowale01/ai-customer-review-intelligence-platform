// AI Customer Review Intelligence Platform — Go API Server
//
// This is the main entry point for the production API service.
// Built in Go for high performance, low memory, and excellent concurrency.
//
// Architecture:
//   Go API (this) → AWS Managed AI Services (Comprehend, Bedrock, Translate, etc.)
//   Go API (this) → SageMaker Endpoints (custom ML models trained in Python)
//   Go API (this) → DynamoDB + S3 (data storage)
//
// The ML training pipeline remains in Python (see ../pipeline/) because:
//   - scikit-learn, pandas, numpy are Python-only
//   - SageMaker training SDK is Python-first
//   - Jupyter notebooks for experimentation are Python
//
// But the production serving layer is Go because:
//   - Lower latency for API responses
//   - Better concurrency (goroutines vs async/await)
//   - Smaller container images (single binary)
//   - Lower memory footprint at scale
package main

import (
	"context"
	"fmt"
	"log"

	awsConfig "github.com/aws/aws-sdk-go-v2/config"

	"github.com/customer-review-intelligence/backend/api"
	"github.com/customer-review-intelligence/backend/config"
	"github.com/customer-review-intelligence/backend/pipeline"
	"github.com/customer-review-intelligence/backend/services"
)

func main() {
	// Load application configuration
	cfg := config.Load()

	log.Printf("Starting %s v%s", cfg.AppName, cfg.AppVersion)
	log.Printf("Region: %s | Debug: %v", cfg.AWSRegion, cfg.Debug)

	// Initialize AWS SDK configuration
	awsCfg, err := awsConfig.LoadDefaultConfig(context.Background(),
		awsConfig.WithRegion(cfg.AWSRegion),
	)
	if err != nil {
		log.Fatalf("Failed to load AWS config: %v", err)
	}

	// Initialize services (each wraps an AWS AI/ML service)
	sentimentSvc := services.NewSentimentService(awsCfg)
	summarizationSvc := services.NewSummarizationService(awsCfg, cfg)
	translationSvc := services.NewTranslationService(awsCfg)

	// Initialize data ingestion pipeline
	ingestionPipeline := pipeline.NewDataIngestionPipeline(awsCfg, cfg)

	// Create API server with all dependencies
	server := api.NewServer(
		cfg,
		ingestionPipeline,
		sentimentSvc,
		summarizationSvc,
		translationSvc,
	)

	// Setup routes and start server
	router := server.SetupRouter()

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("Server listening on %s", addr)

	if err := router.Run(addr); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
