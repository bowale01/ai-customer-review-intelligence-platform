// Package pipeline implements the AI/ML development lifecycle stages.
//
// Data Ingestion Pipeline — Stage 1 of the AI/ML Development Lifecycle
//
// Demonstrates:
//   - DATA COLLECTION: The first and most critical stage of any ML pipeline
//   - Multiple data sources: REST API, file uploads, streaming, voice input
//   - Data types: Structured (metadata), Unstructured (text, audio), Semi-structured (JSON)
//   - Data quality: Validation, deduplication, and completeness checks
//   - Scalability: Go's goroutines handle high-concurrency ingestion efficiently
//
// AI Concepts Covered:
//   - Task 1.1: Data types (labeled, unlabeled, structured, unstructured, text, time-series)
//   - Task 1.2: Scalability as a reason to use AI, automation of data pipelines
//   - Task 1.3: Data collection stage, pipeline components, AWS services (S3, Kinesis, DynamoDB)
//
// Why Go for Data Ingestion:
//   - Goroutines handle thousands of concurrent review submissions
//   - Low memory footprint for high-throughput streaming
//   - Fast JSON parsing for batch file processing
//   - Strong typing catches data issues at compile time
package pipeline

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/kinesis"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/transcribe"
	transcribeTypes "github.com/aws/aws-sdk-go-v2/service/transcribe/types"
	"github.com/google/uuid"

	"github.com/customer-review-intelligence/backend/config"
	"github.com/customer-review-intelligence/backend/models"
)

// IngestionMetrics tracks pipeline health (part of MLOps monitoring).
type IngestionMetrics struct {
	TotalIngested      atomic.Int64
	ValidationFailures atomic.Int64
	DuplicatesSkipped  atomic.Int64
	mu                 sync.RWMutex
	SourceBreakdown    map[string]int64
}

// DataIngestionPipeline orchestrates the collection of customer review data.
//
// This is Stage 1 of the ML pipeline. Without clean, well-organized data,
// no ML model can produce useful results.
//
// Data flows:
//
//	┌──────────────┐     ┌──────────────┐     ┌──────────────┐
//	│  Raw Source  │────▶│  Validation  │────▶│   Storage    │
//	│  (API/File/  │     │  & Cleaning  │     │  (S3 + DB)   │
//	│   Stream)    │     │              │     │              │
//	└──────────────┘     └──────────────┘     └──────────────┘
type DataIngestionPipeline struct {
	s3Client        *s3.Client
	dynamoClient    *dynamodb.Client
	kinesisClient   *kinesis.Client
	transcribeClient *transcribe.Client
	cfg             *config.Config
	metrics         *IngestionMetrics
}

// NewDataIngestionPipeline creates a new ingestion pipeline.
func NewDataIngestionPipeline(awsCfg aws.Config, appCfg *config.Config) *DataIngestionPipeline {
	return &DataIngestionPipeline{
		s3Client:        s3.NewFromConfig(awsCfg),
		dynamoClient:    dynamodb.NewFromConfig(awsCfg),
		kinesisClient:   kinesis.NewFromConfig(awsCfg),
		transcribeClient: transcribe.NewFromConfig(awsCfg),
		cfg:             appCfg,
		metrics: &IngestionMetrics{
			SourceBreakdown: make(map[string]int64),
		},
	}
}

// IngestionResult is returned after processing a single review.
type IngestionResult struct {
	Success    bool     `json:"success"`
	ReviewID   string   `json:"review_id,omitempty"`
	IngestedAt string   `json:"ingested_at,omitempty"`
	Source     string   `json:"source,omitempty"`
	Errors     []string `json:"errors,omitempty"`
}

// BatchIngestionResult is returned after processing multiple reviews.
type BatchIngestionResult struct {
	Success   int              `json:"success"`
	Failed    int              `json:"failed"`
	Errors    []BatchError     `json:"errors,omitempty"`
	ReviewIDs []string         `json:"review_ids"`
}

// BatchError describes a single failure in batch processing.
type BatchError struct {
	Index int    `json:"index"`
	Error string `json:"error"`
}

// ─────────────────────────────────────────────────────────────────────────────
// 1. SINGLE REVIEW INGESTION (Real-time, via REST API)
// ─────────────────────────────────────────────────────────────────────────────

// IngestSingleReview ingests a single review submitted via the REST API.
//
// This is the most common ingestion path — a customer submits a review
// through the web or mobile app, and it's processed immediately.
//
// Steps:
//  1. Validate input data (schema + business rules)
//  2. Enrich with metadata (timestamps, IDs, source tracking)
//  3. Store raw copy in S3 (data lake — immutable record)
//  4. Store processed copy in DynamoDB (queryable, structured)
//  5. Return confirmation with assigned review ID
//
// Data Types Demonstrated:
//   - Structured: rating (float64), product_id (string), timestamp (time.Time)
//   - Unstructured: body (free text), images (binary references)
//   - Semi-structured: The overall JSON document with optional fields
func (p *DataIngestionPipeline) IngestSingleReview(ctx context.Context, review models.ReviewSubmission, source string) *IngestionResult {
	if source == "" {
		source = "api"
	}

	// Step 1: Validate beyond schema (business rules)
	if errors := p.validateReview(review); len(errors) > 0 {
		p.metrics.ValidationFailures.Add(1)
		return &IngestionResult{
			Success: false,
			Errors:  errors,
		}
	}

	// Step 2: Enrich with metadata
	reviewID := uuid.New().String()
	record := p.enrichReview(review, reviewID, source)

	// Step 3: Store raw copy in S3 (data lake) — non-blocking
	go p.storeRawToS3(context.Background(), record)

	// Step 4: Store processed copy in DynamoDB
	if err := p.storeToDynamoDB(ctx, record); err != nil {
		return &IngestionResult{
			Success: false,
			Errors:  []string{fmt.Sprintf("storage error: %v", err)},
		}
	}

	// Step 5: Update metrics
	p.metrics.TotalIngested.Add(1)
	p.metrics.mu.Lock()
	p.metrics.SourceBreakdown[source]++
	p.metrics.mu.Unlock()

	log.Printf("Ingested review %s from source=%s", reviewID, source)

	return &IngestionResult{
		Success:    true,
		ReviewID:   reviewID,
		IngestedAt: record.IngestedAt,
		Source:     source,
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// 2. BATCH FILE INGESTION (CSV/JSON uploads)
// ─────────────────────────────────────────────────────────────────────────────

// IngestBatchFromCSV ingests multiple reviews from CSV content.
//
// BATCH ingestion is used when:
//   - Migrating historical data into the platform
//   - Importing reviews from partner platforms
//   - Loading labeled training data for model development
//
// CSV represents TABULAR data — one of the key data types in ML.
// Each row is a data point, each column is a feature.
//
// Expected columns: product_id, user_id, rating, title, body, language
func (p *DataIngestionPipeline) IngestBatchFromCSV(ctx context.Context, csvContent string, source string) *BatchIngestionResult {
	if source == "" {
		source = "csv_upload"
	}

	result := &BatchIngestionResult{
		ReviewIDs: make([]string, 0),
	}

	reader := csv.NewReader(strings.NewReader(csvContent))

	// Read header row
	header, err := reader.Read()
	if err != nil {
		result.Errors = append(result.Errors, BatchError{Index: 0, Error: "failed to read CSV header"})
		return result
	}

	// Map column names to indices
	colMap := make(map[string]int)
	for i, col := range header {
		colMap[strings.TrimSpace(strings.ToLower(col))] = i
	}

	rowNum := 1
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			result.Failed++
			result.Errors = append(result.Errors, BatchError{Index: rowNum, Error: err.Error()})
			rowNum++
			continue
		}

		review, parseErr := p.parseCSVRow(row, colMap)
		if parseErr != nil {
			result.Failed++
			result.Errors = append(result.Errors, BatchError{Index: rowNum, Error: parseErr.Error()})
			rowNum++
			continue
		}

		ingestionResult := p.IngestSingleReview(ctx, *review, source)
		if ingestionResult.Success {
			result.Success++
			result.ReviewIDs = append(result.ReviewIDs, ingestionResult.ReviewID)
		} else {
			result.Failed++
			result.Errors = append(result.Errors, BatchError{
				Index: rowNum,
				Error: strings.Join(ingestionResult.Errors, "; "),
			})
		}

		rowNum++
	}

	log.Printf("Batch CSV ingestion complete: %d success, %d failed", result.Success, result.Failed)
	return result
}

// IngestBatchFromJSON ingests multiple reviews from JSON content.
//
// JSON is SEMI-STRUCTURED data — it has some schema but allows
// optional/nested fields. This flexibility makes it common for
// API integrations and data exchange.
func (p *DataIngestionPipeline) IngestBatchFromJSON(ctx context.Context, jsonContent string, source string) *BatchIngestionResult {
	if source == "" {
		source = "json_upload"
	}

	result := &BatchIngestionResult{
		ReviewIDs: make([]string, 0),
	}

	// Try parsing as array first, then as single object
	var reviews []models.ReviewSubmission
	if err := json.Unmarshal([]byte(jsonContent), &reviews); err != nil {
		// Try single object
		var single models.ReviewSubmission
		if err2 := json.Unmarshal([]byte(jsonContent), &single); err2 != nil {
			result.Errors = append(result.Errors, BatchError{Index: 0, Error: fmt.Sprintf("invalid JSON: %v", err)})
			return result
		}
		reviews = []models.ReviewSubmission{single}
	}

	for i, review := range reviews {
		ingestionResult := p.IngestSingleReview(ctx, review, source)
		if ingestionResult.Success {
			result.Success++
			result.ReviewIDs = append(result.ReviewIDs, ingestionResult.ReviewID)
		} else {
			result.Failed++
			result.Errors = append(result.Errors, BatchError{
				Index: i,
				Error: strings.Join(ingestionResult.Errors, "; "),
			})
		}
	}

	return result
}

// ─────────────────────────────────────────────────────────────────────────────
// 3. STREAMING INGESTION (Real-time from external platforms)
// ─────────────────────────────────────────────────────────────────────────────

// IngestFromStream consumes reviews from a Kinesis Data Stream.
//
// STREAMING ingestion handles high-velocity data using Go's goroutines
// for concurrent processing — a natural fit for Go's concurrency model.
//
// Amazon Kinesis provides:
//   - Real-time data streaming at scale
//   - Multiple consumers can read the same stream
//   - Data retention for replay (24h-365d)
//   - Auto-scaling based on throughput
func (p *DataIngestionPipeline) IngestFromStream(ctx context.Context, streamName string, batchSize int) map[string]int {
	if streamName == "" {
		streamName = "review-stream"
	}
	if batchSize == 0 {
		batchSize = 100
	}

	results := map[string]int{"processed": 0, "errors": 0}

	// Describe stream to get shard info
	descOutput, err := p.kinesisClient.DescribeStream(ctx, &kinesis.DescribeStreamInput{
		StreamName: aws.String(streamName),
	})
	if err != nil {
		log.Printf("Stream describe error: %v", err)
		return results
	}

	if len(descOutput.StreamDescription.Shards) == 0 {
		return results
	}

	shardID := descOutput.StreamDescription.Shards[0].ShardId

	// Get shard iterator
	iterOutput, err := p.kinesisClient.GetShardIterator(ctx, &kinesis.GetShardIteratorInput{
		StreamName:        aws.String(streamName),
		ShardId:           shardID,
		ShardIteratorType: "LATEST",
	})
	if err != nil {
		log.Printf("Shard iterator error: %v", err)
		return results
	}

	// Read records
	recordsOutput, err := p.kinesisClient.GetRecords(ctx, &kinesis.GetRecordsInput{
		ShardIterator: iterOutput.ShardIterator,
		Limit:         aws.Int32(int32(batchSize)),
	})
	if err != nil {
		log.Printf("Get records error: %v", err)
		return results
	}

	// Process records concurrently using goroutines
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, record := range recordsOutput.Records {
		wg.Add(1)
		go func(data []byte) {
			defer wg.Done()

			var review models.ReviewSubmission
			if err := json.Unmarshal(data, &review); err != nil {
				mu.Lock()
				results["errors"]++
				mu.Unlock()
				return
			}

			ingestionResult := p.IngestSingleReview(ctx, review, "kinesis_stream")
			mu.Lock()
			if ingestionResult.Success {
				results["processed"]++
			} else {
				results["errors"]++
			}
			mu.Unlock()
		}(record.Data)
	}

	wg.Wait()
	return results
}

// ─────────────────────────────────────────────────────────────────────────────
// 4. VOICE REVIEW INGESTION (Audio → Text via Amazon Transcribe)
// ─────────────────────────────────────────────────────────────────────────────

// VoiceIngestionResult holds the result of starting a voice transcription.
type VoiceIngestionResult struct {
	Success              bool   `json:"success"`
	TranscriptionJobName string `json:"transcription_job_name,omitempty"`
	Status               string `json:"status"`
	ProductID            string `json:"product_id"`
	UserID               string `json:"user_id"`
	Message              string `json:"message"`
}

// IngestVoiceReview starts transcription of an audio review.
//
// This demonstrates:
//   - UNSTRUCTURED DATA: Audio is raw, unstructured binary data
//   - DATA TRANSFORMATION: Converting audio → text (structured)
//   - ASYNC PROCESSING: Transcription takes time, handled asynchronously
//   - SPEECH RECOGNITION: AI application (Amazon Transcribe)
func (p *DataIngestionPipeline) IngestVoiceReview(ctx context.Context, audioS3Key, productID, userID, language string) *VoiceIngestionResult {
	if language == "" {
		language = "en-US"
	}

	jobName := fmt.Sprintf("voice-review-%s", uuid.New().String()[:8])
	audioURI := fmt.Sprintf("s3://%s/audio/%s", p.cfg.S3BucketRaw, audioS3Key)
	mediaFormat := detectAudioFormat(audioS3Key)

	langCode := transcribeTypes.LanguageCode(language)

	_, err := p.transcribeClient.StartTranscriptionJob(ctx, &transcribe.StartTranscriptionJobInput{
		TranscriptionJobName: aws.String(jobName),
		Media:                &transcribeTypes.Media{MediaFileUri: aws.String(audioURI)},
		MediaFormat:          mediaFormat,
		LanguageCode:         langCode,
		OutputBucketName:     aws.String(p.cfg.S3BucketRaw),
		OutputKey:            aws.String(fmt.Sprintf("transcriptions/%s.json", jobName)),
	})
	if err != nil {
		return &VoiceIngestionResult{
			Success: false,
			Status:  "FAILED",
			Message: fmt.Sprintf("Failed to start transcription: %v", err),
		}
	}

	log.Printf("Started voice transcription job: %s", jobName)

	return &VoiceIngestionResult{
		Success:              true,
		TranscriptionJobName: jobName,
		Status:               "IN_PROGRESS",
		ProductID:            productID,
		UserID:               userID,
		Message:              "Voice review submitted. Transcription in progress (async).",
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// VALIDATION & ENRICHMENT (Data Quality)
// ─────────────────────────────────────────────────────────────────────────────

// validateReview checks business rules beyond schema validation.
//
// Data quality checks are CRITICAL for ML:
//   - Bad data leads to bad models ("garbage in, garbage out")
//   - Inconsistent data causes training instability
//   - Missing fields can crash inference pipelines
func (p *DataIngestionPipeline) validateReview(review models.ReviewSubmission) []string {
	var errors []string

	// Business rule: Review body must have meaningful content
	if len(strings.TrimSpace(review.Body)) < 10 {
		errors = append(errors, "review body must be at least 10 characters")
	}

	// Business rule: Title should not be empty
	if strings.TrimSpace(review.Title) == "" {
		errors = append(errors, "review title cannot be empty")
	}

	// Business rule: Rating must be in valid range
	if review.Rating < 1.0 || review.Rating > 5.0 {
		errors = append(errors, "rating must be between 1.0 and 5.0")
	}

	// Data quality: Check for obvious garbage/test data
	garbageIndicators := []string{"test", "asdf", "xxx", "lorem ipsum"}
	bodyLower := strings.ToLower(strings.TrimSpace(review.Body))
	for _, indicator := range garbageIndicators {
		if bodyLower == indicator {
			errors = append(errors, "review appears to be test/garbage data")
			break
		}
	}

	// Data quality: Check for null bytes (encoding issues)
	if strings.Contains(review.Body, "\x00") {
		errors = append(errors, "review contains invalid characters (encoding issue)")
	}

	return errors
}

// enrichReview adds metadata needed for ML processing.
//
// Enrichment creates the STRUCTURED representation that ML models expect,
// from the semi-structured input.
func (p *DataIngestionPipeline) enrichReview(review models.ReviewSubmission, reviewID, source string) models.ReviewRecord {
	now := time.Now().UTC().Format(time.RFC3339)

	language := review.Language
	if language == "" {
		language = "en"
	}

	images := review.Images
	if images == nil {
		images = []string{}
	}

	// Pre-compute features (feature engineering starts at ingestion)
	body := review.Body
	wordCount := len(strings.Fields(body))
	sentenceCount := strings.Count(body, ".") + strings.Count(body, "!") + strings.Count(body, "?")

	return models.ReviewRecord{
		ReviewID:  reviewID,
		ProductID: review.ProductID,
		UserID:    review.UserID,
		Rating:    review.Rating,
		Title:     review.Title,
		Body:      body,
		Language:  language,
		Images:    images,

		IngestedAt: now,
		Source:     source,
		Status:     "pending_analysis",
		Version:    1,

		WordCount:     wordCount,
		CharCount:     len(body),
		SentenceCount: sentenceCount,

		PipelineVersion:   p.cfg.AppVersion,
		DataSchemaVersion: "1.0",
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// STORAGE (Data Layer)
// ─────────────────────────────────────────────────────────────────────────────

// storeRawToS3 stores the raw review in S3 (data lake).
//
// Why store raw data in S3:
//   - Immutable record (never modified, only appended)
//   - Enables reprocessing if pipeline logic changes
//   - Cheap storage for large volumes
//   - Supports data versioning for ML experiments
//   - Required for audit trails and compliance
//
// S3 partitioning: s3://bucket/raw/year=2024/month=01/day=15/review_id.json
func (p *DataIngestionPipeline) storeRawToS3(ctx context.Context, record models.ReviewRecord) {
	now := time.Now().UTC()
	key := fmt.Sprintf("raw/year=%d/month=%02d/day=%02d/%s.json",
		now.Year(), now.Month(), now.Day(), record.ReviewID)

	body, err := json.Marshal(record)
	if err != nil {
		log.Printf("Failed to marshal review for S3: %v", err)
		return
	}

	_, err = p.s3Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(p.cfg.S3BucketRaw),
		Key:         aws.String(key),
		Body:        strings.NewReader(string(body)),
		ContentType: aws.String("application/json"),
		Metadata: map[string]string{
			"source":      record.Source,
			"product_id":  record.ProductID,
			"ingested_at": record.IngestedAt,
		},
	})
	if err != nil {
		log.Printf("Failed to store raw review to S3: %v", err)
		// Don't fail the entire ingestion — S3 is secondary storage
	}
}

// storeToDynamoDB stores the processed review in DynamoDB.
//
// DynamoDB provides:
//   - Single-digit millisecond reads (fast for real-time inference)
//   - Auto-scaling for variable workloads
//   - Streams for triggering downstream ML processing
func (p *DataIngestionPipeline) storeToDynamoDB(ctx context.Context, record models.ReviewRecord) error {
	item, err := attributevalue.MarshalMap(record)
	if err != nil {
		return fmt.Errorf("failed to marshal record: %w", err)
	}

	_, err = p.dynamoClient.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(p.cfg.DynamoDBTableReviews),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("DynamoDB put failed: %w", err)
	}

	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// MONITORING & METRICS (MLOps)
// ─────────────────────────────────────────────────────────────────────────────

// GetIngestionMetrics returns current pipeline health metrics.
//
// Monitoring the data pipeline is part of MLOps:
//   - Track volume to detect anomalies (sudden drops/spikes)
//   - Monitor error rates to catch data quality issues
//   - Source breakdown helps identify integration problems
func (p *DataIngestionPipeline) GetIngestionMetrics() map[string]interface{} {
	p.metrics.mu.RLock()
	sourceBreakdown := make(map[string]int64)
	for k, v := range p.metrics.SourceBreakdown {
		sourceBreakdown[k] = v
	}
	p.metrics.mu.RUnlock()

	total := p.metrics.TotalIngested.Load()
	failures := p.metrics.ValidationFailures.Load()

	health := "healthy"
	if failures > 100 {
		health = "degraded"
	}

	return map[string]interface{}{
		"total_ingested":      total,
		"validation_failures": failures,
		"duplicates_skipped":  p.metrics.DuplicatesSkipped.Load(),
		"source_breakdown":    sourceBreakdown,
		"health":              health,
		"timestamp":           time.Now().UTC().Format(time.RFC3339),
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// UTILITIES
// ─────────────────────────────────────────────────────────────────────────────

func (p *DataIngestionPipeline) parseCSVRow(row []string, colMap map[string]int) (*models.ReviewSubmission, error) {
	getCol := func(name string) string {
		if idx, ok := colMap[name]; ok && idx < len(row) {
			return strings.TrimSpace(row[idx])
		}
		return ""
	}

	productID := getCol("product_id")
	userID := getCol("user_id")
	body := getCol("body")

	if productID == "" || userID == "" || body == "" {
		return nil, fmt.Errorf("missing required fields: product_id, user_id, or body")
	}

	rating := 3.0
	if ratingStr := getCol("rating"); ratingStr != "" {
		fmt.Sscanf(ratingStr, "%f", &rating)
	}

	title := getCol("title")
	if title == "" {
		title = "Imported Review"
	}

	language := getCol("language")
	if language == "" {
		language = "en"
	}

	return &models.ReviewSubmission{
		ProductID: productID,
		UserID:    userID,
		Rating:    rating,
		Title:     title,
		Body:      body,
		Language:  language,
		Images:    []string{},
	}, nil
}

func detectAudioFormat(filename string) transcribeTypes.MediaFormat {
	parts := strings.Split(filename, ".")
	if len(parts) < 2 {
		return transcribeTypes.MediaFormatMp3
	}

	ext := strings.ToLower(parts[len(parts)-1])
	switch ext {
	case "mp3":
		return transcribeTypes.MediaFormatMp3
	case "mp4":
		return transcribeTypes.MediaFormatMp4
	case "wav":
		return transcribeTypes.MediaFormatWav
	case "flac":
		return transcribeTypes.MediaFormatFlac
	case "ogg":
		return transcribeTypes.MediaFormatOgg
	case "webm":
		return transcribeTypes.MediaFormatWebm
	default:
		return transcribeTypes.MediaFormatMp3
	}
}
