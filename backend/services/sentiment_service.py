"""
Sentiment Analysis Service — Amazon Comprehend Integration

Demonstrates:
- NLP (Natural Language Processing): Understanding emotional tone of text
- Real-time inferencing: Immediate sentiment scoring on review submission
- Supervised learning: Comprehend's models are trained on labeled sentiment data
- AWS Managed AI Service: No model training needed, pre-built capability

AI Concepts Covered:
- Task 1.1: NLP, inferencing (real-time), deep learning (transformer models internally)
- Task 1.2: NLP use case, when managed services are appropriate
- Task 1.3: Using managed API services in production
"""

import boto3
from config.settings import settings
from models.schemas import SentimentLabel, SentimentResult


class SentimentService:
    """
    Analyzes sentiment of customer reviews using Amazon Comprehend.

    Amazon Comprehend uses deep learning (neural networks) internally but
    exposes a simple API — demonstrating the "managed API service" deployment
    method where you don't manage the model infrastructure.
    """

    def __init__(self):
        self.client = boto3.client(
            "comprehend",
            region_name=settings.AWS_REGION,
        )

    def analyze_sentiment(self, text: str, language: str = "en") -> SentimentResult:
        """
        Perform real-time sentiment inference on a single review.

        This is REAL-TIME inferencing — the model responds immediately
        (typically <100ms) for each individual request.

        Args:
            text: The review text to analyze (unstructured data)
            language: ISO language code

        Returns:
            SentimentResult with label and confidence scores
        """
        response = self.client.detect_sentiment(
            Text=text,
            LanguageCode=language,
        )

        # Map Comprehend's output to our schema
        sentiment_map = {
            "POSITIVE": SentimentLabel.POSITIVE,
            "NEGATIVE": SentimentLabel.NEGATIVE,
            "NEUTRAL": SentimentLabel.NEUTRAL,
            "MIXED": SentimentLabel.MIXED,
        }

        scores = response["SentimentScore"]
        label = sentiment_map[response["Sentiment"]]

        # Confidence is the score for the predicted label
        confidence = max(scores.values())

        return SentimentResult(
            label=label,
            confidence=confidence,
            scores={
                "positive": scores["Positive"],
                "negative": scores["Negative"],
                "neutral": scores["Neutral"],
                "mixed": scores["Mixed"],
            },
        )

    def batch_analyze_sentiment(self, texts: list[str], language: str = "en") -> list[SentimentResult]:
        """
        Perform BATCH inferencing on multiple reviews at once.

        Batch inferencing is more cost-effective when you have many items
        to process and don't need immediate results. Comprehend supports
        up to 25 documents per batch call.

        This demonstrates the BATCH inference type — processing many items
        in a single API call for efficiency.
        """
        results = []

        # Comprehend batch limit is 25 documents
        batch_size = 25
        for i in range(0, len(texts), batch_size):
            batch = texts[i:i + batch_size]

            response = self.client.batch_detect_sentiment(
                TextList=batch,
                LanguageCode=language,
            )

            for item in response["ResultList"]:
                scores = item["SentimentScore"]
                sentiment_map = {
                    "POSITIVE": SentimentLabel.POSITIVE,
                    "NEGATIVE": SentimentLabel.NEGATIVE,
                    "NEUTRAL": SentimentLabel.NEUTRAL,
                    "MIXED": SentimentLabel.MIXED,
                }

                results.append(SentimentResult(
                    label=sentiment_map[item["Sentiment"]],
                    confidence=max(scores.values()),
                    scores={
                        "positive": scores["Positive"],
                        "negative": scores["Negative"],
                        "neutral": scores["Neutral"],
                        "mixed": scores["Mixed"],
                    },
                ))

        return results

    def extract_key_phrases(self, text: str, language: str = "en") -> list[str]:
        """
        Extract key phrases from review text.

        This is an NLP entity extraction task — identifying important
        noun phrases that represent the main topics discussed.
        """
        response = self.client.detect_key_phrases(
            Text=text,
            LanguageCode=language,
        )

        # Return phrases sorted by confidence score
        phrases = sorted(
            response["KeyPhrases"],
            key=lambda x: x["Score"],
            reverse=True,
        )

        return [phrase["Text"] for phrase in phrases[:10]]

    def detect_language(self, text: str) -> str:
        """
        Detect the language of a review.

        Useful for routing reviews to appropriate translation
        or language-specific models.
        """
        response = self.client.detect_dominant_language(Text=text)
        languages = response["Languages"]

        if languages:
            return languages[0]["LanguageCode"]
        return "en"
