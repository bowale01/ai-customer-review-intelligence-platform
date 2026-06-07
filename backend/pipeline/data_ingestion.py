"""
Data Ingestion Pipeline — Stage 1 of the AI/ML Development Lifecycle

Demonstrates:
- DATA COLLECTION: The first and most critical stage of any ML pipeline
- Multiple data sources: REST API, file uploads, streaming, voice input
- Data types: Structured (metadata), Unstructured (text, audio), Semi-structured (JSON)
- Data quality: Validation, deduplication, and completeness checks
- Scalability: Handling varying volumes from 10 to 100,000+ reviews/day

AI Concepts Covered:
- Task 1.1: Data types (labeled, unlabeled, structured, unstructured, text, time-series)
- Task 1.2: Scalability as a reason to use AI, automation of data pipelines
- Task 1.3: Data collection stage, pipeline components, AWS services (S3, Kinesis, DynamoDB)

AWS Services Used:
- Amazon S3: Raw data lake storage (unstructured)
- Amazon DynamoDB: Processed review storage (structured)
- Amazon Kinesis: Real-time streaming ingestion
- Amazon Transcribe: Voice review conversion (audio → text)
- AWS Glue: Schema discovery and cataloging

Why Data Ingestion Matters for ML:
- "Garbage in, garbage out" — model quality depends on data quality
- Consistent schema ensures models receive expected input format
- Data versioning enables reproducible training experiments
- Volume tracking helps plan infrastructure and costs
"""

import csv
import io
import json
import logging
import uuid
from datetime import datetime, timezone
from typing import Optional

import boto3
from config.settings import settings
from models.schemas import ReviewSubmission

logger = logging.getLogger(__name__)


class DataIngestionPipeline:
    """
    Orchestrates the collection of customer review data from multiple sources.

    This is Stage 1 of the ML pipeline. Without clean, well-organized data,
    no ML model can produce useful results. This module handles:

    1. SINGLE REVIEW ingestion (real-time, via API)
    2. BATCH FILE ingestion (CSV/JSON uploads)
    3. STREAMING ingestion (real-time firehose from partner platforms)
    4. VOICE REVIEW ingestion (audio files transcribed to text)

    Data flows:
    ┌──────────────┐     ┌──────────────┐     ┌──────────────┐
    │  Raw Source  │────▶│  Validation  │────▶│   Storage    │
    │  (API/File/  │     │  & Cleaning  │     │  (S3 + DB)   │
    │   Stream)    │     │              │     │              │
    └──────────────┘     └──────────────┘     └──────────────┘
    """

    def __init__(self):
        self.s3_client = boto3.client("s3", region_name=settings.AWS_REGION)
        self.dynamodb = boto3.resource("dynamodb", region_name=settings.AWS_REGION)
        self.reviews_table = self.dynamodb.Table(settings.DYNAMODB_TABLE_REVIEWS)
        self.kinesis_client = boto3.client("kinesis", region_name=settings.AWS_REGION)

        # Ingestion metrics for monitoring
        self._metrics = {
            "total_ingested": 0,
            "validation_failures": 0,
            "duplicates_skipped": 0,
            "source_breakdown": {},
        }

    # ─────────────────────────────────────────────────────────────────────
    # 1. SINGLE REVIEW INGESTION (Real-time, via REST API)
    # ─────────────────────────────────────────────────────────────────────

    def ingest_single_review(self, review: ReviewSubmission, source: str = "api") -> dict:
        """
        Ingest a single review submitted via the REST API.

        This is the most common ingestion path — a customer submits a review
        through the web or mobile app, and it's processed immediately.

        Steps:
        1. Validate input data (schema + business rules)
        2. Enrich with metadata (timestamps, IDs, source tracking)
        3. Store raw copy in S3 (data lake — immutable record)
        4. Store processed copy in DynamoDB (queryable, structured)
        5. Return confirmation with assigned review ID

        Data Types Demonstrated:
        - Structured: rating (float), product_id (string), timestamp (datetime)
        - Unstructured: body (free text), images (binary references)
        - Semi-structured: The overall JSON document with optional fields
        """
        # Step 1: Validate beyond schema (business rules)
        validation_result = self._validate_review(review)
        if not validation_result["is_valid"]:
            self._metrics["validation_failures"] += 1
            return {
                "success": False,
                "error": validation_result["errors"],
                "review_id": None,
            }

        # Step 2: Enrich with metadata
        review_id = str(uuid.uuid4())
        enriched_record = self._enrich_review(review, review_id, source)

        # Step 3: Store raw copy in S3 (data lake)
        self._store_raw_to_s3(enriched_record)

        # Step 4: Store processed copy in DynamoDB
        self._store_to_dynamodb(enriched_record)

        # Step 5: Update metrics
        self._metrics["total_ingested"] += 1
        self._metrics["source_breakdown"][source] = (
            self._metrics["source_breakdown"].get(source, 0) + 1
        )

        logger.info(f"Ingested review {review_id} from source={source}")

        return {
            "success": True,
            "review_id": review_id,
            "ingested_at": enriched_record["ingested_at"],
            "source": source,
        }

    # ─────────────────────────────────────────────────────────────────────
    # 2. BATCH FILE INGESTION (CSV/JSON uploads)
    # ─────────────────────────────────────────────────────────────────────

    def ingest_batch_from_csv(self, csv_content: str, source: str = "csv_upload") -> dict:
        """
        Ingest multiple reviews from a CSV file.

        BATCH ingestion is used when:
        - Migrating historical data into the platform
        - Importing reviews from partner platforms
        - Loading labeled training data for model development

        CSV represents TABULAR data — one of the key data types in ML.
        Each row is a data point, each column is a feature.

        Expected CSV columns:
        product_id, user_id, rating, title, body, language
        """
        results = {"success": 0, "failed": 0, "errors": [], "review_ids": []}

        reader = csv.DictReader(io.StringIO(csv_content))

        for row_num, row in enumerate(reader, start=1):
            try:
                # Convert CSV row to ReviewSubmission model
                review = ReviewSubmission(
                    product_id=row["product_id"],
                    user_id=row["user_id"],
                    rating=float(row["rating"]),
                    title=row.get("title", ""),
                    body=row["body"],
                    language=row.get("language", "en"),
                    images=json.loads(row.get("images", "[]")),
                )

                result = self.ingest_single_review(review, source=source)

                if result["success"]:
                    results["success"] += 1
                    results["review_ids"].append(result["review_id"])
                else:
                    results["failed"] += 1
                    results["errors"].append(
                        {"row": row_num, "error": result["error"]}
                    )

            except Exception as e:
                results["failed"] += 1
                results["errors"].append({"row": row_num, "error": str(e)})

        logger.info(
            f"Batch CSV ingestion complete: {results['success']} success, "
            f"{results['failed']} failed"
        )

        return results

    def ingest_batch_from_json(self, json_content: str, source: str = "json_upload") -> dict:
        """
        Ingest multiple reviews from a JSON file.

        JSON is SEMI-STRUCTURED data — it has some schema but allows
        optional/nested fields. This flexibility makes it common for
        API integrations and data exchange.
        """
        results = {"success": 0, "failed": 0, "errors": [], "review_ids": []}

        try:
            reviews_data = json.loads(json_content)
        except json.JSONDecodeError as e:
            return {"success": 0, "failed": 0, "errors": [f"Invalid JSON: {e}"], "review_ids": []}

        # Handle both single review and array of reviews
        if isinstance(reviews_data, dict):
            reviews_data = [reviews_data]

        for idx, review_data in enumerate(reviews_data):
            try:
                review = ReviewSubmission(**review_data)
                result = self.ingest_single_review(review, source=source)

                if result["success"]:
                    results["success"] += 1
                    results["review_ids"].append(result["review_id"])
                else:
                    results["failed"] += 1
                    results["errors"].append({"index": idx, "error": result["error"]})

            except Exception as e:
                results["failed"] += 1
                results["errors"].append({"index": idx, "error": str(e)})

        return results

    # ─────────────────────────────────────────────────────────────────────
    # 3. STREAMING INGESTION (Real-time from external platforms)
    # ─────────────────────────────────────────────────────────────────────

    def ingest_from_stream(self, stream_name: str = "review-stream", batch_size: int = 100) -> dict:
        """
        Consume reviews from a Kinesis Data Stream.

        STREAMING ingestion handles high-velocity data:
        - Partner platforms pushing reviews in real-time
        - IoT devices sending product feedback
        - Social media mentions being captured

        Amazon Kinesis provides:
        - Real-time data streaming at scale
        - Multiple consumers can read the same stream
        - Data retention for replay (24h-365d)
        - Auto-scaling based on throughput

        This demonstrates the SCALABILITY benefit of AI/ML systems —
        the pipeline handles 10 or 100,000 reviews/day with the same code.
        """
        results = {"processed": 0, "errors": 0}

        try:
            # Get shard iterator
            response = self.kinesis_client.describe_stream(StreamName=stream_name)
            shard_id = response["StreamDescription"]["Shards"][0]["ShardId"]

            iterator_response = self.kinesis_client.get_shard_iterator(
                StreamName=stream_name,
                ShardId=shard_id,
                ShardIteratorType="LATEST",
            )
            shard_iterator = iterator_response["ShardIterator"]

            # Read records from stream
            records_response = self.kinesis_client.get_records(
                ShardIterator=shard_iterator,
                Limit=batch_size,
            )

            for record in records_response["Records"]:
                try:
                    review_data = json.loads(record["Data"])
                    review = ReviewSubmission(**review_data)
                    self.ingest_single_review(review, source="kinesis_stream")
                    results["processed"] += 1
                except Exception as e:
                    results["errors"] += 1
                    logger.warning(f"Failed to process stream record: {e}")

        except Exception as e:
            logger.error(f"Stream ingestion error: {e}")
            results["stream_error"] = str(e)

        return results

    # ─────────────────────────────────────────────────────────────────────
    # 4. VOICE REVIEW INGESTION (Audio → Text)
    # ─────────────────────────────────────────────────────────────────────

    def ingest_voice_review(
        self,
        audio_s3_key: str,
        product_id: str,
        user_id: str,
        language: str = "en-US",
    ) -> dict:
        """
        Ingest a voice review by uploading audio and triggering transcription.

        This demonstrates:
        - UNSTRUCTURED DATA: Audio is raw, unstructured binary data
        - DATA TRANSFORMATION: Converting audio → text (structured)
        - ASYNC PROCESSING: Transcription takes time, handled asynchronously
        - SPEECH RECOGNITION: AI application (Amazon Transcribe)

        Pipeline:
        Audio file → S3 upload → Transcribe job → Text → Standard ingestion

        The transcribed text then flows through the same pipeline as
        text reviews (sentiment, classification, etc.), demonstrating
        how unstructured data is converted to a format ML models can process.
        """
        transcribe_client = boto3.client("transcribe", region_name=settings.AWS_REGION)

        # Start async transcription job
        job_name = f"voice-review-{uuid.uuid4().hex[:8]}"
        audio_s3_uri = f"s3://{settings.S3_BUCKET_RAW}/audio/{audio_s3_key}"

        transcribe_client.start_transcription_job(
            TranscriptionJobName=job_name,
            Media={"MediaFileUri": audio_s3_uri},
            MediaFormat=self._detect_audio_format(audio_s3_key),
            LanguageCode=language,
            OutputBucketName=settings.S3_BUCKET_RAW,
            OutputKey=f"transcriptions/{job_name}.json",
        )

        logger.info(f"Started voice transcription job: {job_name}")

        # Return job info — caller will poll for completion
        # This is the ASYNC inferencing pattern
        return {
            "success": True,
            "transcription_job_name": job_name,
            "status": "IN_PROGRESS",
            "product_id": product_id,
            "user_id": user_id,
            "message": "Voice review submitted. Transcription in progress (async).",
        }

    def complete_voice_review_ingestion(
        self,
        job_name: str,
        product_id: str,
        user_id: str,
    ) -> dict:
        """
        Complete voice review ingestion after transcription finishes.

        Called when the async transcription job completes (via EventBridge
        notification or polling). Retrieves the text and ingests it as
        a standard review.
        """
        # Retrieve transcription result from S3
        try:
            response = self.s3_client.get_object(
                Bucket=settings.S3_BUCKET_RAW,
                Key=f"transcriptions/{job_name}.json",
            )
            transcript_data = json.loads(response["Body"].read())
            transcribed_text = transcript_data["results"]["transcripts"][0]["transcript"]
        except Exception as e:
            return {"success": False, "error": f"Failed to retrieve transcription: {e}"}

        # Create a review from the transcribed text
        review = ReviewSubmission(
            product_id=product_id,
            user_id=user_id,
            rating=3.0,  # Default — can be updated by user or predicted by ML
            title="Voice Review",
            body=transcribed_text,
            language="en",
        )

        result = self.ingest_single_review(review, source="voice_transcription")
        result["original_transcription_job"] = job_name
        result["transcribed_text_preview"] = transcribed_text[:200]

        return result

    # ─────────────────────────────────────────────────────────────────────
    # VALIDATION & ENRICHMENT (Data Quality)
    # ─────────────────────────────────────────────────────────────────────

    def _validate_review(self, review: ReviewSubmission) -> dict:
        """
        Validate review data beyond basic schema validation.

        Data quality checks are CRITICAL for ML:
        - Bad data leads to bad models ("garbage in, garbage out")
        - Inconsistent data causes training instability
        - Missing fields can crash inference pipelines

        Validation layers:
        1. Schema validation (handled by Pydantic model)
        2. Business rule validation (this method)
        3. ML-specific validation (feature bounds, distributions)
        """
        errors = []

        # Business rule: Review body must have meaningful content
        if len(review.body.strip()) < 10:
            errors.append("Review body must be at least 10 characters")

        # Business rule: Title should not be empty
        if not review.title.strip():
            errors.append("Review title cannot be empty")

        # Business rule: Rating must be in valid range (extra check)
        if not (1.0 <= review.rating <= 5.0):
            errors.append("Rating must be between 1.0 and 5.0")

        # Data quality: Check for obvious garbage/test data
        garbage_indicators = ["test", "asdf", "xxx", "lorem ipsum"]
        if review.body.lower().strip() in garbage_indicators:
            errors.append("Review appears to be test/garbage data")

        # Data quality: Detect potential encoding issues
        if "\x00" in review.body or "\ufffd" in review.body:
            errors.append("Review contains invalid characters (encoding issue)")

        return {
            "is_valid": len(errors) == 0,
            "errors": errors,
        }

    def _enrich_review(self, review: ReviewSubmission, review_id: str, source: str) -> dict:
        """
        Enrich the review with metadata needed for ML processing.

        Enrichment adds:
        - Unique identifiers for tracking
        - Timestamps for time-series analysis
        - Source tracking for data lineage
        - Processing status for pipeline management
        - Feature placeholders for downstream ML services

        This creates the STRUCTURED representation that ML models expect,
        from the semi-structured input.
        """
        now = datetime.now(timezone.utc).isoformat()

        return {
            # Core review data
            "review_id": review_id,
            "product_id": review.product_id,
            "user_id": review.user_id,
            "rating": str(review.rating),  # DynamoDB stores as string for sort keys
            "title": review.title,
            "body": review.body,
            "language": review.language,
            "images": review.images,

            # Metadata (structured)
            "ingested_at": now,
            "source": source,
            "status": "pending_analysis",
            "version": 1,

            # Pre-computed features for ML (feature engineering starts here)
            "word_count": len(review.body.split()),
            "char_count": len(review.body),
            "sentence_count": review.body.count(".") + review.body.count("!") + review.body.count("?"),

            # Placeholders for downstream ML results
            "sentiment_label": None,
            "sentiment_score": None,
            "category": None,
            "cluster_id": None,
            "spam_score": None,
            "summary": None,

            # Data lineage tracking (important for MLOps)
            "pipeline_version": settings.APP_VERSION,
            "data_schema_version": "1.0",
        }

    # ─────────────────────────────────────────────────────────────────────
    # STORAGE (Data Layer)
    # ─────────────────────────────────────────────────────────────────────

    def _store_raw_to_s3(self, record: dict) -> None:
        """
        Store the raw review in S3 (data lake).

        Why store raw data in S3:
        - Immutable record (never modified, only appended)
        - Enables reprocessing if pipeline logic changes
        - Cheap storage for large volumes
        - Supports data versioning for ML experiments
        - Required for audit trails and compliance

        S3 organization:
        s3://bucket/raw/year=2024/month=01/day=15/review_id.json

        This partitioning scheme enables efficient batch processing
        by date range (e.g., "retrain on last 90 days of data").
        """
        now = datetime.now(timezone.utc)
        s3_key = (
            f"raw/year={now.year}/month={now.month:02d}/day={now.day:02d}/"
            f"{record['review_id']}.json"
        )

        try:
            self.s3_client.put_object(
                Bucket=settings.S3_BUCKET_RAW,
                Key=s3_key,
                Body=json.dumps(record, default=str),
                ContentType="application/json",
                Metadata={
                    "source": record["source"],
                    "product_id": record["product_id"],
                    "ingested_at": record["ingested_at"],
                },
            )
        except Exception as e:
            logger.error(f"Failed to store raw review to S3: {e}")
            # Don't fail the entire ingestion — S3 is secondary storage
            # DynamoDB is the primary store

    def _store_to_dynamodb(self, record: dict) -> None:
        """
        Store the processed review in DynamoDB.

        DynamoDB provides:
        - Single-digit millisecond reads (fast for real-time inference)
        - Auto-scaling for variable workloads
        - Built-in TTL for data retention policies
        - Streams for triggering downstream processing

        Table design:
        - Partition key: product_id (groups reviews by product)
        - Sort key: review_id (unique within product)
        - GSI: user_id (query reviews by user)
        - GSI: ingested_at (time-series queries)
        """
        try:
            # DynamoDB doesn't support None values — filter them out
            clean_record = {k: v for k, v in record.items() if v is not None}

            self.reviews_table.put_item(Item=clean_record)
        except Exception as e:
            logger.error(f"Failed to store review to DynamoDB: {e}")
            raise  # DynamoDB is primary store — failure is critical

    # ─────────────────────────────────────────────────────────────────────
    # DEDUPLICATION (Data Quality)
    # ─────────────────────────────────────────────────────────────────────

    def check_duplicate(self, product_id: str, user_id: str, body: str) -> bool:
        """
        Check if a review is a duplicate.

        Deduplication prevents:
        - Training data contamination (same review counted multiple times)
        - Inflated metrics (duplicate reviews skew sentiment averages)
        - Storage waste

        Methods:
        1. Exact match: Same user + same product + same text
        2. Near-duplicate: Similar text (cosine similarity > 0.95)
           → Would use embeddings from clustering service in production
        """
        try:
            response = self.reviews_table.query(
                KeyConditionExpression="product_id = :pid",
                FilterExpression="user_id = :uid",
                ExpressionAttributeValues={
                    ":pid": product_id,
                    ":uid": user_id,
                },
                Limit=10,
            )

            for item in response.get("Items", []):
                if item.get("body", "").strip() == body.strip():
                    self._metrics["duplicates_skipped"] += 1
                    return True

            return False

        except Exception as e:
            logger.warning(f"Duplicate check failed: {e}")
            return False  # Allow ingestion if check fails

    # ─────────────────────────────────────────────────────────────────────
    # MONITORING & METRICS
    # ─────────────────────────────────────────────────────────────────────

    def get_ingestion_metrics(self) -> dict:
        """
        Return current ingestion pipeline metrics.

        Monitoring the data pipeline is part of MLOps:
        - Track volume to detect anomalies (sudden drops/spikes)
        - Monitor error rates to catch data quality issues
        - Source breakdown helps identify integration problems

        These metrics feed into the model monitoring system —
        if data volume or distribution changes significantly,
        it may trigger model retraining.
        """
        return {
            **self._metrics,
            "health": "healthy" if self._metrics["validation_failures"] < 100 else "degraded",
            "timestamp": datetime.now(timezone.utc).isoformat(),
        }

    def get_data_statistics(self, days: int = 7) -> dict:
        """
        Compute statistics about ingested data for ML pipeline monitoring.

        Data statistics help detect DATA DRIFT — when incoming data
        starts looking different from what the model was trained on.

        If drift is detected, it may trigger model retraining
        (part of the MLOps feedback loop).
        """
        # In production: Query DynamoDB/Athena for actual statistics
        return {
            "period_days": days,
            "total_reviews": self._metrics["total_ingested"],
            "avg_daily_volume": self._metrics["total_ingested"] / max(days, 1),
            "source_distribution": self._metrics["source_breakdown"],
            "validation_failure_rate": (
                self._metrics["validation_failures"]
                / max(self._metrics["total_ingested"], 1)
            ),
            "duplicate_rate": (
                self._metrics["duplicates_skipped"]
                / max(self._metrics["total_ingested"], 1)
            ),
        }

    # ─────────────────────────────────────────────────────────────────────
    # UTILITIES
    # ─────────────────────────────────────────────────────────────────────

    def _detect_audio_format(self, filename: str) -> str:
        """Detect audio format from file extension for Transcribe."""
        extension = filename.rsplit(".", 1)[-1].lower() if "." in filename else ""
        format_map = {
            "mp3": "mp3",
            "mp4": "mp4",
            "wav": "wav",
            "flac": "flac",
            "ogg": "ogg",
            "webm": "webm",
        }
        return format_map.get(extension, "mp3")
