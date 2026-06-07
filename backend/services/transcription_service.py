"""
Transcription Service — Amazon Transcribe Integration

Demonstrates:
- Speech Recognition: Converting audio to text
- Deep Learning: Automatic speech recognition (ASR) uses deep neural networks
- Async inferencing: Submit audio, poll for transcription results
- Unstructured data: Audio is unstructured data converted to text for analysis

AI Concepts Covered:
- Task 1.1: Speech recognition, deep learning, async inferencing, unstructured data
- Task 1.2: Voice input use case, accessibility
- Task 1.3: Managed API service, async processing pattern
"""

import time
import uuid

import boto3
from config.settings import settings


class TranscriptionService:
    """
    Converts voice reviews (audio) to text using Amazon Transcribe.

    This demonstrates:
    - Processing UNSTRUCTURED data (audio) into STRUCTURED data (text)
    - ASYNC inferencing: Submit job → wait → get results (not instant)
    - Speech Recognition as an AI application

    The deep learning model inside Transcribe uses:
    - Acoustic model: Maps audio features to phonemes
    - Language model: Converts phoneme sequences to words
    - Both are neural networks trained on thousands of hours of speech
    """

    def __init__(self):
        self.client = boto3.client(
            "transcribe",
            region_name=settings.AWS_REGION,
        )
        self.s3_client = boto3.client(
            "s3",
            region_name=settings.AWS_REGION,
        )

    def start_transcription_job(
        self,
        audio_s3_uri: str,
        language_code: str = "en-US",
        custom_vocabulary: str = None,
    ) -> str:
        """
        Start an ASYNC transcription job for a voice review.

        Async inferencing pattern:
        1. Submit the job (returns immediately with job ID)
        2. Processing happens in the background
        3. Poll for completion or use callback
        4. Retrieve results when ready

        This is appropriate for:
        - Tasks that take seconds to minutes (audio processing)
        - When immediate response isn't required
        - When processing is computationally expensive
        """
        job_name = f"review-transcription-{uuid.uuid4().hex[:8]}"

        params = {
            "TranscriptionJobName": job_name,
            "Media": {"MediaFileUri": audio_s3_uri},
            "MediaFormat": "mp3",
            "LanguageCode": language_code,
            "OutputBucketName": settings.S3_BUCKET_RAW,
            "OutputKey": f"transcriptions/{job_name}.json",
        }

        # Custom vocabulary helps with product-specific terms
        # that the general model might not recognize
        if custom_vocabulary:
            params["Settings"] = {
                "VocabularyName": custom_vocabulary,
            }

        self.client.start_transcription_job(**params)

        return job_name

    def get_transcription_status(self, job_name: str) -> dict:
        """
        Check the status of an async transcription job.

        This polling pattern is typical for async inferencing:
        - IN_PROGRESS: Still processing
        - COMPLETED: Results ready
        - FAILED: Error occurred
        """
        response = self.client.get_transcription_job(
            TranscriptionJobName=job_name,
        )

        job = response["TranscriptionJob"]

        return {
            "job_name": job_name,
            "status": job["TranscriptionJobStatus"],
            "output_uri": job.get("Transcript", {}).get("TranscriptFileUri"),
            "language": job.get("LanguageCode"),
        }

    def wait_for_transcription(self, job_name: str, timeout: int = 300) -> str:
        """
        Wait for transcription to complete and return the text.

        In production, you'd use EventBridge or SNS notifications
        instead of polling. This is simplified for demonstration.
        """
        start_time = time.time()

        while time.time() - start_time < timeout:
            status = self.get_transcription_status(job_name)

            if status["status"] == "COMPLETED":
                # Fetch the transcript from S3
                return self._get_transcript_text(job_name)
            elif status["status"] == "FAILED":
                raise Exception(f"Transcription failed for job {job_name}")

            time.sleep(5)  # Poll every 5 seconds

        raise TimeoutError(f"Transcription job {job_name} timed out after {timeout}s")

    def _get_transcript_text(self, job_name: str) -> str:
        """Retrieve the transcribed text from S3."""
        import json

        response = self.s3_client.get_object(
            Bucket=settings.S3_BUCKET_RAW,
            Key=f"transcriptions/{job_name}.json",
        )

        transcript_data = json.loads(response["Body"].read())
        return transcript_data["results"]["transcripts"][0]["transcript"]
