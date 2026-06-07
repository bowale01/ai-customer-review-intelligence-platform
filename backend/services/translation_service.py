"""
Translation Service — Amazon Translate Integration

Demonstrates:
- NLP: Machine translation as a language understanding task
- Deep Learning: Neural machine translation uses encoder-decoder architectures
- Managed AI Service: Pre-built capability, no training needed
- Real-time inferencing: Instant translation on demand

AI Concepts Covered:
- Task 1.1: NLP, deep learning (sequence-to-sequence models)
- Task 1.2: Multilingual support use case
- Task 1.3: Managed API service in production
"""

import boto3
from config.settings import settings


class TranslationService:
    """
    Provides multilingual support for the review platform using Amazon Translate.

    Amazon Translate uses neural machine translation (NMT) — a deep learning
    approach that translates entire sentences at once rather than word-by-word,
    producing more natural translations.

    This enables the platform to:
    - Analyze reviews in any language
    - Present insights in the user's preferred language
    - Support global product teams
    """

    def __init__(self):
        self.client = boto3.client(
            "translate",
            region_name=settings.AWS_REGION,
        )

    def translate_text(
        self,
        text: str,
        source_language: str = "auto",
        target_language: str = "en",
    ) -> dict:
        """
        Translate review text between languages.

        Real-time inferencing — translation happens immediately.
        The neural model processes the entire sentence context
        to produce natural-sounding output.
        """
        response = self.client.translate_text(
            Text=text,
            SourceLanguageCode=source_language,
            TargetLanguageCode=target_language,
        )

        return {
            "translated_text": response["TranslatedText"],
            "source_language": response["SourceLanguageCode"],
            "target_language": response["TargetLanguageCode"],
        }

    def translate_reviews_for_analysis(
        self,
        reviews: list[dict],
        target_language: str = "en",
    ) -> list[dict]:
        """
        Translate multiple reviews to a common language for unified analysis.

        This preprocessing step ensures all reviews can be analyzed by
        English-trained models regardless of original language.
        """
        translated_reviews = []

        for review in reviews:
            if review.get("language", "en") != target_language:
                result = self.translate_text(
                    text=review["body"],
                    source_language=review.get("language", "auto"),
                    target_language=target_language,
                )
                translated_reviews.append({
                    **review,
                    "original_body": review["body"],
                    "body": result["translated_text"],
                    "was_translated": True,
                    "original_language": result["source_language"],
                })
            else:
                translated_reviews.append({
                    **review,
                    "was_translated": False,
                })

        return translated_reviews
