"""
Fraud Detection Service — Anomaly Detection & Classification

Demonstrates:
- Anomaly Detection: Identifying unusual patterns (unsupervised)
- Binary Classification: Spam vs legitimate (supervised)
- Feature Engineering: Creating meaningful inputs from raw data
- Model explainability: Understanding WHY a review was flagged
- Bias monitoring: Ensuring fair detection across user segments

AI Concepts Covered:
- Task 1.1: Supervised + unsupervised learning, bias, fairness, fit
- Task 1.2: Fraud detection use case, when AI adds value at scale
- Task 1.3: Model evaluation, monitoring, retraining triggers
"""

from datetime import datetime
from typing import Optional

import numpy as np


class FraudDetectionService:
    """
    Detects fake, spam, or fraudulent reviews using multiple AI techniques.

    Combines:
    1. SUPERVISED learning: Trained on known spam examples (labeled data)
    2. UNSUPERVISED learning: Detects anomalies without labels
    3. Rule-based checks: Deterministic rules for obvious cases

    This hybrid approach demonstrates that real-world AI systems often
    combine multiple techniques rather than relying on a single model.

    BIAS CONSIDERATIONS:
    - Must not disproportionately flag reviews from certain demographics
    - Regular fairness audits across user segments
    - Explainable decisions (why was this flagged?)
    """

    def __init__(self):
        # In production: Load trained model from SageMaker endpoint
        self.spam_threshold = 0.7
        self.anomaly_threshold = -0.5

    def analyze_review_for_fraud(self, review_data: dict) -> dict:
        """
        Comprehensive fraud analysis combining multiple signals.

        Feature Engineering: Converting raw review data into meaningful
        numerical features that the model can learn from.

        Features used:
        - Behavioral: How the reviewer typically behaves
        - Textual: Patterns in the review text itself
        - Temporal: Timing patterns
        - Network: Relationships between reviewers
        """
        # Step 1: Feature Engineering
        features = self._engineer_features(review_data)

        # Step 2: Rule-based checks (deterministic, not ML)
        rule_flags = self._apply_rules(review_data)

        # Step 3: ML-based scoring (probabilistic)
        ml_score = self._ml_spam_score(features)

        # Step 4: Anomaly detection (unsupervised)
        anomaly_score = self._anomaly_score(features)

        # Step 5: Combine signals
        combined_score = self._combine_scores(rule_flags, ml_score, anomaly_score)

        # Step 6: Generate explanation (explainability)
        explanation = self._explain_decision(
            features, rule_flags, ml_score, anomaly_score
        )

        return {
            "is_suspicious": combined_score > self.spam_threshold,
            "fraud_score": round(combined_score, 3),
            "ml_score": round(ml_score, 3),
            "anomaly_score": round(anomaly_score, 3),
            "rule_flags": rule_flags,
            "explanation": explanation,
            "risk_level": self._get_risk_level(combined_score),
            "recommended_action": self._get_recommended_action(combined_score),
        }

    def _engineer_features(self, review_data: dict) -> dict:
        """
        Feature Engineering: Transform raw data into model-ready features.

        This is a critical step in the ML pipeline (Data Preparation stage).
        Good features are often more important than complex algorithms.

        Types of features:
        - Numerical: word_count, time_since_purchase
        - Categorical: product_category (one-hot encoded)
        - Derived: rating_deviation (computed from other fields)
        """
        text = review_data.get("body", "")
        rating = review_data.get("rating", 3.0)

        return {
            # Textual features
            "word_count": len(text.split()),
            "avg_word_length": np.mean([len(w) for w in text.split()]) if text else 0,
            "exclamation_count": text.count("!"),
            "caps_ratio": sum(1 for c in text if c.isupper()) / max(len(text), 1),
            "unique_word_ratio": len(set(text.lower().split())) / max(len(text.split()), 1),

            # Behavioral features
            "reviewer_total_reviews": review_data.get("reviewer_review_count", 0),
            "reviewer_avg_rating": review_data.get("reviewer_avg_rating", 3.0),
            "rating_deviation": abs(rating - review_data.get("product_avg_rating", 3.5)),

            # Temporal features
            "hours_since_purchase": review_data.get("hours_since_purchase", 24),
            "reviews_last_24h": review_data.get("reviewer_reviews_last_24h", 0),

            # Rating features
            "is_extreme_rating": 1 if rating in [1.0, 5.0] else 0,
            "rating": rating,
        }

    def _apply_rules(self, review_data: dict) -> list[str]:
        """
        Rule-based checks — deterministic, not ML.

        Sometimes simple rules are better than ML:
        - 100% predictable behavior
        - Easy to explain and audit
        - No training data needed
        - Appropriate for clear-cut cases

        This demonstrates Task 1.2: knowing when AI/ML is NOT needed.
        """
        flags = []
        text = review_data.get("body", "")

        # Rule: Review posted within 1 hour of purchase
        if review_data.get("hours_since_purchase", 24) < 1:
            flags.append("review_posted_too_quickly")

        # Rule: Reviewer posted 10+ reviews in 24 hours
        if review_data.get("reviewer_reviews_last_24h", 0) > 10:
            flags.append("excessive_review_velocity")

        # Rule: Very short review with extreme rating
        if len(text.split()) < 5 and review_data.get("rating", 3) in [1, 5]:
            flags.append("minimal_text_extreme_rating")

        # Rule: Contains known spam patterns
        spam_phrases = ["buy now", "click here", "limited time", "act fast"]
        if any(phrase in text.lower() for phrase in spam_phrases):
            flags.append("contains_spam_phrases")

        return flags

    def _ml_spam_score(self, features: dict) -> float:
        """
        ML-based spam probability (supervised classification).

        In production, this calls a SageMaker endpoint with a trained
        model (Random Forest, XGBoost, or neural network).

        The model was trained on LABELED data:
        - Thousands of reviews manually labeled as spam/legitimate
        - Model learned which feature patterns indicate spam

        This is a simplified simulation for demonstration.
        """
        # Simulated scoring based on feature patterns
        score = 0.0

        # High review velocity is suspicious
        if features["reviews_last_24h"] > 5:
            score += 0.3

        # Very short reviews with extreme ratings
        if features["word_count"] < 10 and features["is_extreme_rating"]:
            score += 0.2

        # High caps ratio suggests fake enthusiasm/anger
        if features["caps_ratio"] > 0.3:
            score += 0.15

        # Low unique word ratio suggests copied text
        if features["unique_word_ratio"] < 0.4:
            score += 0.2

        # Posted too quickly after purchase
        if features["hours_since_purchase"] < 2:
            score += 0.15

        return min(1.0, score)

    def _anomaly_score(self, features: dict) -> float:
        """
        Unsupervised anomaly detection.

        Unlike the supervised model, this doesn't need labeled spam examples.
        It learns what "normal" reviews look like and flags anything unusual.

        Useful for detecting NEW types of fraud that weren't in training data.
        """
        # Simulated anomaly scoring
        # In production: Isolation Forest or Autoencoder on SageMaker
        anomaly_signals = 0

        # Statistical outlier checks
        if features["word_count"] > 500 or features["word_count"] < 3:
            anomaly_signals += 1
        if features["exclamation_count"] > 10:
            anomaly_signals += 1
        if features["reviewer_total_reviews"] > 100:
            anomaly_signals += 1
        if features["rating_deviation"] > 3:
            anomaly_signals += 1

        # Normalize to 0-1 range
        return min(1.0, anomaly_signals / 4.0)

    def _combine_scores(
        self,
        rule_flags: list[str],
        ml_score: float,
        anomaly_score: float,
    ) -> float:
        """
        Combine multiple signals into a final fraud score.

        Ensemble approach: Using multiple models/methods together
        often performs better than any single model alone.
        """
        # Weighted combination
        rule_score = min(1.0, len(rule_flags) * 0.25)

        combined = (
            0.2 * rule_score +      # Rules are simple but reliable
            0.5 * ml_score +         # ML model is primary signal
            0.3 * anomaly_score      # Anomaly catches novel fraud
        )

        return min(1.0, combined)

    def _explain_decision(
        self,
        features: dict,
        rule_flags: list[str],
        ml_score: float,
        anomaly_score: float,
    ) -> list[str]:
        """
        Generate human-readable explanation for the fraud decision.

        EXPLAINABILITY is crucial for:
        - User trust (why was my review flagged?)
        - Regulatory compliance (auditable decisions)
        - Debugging (why is the model wrong?)
        - Bias detection (are explanations fair?)

        This is why traditional ML is sometimes preferred over
        foundation models — it's easier to explain.
        """
        explanations = []

        if rule_flags:
            explanations.append(f"Rule violations: {', '.join(rule_flags)}")

        if ml_score > 0.5:
            explanations.append(f"ML model flagged with {ml_score:.0%} spam probability")

        if anomaly_score > 0.5:
            explanations.append("Review patterns are statistically unusual")

        if features["reviews_last_24h"] > 5:
            explanations.append(f"Reviewer posted {features['reviews_last_24h']} reviews in 24h (unusual velocity)")

        if features["word_count"] < 10:
            explanations.append("Review is unusually short")

        if not explanations:
            explanations.append("No significant fraud indicators detected")

        return explanations

    def _get_risk_level(self, score: float) -> str:
        """Categorize fraud risk level."""
        if score > 0.8:
            return "critical"
        elif score > 0.6:
            return "high"
        elif score > 0.4:
            return "medium"
        elif score > 0.2:
            return "low"
        return "minimal"

    def _get_recommended_action(self, score: float) -> str:
        """Suggest action based on fraud score."""
        if score > 0.8:
            return "auto_remove"
        elif score > 0.6:
            return "human_review_required"
        elif score > 0.4:
            return "flag_for_monitoring"
        return "approve"

    def check_bias(self, predictions: list[dict]) -> dict:
        """
        Check for bias in fraud detection across user segments.

        FAIRNESS monitoring ensures the model doesn't discriminate.
        We check if certain groups are flagged disproportionately.

        This is a critical MLOps responsibility — models can inherit
        biases from training data and amplify them in production.
        """
        # Group predictions by segment
        segments = {}
        for pred in predictions:
            segment = pred.get("user_segment", "unknown")
            if segment not in segments:
                segments[segment] = {"flagged": 0, "total": 0}
            segments[segment]["total"] += 1
            if pred.get("is_suspicious", False):
                segments[segment]["flagged"] += 1

        # Calculate flag rates per segment
        flag_rates = {}
        for segment, counts in segments.items():
            flag_rates[segment] = counts["flagged"] / max(counts["total"], 1)

        # Check for disparate impact (80% rule)
        if flag_rates:
            min_rate = min(flag_rates.values())
            max_rate = max(flag_rates.values())
            disparate_impact = min_rate / max_rate if max_rate > 0 else 1.0
        else:
            disparate_impact = 1.0

        return {
            "flag_rates_by_segment": flag_rates,
            "disparate_impact_ratio": round(disparate_impact, 3),
            "is_fair": disparate_impact >= 0.8,  # 80% rule threshold
            "recommendation": (
                "Model is fair across segments"
                if disparate_impact >= 0.8
                else "ALERT: Potential bias detected — investigate and retrain"
            ),
        }
