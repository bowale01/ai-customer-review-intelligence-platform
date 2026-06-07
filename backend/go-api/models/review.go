// Package models defines data structures for the AI Customer Review Intelligence Platform.
//
// Demonstrates different data types used in AI/ML:
//   - Structured data (ratings, metadata) → Go struct fields with defined types
//   - Unstructured data (review text) → string fields with free-form content
//   - Time-series data (timestamps) → time.Time fields for trend analysis
//   - Labeled data (sentiment labels) → enum-like constants for supervised learning
package models

import "time"

// --- Enums (Labeled categories for supervised learning) ---

// SentimentLabel represents labeled categories for supervised learning classification.
type SentimentLabel string

const (
	SentimentPositive SentimentLabel = "positive"
	SentimentNegative SentimentLabel = "negative"
	SentimentNeutral  SentimentLabel = "neutral"
	SentimentMixed    SentimentLabel = "mixed"
)

// ReviewCategory represents classification categories.
type ReviewCategory string

const (
	CategoryProductQuality  ReviewCategory = "product_quality"
	CategoryShipping        ReviewCategory = "shipping"
	CategoryCustomerService ReviewCategory = "customer_service"
	CategoryPricing         ReviewCategory = "pricing"
	CategoryUsability       ReviewCategory = "usability"
	CategoryOther           ReviewCategory = "other"
)

// InferenceType represents different types of ML inferencing.
//
// Types demonstrated in this platform:
//   - RealTime: Immediate response (sentiment scoring on submission)
//   - Batch: Process many items at once (nightly re-analysis)
//   - Async: Submit and poll for results (summarization)
//   - Serverless: On-demand, scales to zero (classification)
type InferenceType string

const (
	InferenceRealTime   InferenceType = "real_time"
	InferenceBatch      InferenceType = "batch"
	InferenceAsync      InferenceType = "async"
	InferenceServerless InferenceType = "serverless"
)

// --- Request Models ---

// ReviewSubmission is the input model for submitting a new review.
type ReviewSubmission struct {
	ProductID string   `json:"product_id" binding:"required"`
	UserID    string   `json:"user_id" binding:"required"`
	Rating    float64  `json:"rating" binding:"required,min=1,max=5"`
	Title     string   `json:"title" binding:"required,max=200"`
	Body      string   `json:"body" binding:"required,max=5000"` // Unstructured data
	Language  string   `json:"language"`
	Images    []string `json:"images"`
}

// BatchAnalysisRequest is a request for batch processing of multiple reviews.
type BatchAnalysisRequest struct {
	ReviewIDs     []string      `json:"review_ids" binding:"required"`
	AnalysisTypes []string      `json:"analysis_types"`
	InferenceType InferenceType `json:"inference_type"`
}

// SummarizationRequest is a request for AI-generated review summary (GenAI/LLM use case).
type SummarizationRequest struct {
	ReviewIDs []string `json:"review_ids" binding:"required"`
	MaxLength int      `json:"max_length"`
	Style     string   `json:"style"` // concise, detailed, bullet_points
}

// --- Response Models ---

// SentimentResult is the output of sentiment analysis (NLP task).
type SentimentResult struct {
	Label      SentimentLabel     `json:"label"`
	Confidence float64            `json:"confidence"`
	Scores     map[string]float64 `json:"scores"`
}

// ReviewAnalysis is the complete AI analysis of a single review.
type ReviewAnalysis struct {
	ReviewID          string          `json:"review_id"`
	Sentiment         SentimentResult `json:"sentiment"`
	Category          ReviewCategory  `json:"category"`
	Topics            []string        `json:"topics"`
	KeyPhrases        []string        `json:"key_phrases"`
	SpamScore         float64         `json:"spam_score"`
	Summary           string          `json:"summary,omitempty"`
	SuggestedResponse string          `json:"suggested_response,omitempty"`
	ProcessedAt       time.Time       `json:"processed_at"`
	InferenceTypeUsed InferenceType   `json:"inference_type_used"`
}

// ClusterResult is the output of unsupervised clustering.
type ClusterResult struct {
	ClusterID             int      `json:"cluster_id"`
	ClusterLabel          string   `json:"cluster_label"`
	ReviewCount           int      `json:"review_count"`
	TopKeywords           []string `json:"top_keywords"`
	AverageSentiment      float64  `json:"average_sentiment"`
	RepresentativeReviews []string `json:"representative_reviews"`
}

// ModelMetrics holds ML model performance metrics (evaluation stage).
type ModelMetrics struct {
	ModelName       string    `json:"model_name"`
	ModelVersion    string    `json:"model_version"`
	Accuracy        float64   `json:"accuracy"`
	Precision       float64   `json:"precision"`
	Recall          float64   `json:"recall"`
	F1Score         float64   `json:"f1_score"`
	ConfusionMatrix [][]int   `json:"confusion_matrix"`
	EvaluatedAt     time.Time `json:"evaluated_at"`
	DatasetSize     int       `json:"dataset_size"`
}

// BusinessMetrics holds business-level metrics for evaluating ML ROI.
type BusinessMetrics struct {
	CostPerReview             float64 `json:"cost_per_review"`
	ReviewsProcessedDaily     int     `json:"reviews_processed_daily"`
	AverageResponseTimeMs     float64 `json:"average_response_time_ms"`
	CustomerSatisfactionDelta float64 `json:"customer_satisfaction_delta"`
	ManualReviewsSaved        int     `json:"manual_reviews_saved"`
	ROIPercentage             float64 `json:"roi_percentage"`
}

// PipelineStatus represents the status of an ML pipeline stage.
type PipelineStatus struct {
	Stage        string     `json:"stage"`
	Status       string     `json:"status"` // running, completed, failed, pending
	StartedAt    *time.Time `json:"started_at,omitempty"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	Metrics      map[string]interface{} `json:"metrics,omitempty"`
	ErrorMessage string     `json:"error_message,omitempty"`
}

// ForecastResult is the time-series forecasting output.
type ForecastResult struct {
	Metric             string                   `json:"metric"`
	Predictions        []map[string]interface{} `json:"predictions"`
	ConfidenceInterval float64                  `json:"confidence_interval"`
	ModelUsed          string                   `json:"model_used"`
}

// --- Internal Storage Model ---

// ReviewRecord is the enriched review stored in DynamoDB.
type ReviewRecord struct {
	ReviewID    string  `json:"review_id" dynamodbav:"review_id"`
	ProductID   string  `json:"product_id" dynamodbav:"product_id"`
	UserID      string  `json:"user_id" dynamodbav:"user_id"`
	Rating      float64 `json:"rating" dynamodbav:"rating"`
	Title       string  `json:"title" dynamodbav:"title"`
	Body        string  `json:"body" dynamodbav:"body"`
	Language    string  `json:"language" dynamodbav:"language"`
	Images      []string `json:"images" dynamodbav:"images"`

	// Metadata
	IngestedAt string `json:"ingested_at" dynamodbav:"ingested_at"`
	Source     string `json:"source" dynamodbav:"source"`
	Status     string `json:"status" dynamodbav:"status"`
	Version    int    `json:"version" dynamodbav:"version"`

	// Pre-computed features
	WordCount     int `json:"word_count" dynamodbav:"word_count"`
	CharCount     int `json:"char_count" dynamodbav:"char_count"`
	SentenceCount int `json:"sentence_count" dynamodbav:"sentence_count"`

	// ML results (populated by downstream services)
	SentimentLabel *string  `json:"sentiment_label,omitempty" dynamodbav:"sentiment_label,omitempty"`
	SentimentScore *float64 `json:"sentiment_score,omitempty" dynamodbav:"sentiment_score,omitempty"`
	Category       *string  `json:"category,omitempty" dynamodbav:"category,omitempty"`
	ClusterID      *int     `json:"cluster_id,omitempty" dynamodbav:"cluster_id,omitempty"`
	SpamScore      *float64 `json:"spam_score,omitempty" dynamodbav:"spam_score,omitempty"`
	Summary        *string  `json:"summary,omitempty" dynamodbav:"summary,omitempty"`

	// Data lineage
	PipelineVersion   string `json:"pipeline_version" dynamodbav:"pipeline_version"`
	DataSchemaVersion string `json:"data_schema_version" dynamodbav:"data_schema_version"`
}
