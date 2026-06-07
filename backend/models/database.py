"""
Database connections for the AI Customer Review Intelligence Platform.

Uses DynamoDB for review storage (structured data) and S3 for raw data
(unstructured data like audio files, images, and model artifacts).
"""

import boto3
from config.settings import settings


def get_dynamodb_resource():
    """Get DynamoDB resource for review storage."""
    return boto3.resource(
        "dynamodb",
        region_name=settings.AWS_REGION,
    )


def get_dynamodb_table(table_name: str):
    """Get a specific DynamoDB table."""
    dynamodb = get_dynamodb_resource()
    return dynamodb.Table(table_name)


def get_s3_client():
    """Get S3 client for raw data and model artifact storage."""
    return boto3.client(
        "s3",
        region_name=settings.AWS_REGION,
    )


def get_reviews_table():
    """Get the reviews DynamoDB table."""
    return get_dynamodb_table(settings.DYNAMODB_TABLE_REVIEWS)


def get_analytics_table():
    """Get the analytics DynamoDB table."""
    return get_dynamodb_table(settings.DYNAMODB_TABLE_ANALYTICS)
