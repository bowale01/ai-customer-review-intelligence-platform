// Package api defines the HTTP routes for the AI Customer Review Intelligence Platform.
//
// This is the API layer — the entry point for all client interactions.
// Built with Gin (Go's most popular HTTP framework) for high performance.
//
// Route groups:
//   - /api/v1/reviews     — Review CRUD and submission
//   - /api/v1/analytics   — AI-powered insights and metrics
//   - /api/v1/pipeline    — ML pipeline management and monitoring
package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/customer-review-intelligence/backend/config"
	"github.com/customer-review-intelligence/backend/models"
	"github.com/customer-review-intelligence/backend/pipeline"
	"github.com/customer-review-intelligence/backend/services"
)

// Server holds all service dependencies for the API handlers.
type Server struct {
	cfg           *config.Config
	ingestion     *pipeline.DataIngestionPipeline
	sentiment     *services.SentimentService
	summarization *services.SummarizationService
	translation   *services.TranslationService
}

// NewServer creates a new API server with all dependencies.
func NewServer(
	cfg *config.Config,
	ingestion *pipeline.DataIngestionPipeline,
	sentiment *services.SentimentService,
	summarization *services.SummarizationService,
	translation *services.TranslationService,
) *Server {
	return &Server{
		cfg:           cfg,
		ingestion:     ingestion,
		sentiment:     sentiment,
		summarization: summarization,
		translation:   translation,
	}
}

// SetupRouter configures all API routes.
func (s *Server) SetupRouter() *gin.Engine {
	if !s.cfg.Debug {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// Health check
	r.GET("/health", s.healthCheck)

	// API v1
	v1 := r.Group("/api/v1")
	{
		// Review endpoints
		reviews := v1.Group("/reviews")
		{
			reviews.POST("", s.submitReview)
			reviews.POST("/batch/csv", s.batchIngestCSV)
			reviews.POST("/batch/json", s.batchIngestJSON)
			reviews.POST("/voice", s.submitVoiceReview)
		}

		// Analytics endpoints (AI-powered)
		analytics := v1.Group("/analytics")
		{
			analytics.POST("/sentiment", s.analyzeSentiment)
			analytics.POST("/sentiment/batch", s.batchAnalyzeSentiment)
			analytics.POST("/summarize", s.summarizeReviews)
			analytics.POST("/translate", s.translateText)
			analytics.POST("/insights", s.extractInsights)
		}

		// Pipeline management (MLOps)
		pipelineMgmt := v1.Group("/pipeline")
		{
			pipelineMgmt.GET("/metrics", s.getPipelineMetrics)
			pipelineMgmt.POST("/stream/ingest", s.triggerStreamIngestion)
		}
	}

	return r
}

// ─────────────────────────────────────────────────────────────────────────────
// HEALTH
// ─────────────────────────────────────────────────────────────────────────────

func (s *Server) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": s.cfg.AppName,
		"version": s.cfg.AppVersion,
	})
}

// ─────────────────────────────────────────────────────────────────────────────
// REVIEW ENDPOINTS
// ─────────────────────────────────────────────────────────────────────────────

// submitReview handles POST /api/v1/reviews
// Ingests a single review via the REST API (real-time ingestion path).
func (s *Server) submitReview(c *gin.Context) {
	var review models.ReviewSubmission
	if err := c.ShouldBindJSON(&review); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := s.ingestion.IngestSingleReview(c.Request.Context(), review, "api")

	if result.Success {
		c.JSON(http.StatusCreated, result)
	} else {
		c.JSON(http.StatusUnprocessableEntity, result)
	}
}

// batchIngestCSV handles POST /api/v1/reviews/batch/csv
// Ingests reviews from CSV content (tabular data).
func (s *Server) batchIngestCSV(c *gin.Context) {
	body, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read request body"})
		return
	}

	result := s.ingestion.IngestBatchFromCSV(c.Request.Context(), string(body), "csv_upload")
	c.JSON(http.StatusOK, result)
}

// batchIngestJSON handles POST /api/v1/reviews/batch/json
// Ingests reviews from JSON content (semi-structured data).
func (s *Server) batchIngestJSON(c *gin.Context) {
	body, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read request body"})
		return
	}

	result := s.ingestion.IngestBatchFromJSON(c.Request.Context(), string(body), "json_upload")
	c.JSON(http.StatusOK, result)
}

// submitVoiceReview handles POST /api/v1/reviews/voice
// Starts async transcription of an audio review.
func (s *Server) submitVoiceReview(c *gin.Context) {
	var req struct {
		AudioS3Key string `json:"audio_s3_key" binding:"required"`
		ProductID  string `json:"product_id" binding:"required"`
		UserID     string `json:"user_id" binding:"required"`
		Language   string `json:"language"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := s.ingestion.IngestVoiceReview(
		c.Request.Context(), req.AudioS3Key, req.ProductID, req.UserID, req.Language,
	)

	if result.Success {
		c.JSON(http.StatusAccepted, result)
	} else {
		c.JSON(http.StatusInternalServerError, result)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// ANALYTICS ENDPOINTS (AI-Powered)
// ─────────────────────────────────────────────────────────────────────────────

// analyzeSentiment handles POST /api/v1/analytics/sentiment
// Real-time sentiment analysis using Amazon Comprehend.
func (s *Server) analyzeSentiment(c *gin.Context) {
	var req struct {
		Text     string `json:"text" binding:"required"`
		Language string `json:"language"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := s.sentiment.AnalyzeSentiment(c.Request.Context(), req.Text, req.Language)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// batchAnalyzeSentiment handles POST /api/v1/analytics/sentiment/batch
// Batch sentiment analysis for multiple texts.
func (s *Server) batchAnalyzeSentiment(c *gin.Context) {
	var req struct {
		Texts    []string `json:"texts" binding:"required"`
		Language string   `json:"language"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	results, err := s.sentiment.BatchAnalyzeSentiment(c.Request.Context(), req.Texts, req.Language)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"results": results})
}

// summarizeReviews handles POST /api/v1/analytics/summarize
// Generates AI summaries using Amazon Bedrock (GenAI/LLM).
func (s *Server) summarizeReviews(c *gin.Context) {
	var req struct {
		Reviews     []string `json:"reviews" binding:"required"`
		ProductName string   `json:"product_name"`
		Style       string   `json:"style"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var summary string
	var err error

	if len(req.Reviews) == 1 {
		summary, err = s.summarization.SummarizeSingleReview(c.Request.Context(), req.Reviews[0], 100)
	} else {
		summary, err = s.summarization.SummarizeMultipleReviews(
			c.Request.Context(), req.Reviews, req.ProductName, req.Style,
		)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"summary": summary})
}

// translateText handles POST /api/v1/analytics/translate
// Translates text using Amazon Translate.
func (s *Server) translateText(c *gin.Context) {
	var req struct {
		Text           string `json:"text" binding:"required"`
		SourceLanguage string `json:"source_language"`
		TargetLanguage string `json:"target_language"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := s.translation.TranslateText(
		c.Request.Context(), req.Text, req.SourceLanguage, req.TargetLanguage,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// extractInsights handles POST /api/v1/analytics/insights
// Uses GenAI to extract structured insights from unstructured review text.
func (s *Server) extractInsights(c *gin.Context) {
	var req struct {
		Text string `json:"text" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	insights, err := s.summarization.ExtractStructuredInsights(c.Request.Context(), req.Text)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, insights)
}

// ─────────────────────────────────────────────────────────────────────────────
// PIPELINE MANAGEMENT (MLOps)
// ─────────────────────────────────────────────────────────────────────────────

// getPipelineMetrics handles GET /api/v1/pipeline/metrics
// Returns ingestion pipeline health metrics for MLOps monitoring.
func (s *Server) getPipelineMetrics(c *gin.Context) {
	metrics := s.ingestion.GetIngestionMetrics()
	c.JSON(http.StatusOK, metrics)
}

// triggerStreamIngestion handles POST /api/v1/pipeline/stream/ingest
// Manually triggers consumption from Kinesis stream.
func (s *Server) triggerStreamIngestion(c *gin.Context) {
	var req struct {
		StreamName string `json:"stream_name"`
		BatchSize  int    `json:"batch_size"`
	}

	_ = c.ShouldBindJSON(&req)

	results := s.ingestion.IngestFromStream(c.Request.Context(), req.StreamName, req.BatchSize)
	c.JSON(http.StatusOK, results)
}
