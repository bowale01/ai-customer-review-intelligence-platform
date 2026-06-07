"""
Classification Service — Supervised Learning with Amazon SageMaker AI

Demonstrates:
- Supervised Learning: Training models on labeled data
- Classification: Predicting discrete categories
- Regression: Predicting continuous values (star ratings)
- Model training and deployment lifecycle
- Traditional ML vs Foundation Models decision

AI Concepts Covered:
- Task 1.1: Supervised learning, classification, regression, algorithms, training/inferencing
- Task 1.2: When traditional ML is appropriate (explainability, regulatory, cost)
- Task 1.3: SageMaker training, endpoints, model evaluation metrics
"""

import json
from typing import Optional

import boto3
import numpy as np
from config.settings import settings
from models.schemas import ModelMetrics, ReviewCategory


class ClassificationService:
    """
    Classifies reviews into categories using supervised learning.

    Supervised Learning means:
    - We PROVIDE labeled training data (review → known category)
    - The model LEARNS the mapping from features to labels
    - It can then PREDICT labels for new, unseen reviews

    Why Traditional ML here instead of Foundation Models:
    1. Explainability: We can explain WHY a review was classified a certain way
    2. Cost: Much cheaper per prediction than LLM token-based pricing
    3. Latency: Faster inference (single forward pass vs token generation)
    4. Regulatory: Auditable decision process for compliance
    """

    def __init__(self):
        self.sagemaker_client = boto3.client(
            "sagemaker-runtime",
            region_name=settings.AWS_REGION,
        )
        self.endpoint_name = settings.SAGEMAKER_ENDPOINT_CLASSIFICATION

    def classify_review(self, features: dict) -> dict:
        """
        Classify a single review into a category (REAL-TIME inference).

        This calls a SageMaker hosted endpoint — a managed, auto-scaling
        inference service that runs our trained model.

        Classification is appropriate when:
        - Output is one of N discrete categories
        - You have labeled training data
        - You need fast, cheap predictions
        - Explainability matters
        """
        payload = json.dumps(features)

        response = self.sagemaker_client.invoke_endpoint(
            EndpointName=self.endpoint_name,
            ContentType="application/json",
            Body=payload,
        )

        result = json.loads(response["Body"].read())

        return {
            "predicted_category": result["predicted_label"],
            "confidence": result["probability"],
            "all_probabilities": result.get("probabilities", {}),
        }

    def predict_star_rating(self, features: dict) -> dict:
        """
        Predict the star rating using REGRESSION (continuous output).

        Regression vs Classification:
        - Classification: "Is this positive or negative?" → discrete label
        - Regression: "What rating would this reviewer give?" → continuous number

        This demonstrates that the same review data can be used for
        different ML tasks depending on what you're predicting.
        """
        payload = json.dumps({**features, "task": "regression"})

        response = self.sagemaker_client.invoke_endpoint(
            EndpointName=self.endpoint_name,
            ContentType="application/json",
            Body=payload,
        )

        result = json.loads(response["Body"].read())

        return {
            "predicted_rating": round(result["predicted_value"], 1),
            "confidence_interval": {
                "lower": result.get("lower_bound", 0),
                "upper": result.get("upper_bound", 5),
            },
        }

    def detect_spam(self, review_features: dict) -> dict:
        """
        Binary classification: Is this review spam/fake or legitimate?

        Binary Classification = exactly 2 classes (spam vs not-spam).
        This is a common fraud detection use case.

        Features that indicate spam:
        - Review posted within minutes of purchase
        - Reviewer has posted many reviews in short time
        - Text is very generic or copied from other reviews
        - Rating is extreme (1 or 5) with minimal text
        """
        # Feature engineering for spam detection
        engineered_features = {
            "text_length": review_features.get("text_length", 0),
            "time_since_purchase_hours": review_features.get("time_since_purchase", 0),
            "reviewer_total_reviews": review_features.get("reviewer_review_count", 0),
            "reviewer_avg_rating": review_features.get("reviewer_avg_rating", 3.0),
            "contains_generic_phrases": review_features.get("generic_phrase_count", 0),
            "rating_deviation_from_mean": review_features.get("rating_deviation", 0),
            "task": "binary_classification",
        }

        payload = json.dumps(engineered_features)

        response = self.sagemaker_client.invoke_endpoint(
            EndpointName=self.endpoint_name,
            ContentType="application/json",
            Body=payload,
        )

        result = json.loads(response["Body"].read())

        return {
            "is_spam": result["predicted_label"] == "spam",
            "spam_probability": result["probability"],
            "risk_factors": result.get("feature_importance", []),
        }

    def evaluate_model(
        self,
        test_predictions: list[str],
        test_actuals: list[str],
        model_name: str = "review-classifier",
        model_version: str = "1.0",
    ) -> ModelMetrics:
        """
        Evaluate model performance using standard ML metrics.

        This is the MODEL EVALUATION stage of the ML lifecycle.

        Key Metrics Explained:
        - Accuracy: What % of all predictions are correct?
          Formula: (True Positives + True Negatives) / Total

        - Precision: Of items predicted as positive, what % actually are?
          Formula: True Positives / (True Positives + False Positives)
          "When the model says spam, how often is it right?"

        - Recall: Of all actual positives, what % did we find?
          Formula: True Positives / (True Positives + False Negatives)
          "Of all actual spam, how much did we catch?"

        - F1 Score: Harmonic mean of precision and recall
          Formula: 2 * (Precision * Recall) / (Precision + Recall)
          Balances the tradeoff between precision and recall

        Why both Precision AND Recall matter:
        - High precision, low recall: Rarely flags spam, but when it does, it's right
        - Low precision, high recall: Catches all spam, but also flags legitimate reviews
        - F1 balances both — useful when you need both to be good
        """
        from sklearn.metrics import (
            accuracy_score,
            confusion_matrix,
            f1_score,
            precision_score,
            recall_score,
        )

        accuracy = accuracy_score(test_actuals, test_predictions)
        precision = precision_score(test_actuals, test_predictions, average="weighted")
        recall = recall_score(test_actuals, test_predictions, average="weighted")
        f1 = f1_score(test_actuals, test_predictions, average="weighted")
        cm = confusion_matrix(test_actuals, test_predictions).tolist()

        return ModelMetrics(
            model_name=model_name,
            model_version=model_version,
            accuracy=accuracy,
            precision=precision,
            recall=recall,
            f1_score=f1,
            confusion_matrix=cm,
            dataset_size=len(test_actuals),
        )

    def should_retrain(self, current_metrics: ModelMetrics) -> bool:
        """
        Determine if the model needs retraining based on performance.

        This is part of MODEL MONITORING in the MLOps lifecycle.
        When metrics drop below thresholds, trigger retraining.

        Retraining triggers:
        - F1 score drops below threshold (model degradation)
        - Data drift detected (incoming data differs from training data)
        - Scheduled retraining (monthly refresh)
        """
        return current_metrics.f1_score < settings.RETRAINING_THRESHOLD_F1
