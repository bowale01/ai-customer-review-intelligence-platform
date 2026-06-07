"""
Pydantic data models for the AI Customer Review Intelligence Platform.

Demonstrates different data types used in AI/ML:
- Structured data (ratings, metadata)
- Unstructured data (review text)
- Time-series data (timestamps for trend analysis)
- Labeled data (sentiment labels for supervised learning)
"""

from datetime import datetime
from enum import Enum
from typing import Optional

from pydantic import BaseModel, Field


# --- Enums ---

class SentimentLabel(str, Enum):
    """Labeled categories for supervised learning classification."""
    POSITIVE = "positive"
    NEGATIVE = "negative"
    NEUTRAL = "neutral"
    MIXED = "mixed"


class ReviewCategory(str, Enum):
    """Classification categories discovered through clustering."""
    PRODUCT_QUALITY = "product_quality"
    SHIPPING = "shipping"
    CUSTOMER_SERVICE = "customer_service"
    PRICING = "pricing"
    USABILITY = "usability"
    OTHER = "other"


class InferenceType(str, Enum):
    """
    Types of ML inferencing demonstrated in this platform:
    - REAL_TIME: Immediate response (sentiment scoring on submission)
    - BATCH: Process many items at once (nightly re-analysis)
    - ASYNC: Submit and poll for results (summarization)
    - SERVERLESS: On-demand, scales to zero (classification)
    """
    REAL_TIME = "real_time"
    BATCH = "batch"
    ASYNC = "async"
    SERVERLESS = "serverless"


# --- Request Models ---

class ReviewSubmission(BaseModel):
    """Input model for submitting a new review."""
    product_id: str = Field(..., description="Product identifier")
    user_id: str = Field(..., description="Reviewer user ID")
    rating: float = Field(..., ge=1.0, le=5.0, description="Star rating (1-5)")
    title: str = Field(..., max_length=200, description="Review title")
    body: str = Field(..., max_length=5000, description="Review text (unstructured data)")
    language: str = Field(default="en", description="ISO language code")
    images: list[str] = Field(default=[], description="URLs of attached images")


class BatchAnalysisRequest(BaseModel):
    """Request for batch processing of multiple reviews."""
    review_ids: list[str] = Field(..., description="List of review IDs to process")
    analysis_types: list[str] = Field(
        default=["sentiment", "topics", "summary"],
        description="Types of analysis to perform"
    )
    inference_type: InferenceType = Field(
        default=InferenceType.BATCH,
        description="How inference should be performed"
    )


class SummarizationRequest(BaseModel):
    """Request for AI-generated review summary (GenAI/LLM use case)."""
    review_ids: list[str] = Field(..., description="Reviews to summarize")
    max_length: int = Field(default=200, description="Max summary length in words")
    style: str = Field(default="concise", description="Summary style: concise, detailed, bullet_points")


# --- Response Models ---

class SentimentResult(BaseModel):
    """
    Output of sentiment analysis (NLP task).
    Demonstrates real-time inferencing.
    """
    label: SentimentLabel
    confidence: float = Field(..., ge=0.0, le=1.0, description="Model confidence score")
    scores: dict[str, float] = Field(
        default={},
        description="Per-class probability scores"
    )


class ReviewAnalysis(BaseModel):
    """Complete AI analysis of a single review."""
    review_id: str
    sentiment: SentimentResult
    category: ReviewCategory
    topics: list[str] = Field(default=[], description="Extracted topics (NLP entity extraction)")
    key_phrases: list[str] = Field(default=[], description="Important phrases identified")
    spam_score: float = Field(default=0.0, ge=0.0, le=1.0, description="Fraud/spam probability")
    summary: Optional[str] = Field(default=None, description="AI-generated summary")
    suggested_response: Optional[str] = Field(default=None, description="Agentic AI response suggestion")
    processed_at: datetime = Field(default_factory=datetime.utcnow)
    inference_type_used: InferenceType = Field(default=InferenceType.REAL_TIME)


class ClusterResult(BaseModel):
    """
    Output of unsupervised clustering.
    Groups reviews by topic without predefined labels.
    """
    cluster_id: int
    cluster_label: str = Field(..., description="Auto-generated cluster name")
    review_count: int
    top_keywords: list[str]
    average_sentiment: float
    representative_reviews: list[str] = Field(
        default=[],
        description="Example review IDs from this cluster"
    )


class ModelMetrics(BaseModel):
    """
    ML model performance metrics.
    Used in model evaluation stage of the ML lifecycle.
    """
    model_name: str
    model_version: str
    accuracy: float = Field(..., ge=0.0, le=1.0, description="Overall correctness")
    precision: float = Field(..., ge=0.0, le=1.0, description="Positive predictive value")
    recall: float = Field(..., ge=0.0, le=1.0, description="Sensitivity / true positive rate")
    f1_score: float = Field(..., ge=0.0, le=1.0, description="Harmonic mean of precision and recall")
    confusion_matrix: list[list[int]] = Field(
        default=[],
        description="NxN matrix of actual vs predicted"
    )
    evaluated_at: datetime = Field(default_factory=datetime.utcnow)
    dataset_size: int = Field(default=0, description="Number of test samples")


class BusinessMetrics(BaseModel):
    """
    Business-level metrics for evaluating ML ROI.
    These complement technical metrics with business value.
    """
    cost_per_review: float = Field(..., description="Average cost to analyze one review ($)")
    reviews_processed_daily: int
    average_response_time_ms: float
    customer_satisfaction_delta: float = Field(
        ..., description="Change in CSAT score since AI deployment"
    )
    manual_reviews_saved: int = Field(
        ..., description="Reviews that didn't need human review"
    )
    roi_percentage: float = Field(..., description="Return on investment (%)")


class PipelineStatus(BaseModel):
    """
    Status of the ML pipeline stages.
    Demonstrates MLOps monitoring.
    """
    stage: str
    status: str = Field(..., description="running, completed, failed, pending")
    started_at: Optional[datetime] = None
    completed_at: Optional[datetime] = None
    metrics: Optional[dict] = None
    error_message: Optional[str] = None


class ForecastResult(BaseModel):
    """
    Time-series forecasting output.
    Predicts future review volume and sentiment trends.
    """
    metric: str = Field(..., description="What is being forecasted")
    predictions: list[dict] = Field(
        ..., description="List of {date, value, lower_bound, upper_bound}"
    )
    confidence_interval: float = Field(default=0.95)
    model_used: str = Field(default="DeepAR+")
