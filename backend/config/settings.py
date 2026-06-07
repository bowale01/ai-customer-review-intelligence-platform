"""
Configuration settings for the AI Customer Review Intelligence Platform.
Loads environment variables and provides typed configuration access.
"""

import os
from dotenv import load_dotenv

load_dotenv()


class Settings:
    """Application settings loaded from environment variables."""

    # AWS Configuration
    AWS_REGION: str = os.getenv("AWS_REGION", "us-east-1")
    AWS_ACCESS_KEY_ID: str = os.getenv("AWS_ACCESS_KEY_ID", "")
    AWS_SECRET_ACCESS_KEY: str = os.getenv("AWS_SECRET_ACCESS_KEY", "")

    # Amazon Bedrock
    BEDROCK_MODEL_ID: str = os.getenv("BEDROCK_MODEL_ID", "anthropic.claude-3-sonnet-20240229-v1:0")
    BEDROCK_EMBEDDING_MODEL_ID: str = os.getenv("BEDROCK_EMBEDDING_MODEL_ID", "amazon.titan-embed-text-v2:0")

    # Amazon SageMaker
    SAGEMAKER_ENDPOINT_SENTIMENT: str = os.getenv("SAGEMAKER_ENDPOINT_SENTIMENT", "review-sentiment-endpoint")
    SAGEMAKER_ENDPOINT_CLASSIFICATION: str = os.getenv("SAGEMAKER_ENDPOINT_CLASSIFICATION", "review-classification-endpoint")

    # Amazon Comprehend
    COMPREHEND_ENDPOINT_ARN: str = os.getenv("COMPREHEND_ENDPOINT_ARN", "")

    # DynamoDB
    DYNAMODB_TABLE_REVIEWS: str = os.getenv("DYNAMODB_TABLE_REVIEWS", "customer-reviews")
    DYNAMODB_TABLE_ANALYTICS: str = os.getenv("DYNAMODB_TABLE_ANALYTICS", "review-analytics")

    # S3
    S3_BUCKET_RAW: str = os.getenv("S3_BUCKET_RAW", "review-platform-raw-data")
    S3_BUCKET_MODELS: str = os.getenv("S3_BUCKET_MODELS", "review-platform-models")

    # Application
    APP_NAME: str = "AI Customer Review Intelligence Platform"
    APP_VERSION: str = "1.0.0"
    DEBUG: bool = os.getenv("DEBUG", "false").lower() == "true"

    # ML Pipeline
    RETRAINING_THRESHOLD_F1: float = float(os.getenv("RETRAINING_THRESHOLD_F1", "0.85"))
    BATCH_SIZE: int = int(os.getenv("BATCH_SIZE", "100"))


settings = Settings()
