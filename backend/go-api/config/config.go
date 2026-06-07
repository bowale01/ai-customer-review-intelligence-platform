// Package config provides application configuration loaded from environment variables.
package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds all application settings.
type Config struct {
	// AWS
	AWSRegion string

	// Amazon Bedrock
	BedrockModelID          string
	BedrockEmbeddingModelID string

	// Amazon SageMaker
	SageMakerEndpointSentiment      string
	SageMakerEndpointClassification string

	// Amazon Comprehend
	ComprehendEndpointARN string

	// DynamoDB
	DynamoDBTableReviews   string
	DynamoDBTableAnalytics string

	// S3
	S3BucketRaw    string
	S3BucketModels string

	// Application
	AppName    string
	AppVersion string
	Port       string
	Debug      bool

	// ML Pipeline
	RetrainingThresholdF1 float64
	BatchSize             int
}

// Load reads configuration from environment variables (with .env fallback).
func Load() *Config {
	_ = godotenv.Load() // ignore error if .env doesn't exist

	return &Config{
		AWSRegion: getEnv("AWS_REGION", "us-east-1"),

		BedrockModelID:          getEnv("BEDROCK_MODEL_ID", "anthropic.claude-3-sonnet-20240229-v1:0"),
		BedrockEmbeddingModelID: getEnv("BEDROCK_EMBEDDING_MODEL_ID", "amazon.titan-embed-text-v2:0"),

		SageMakerEndpointSentiment:      getEnv("SAGEMAKER_ENDPOINT_SENTIMENT", "review-sentiment-endpoint"),
		SageMakerEndpointClassification: getEnv("SAGEMAKER_ENDPOINT_CLASSIFICATION", "review-classification-endpoint"),

		ComprehendEndpointARN: getEnv("COMPREHEND_ENDPOINT_ARN", ""),

		DynamoDBTableReviews:   getEnv("DYNAMODB_TABLE_REVIEWS", "customer-reviews"),
		DynamoDBTableAnalytics: getEnv("DYNAMODB_TABLE_ANALYTICS", "review-analytics"),

		S3BucketRaw:    getEnv("S3_BUCKET_RAW", "review-platform-raw-data"),
		S3BucketModels: getEnv("S3_BUCKET_MODELS", "review-platform-models"),

		AppName:    "AI Customer Review Intelligence Platform",
		AppVersion: "1.0.0",
		Port:       getEnv("PORT", "8080"),
		Debug:      getEnv("DEBUG", "false") == "true",

		RetrainingThresholdF1: getEnvFloat("RETRAINING_THRESHOLD_F1", 0.85),
		BatchSize:             getEnvInt("BATCH_SIZE", 100),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getEnvFloat(key string, fallback float64) float64 {
	if val := os.Getenv(key); val != "" {
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f
		}
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return fallback
}
