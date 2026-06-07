"""
Clustering Service — Unsupervised Learning with Amazon SageMaker AI

Demonstrates:
- Unsupervised Learning: Finding patterns without labeled data
- Clustering: Grouping similar reviews by topic automatically
- Neural Networks: Using embeddings from deep learning models
- Batch inferencing: Processing all reviews periodically
- Amazon SageMaker AI: Custom model training and deployment

AI Concepts Covered:
- Task 1.1: Unsupervised learning, algorithms (K-Means), neural networks (embeddings)
- Task 1.2: Clustering use case, when traditional ML is appropriate
- Task 1.3: SageMaker training pipeline, model deployment, MLOps
"""

import json
from typing import Optional

import boto3
import numpy as np
from config.settings import settings
from models.schemas import ClusterResult


class ClusteringService:
    """
    Groups customer reviews into topic clusters using unsupervised learning.

    Unsupervised Learning means:
    - We DON'T tell the model what categories exist
    - The algorithm DISCOVERS natural groupings in the data
    - No labeled training data required

    Pipeline:
    1. Convert review text → numerical embeddings (deep learning)
    2. Apply K-Means clustering algorithm to group similar embeddings
    3. Label clusters based on common keywords (post-processing)
    """

    def __init__(self):
        self.bedrock_client = boto3.client(
            "bedrock-runtime",
            region_name=settings.AWS_REGION,
        )
        self.sagemaker_client = boto3.client(
            "sagemaker-runtime",
            region_name=settings.AWS_REGION,
        )
        self.embedding_model_id = settings.BEDROCK_EMBEDDING_MODEL_ID

    def get_text_embedding(self, text: str) -> list[float]:
        """
        Convert text into a numerical vector (embedding) using a neural network.

        Embeddings are dense vector representations where semantically similar
        texts are close together in vector space. This is the foundation for
        clustering — we need numerical representations to compute distances.

        This uses a deep learning model (Titan Embeddings) that has learned
        to map text to meaningful vector spaces through pre-training on
        massive text corpora.
        """
        body = json.dumps({
            "inputText": text[:8000],  # Titan embedding model token limit
        })

        response = self.bedrock_client.invoke_model(
            modelId=self.embedding_model_id,
            body=body,
            contentType="application/json",
            accept="application/json",
        )

        response_body = json.loads(response["body"].read())
        return response_body["embedding"]

    def get_batch_embeddings(self, texts: list[str]) -> list[list[float]]:
        """
        Generate embeddings for multiple reviews (batch processing).

        In production, this would use SageMaker Batch Transform for
        cost-effective processing of large datasets.
        """
        embeddings = []
        for text in texts:
            embedding = self.get_text_embedding(text)
            embeddings.append(embedding)
        return embeddings

    def cluster_reviews(
        self,
        review_texts: list[str],
        review_ids: list[str],
        n_clusters: int = 6,
    ) -> list[ClusterResult]:
        """
        Perform K-Means clustering on review embeddings.

        K-Means Algorithm:
        1. Initialize K cluster centers randomly
        2. Assign each review to nearest cluster center
        3. Recalculate cluster centers as mean of assigned reviews
        4. Repeat steps 2-3 until convergence

        This is UNSUPERVISED — we don't tell it what topics exist.
        The algorithm discovers natural groupings based on semantic similarity.

        In production, this runs as a SageMaker Training Job using the
        built-in K-Means algorithm on the full dataset.
        """
        from sklearn.cluster import KMeans

        # Step 1: Convert text to embeddings (deep learning)
        embeddings = self.get_batch_embeddings(review_texts)
        embeddings_array = np.array(embeddings)

        # Step 2: Apply K-Means clustering (unsupervised algorithm)
        kmeans = KMeans(
            n_clusters=n_clusters,
            random_state=42,  # Reproducibility for MLOps
            n_init=10,
        )
        cluster_labels = kmeans.fit_predict(embeddings_array)

        # Step 3: Analyze clusters and generate labels
        results = []
        for cluster_id in range(n_clusters):
            cluster_mask = cluster_labels == cluster_id
            cluster_review_ids = [
                review_ids[i] for i, is_member in enumerate(cluster_mask) if is_member
            ]
            cluster_texts = [
                review_texts[i] for i, is_member in enumerate(cluster_mask) if is_member
            ]

            # Generate cluster label from common words
            cluster_label = self._generate_cluster_label(cluster_texts)
            top_keywords = self._extract_top_keywords(cluster_texts)

            results.append(ClusterResult(
                cluster_id=cluster_id,
                cluster_label=cluster_label,
                review_count=len(cluster_review_ids),
                top_keywords=top_keywords,
                average_sentiment=0.0,  # Would be filled by sentiment service
                representative_reviews=cluster_review_ids[:5],
            ))

        return results

    def find_anomalies(
        self,
        review_texts: list[str],
        review_ids: list[str],
        contamination: float = 0.05,
    ) -> list[str]:
        """
        Detect anomalous reviews using unsupervised anomaly detection.

        Anomaly detection is a form of unsupervised learning that identifies
        data points that don't fit the normal patterns — useful for
        fraud/spam detection without needing labeled fraud examples.

        This demonstrates that unsupervised learning can be used for
        DETECTION tasks, not just clustering.
        """
        from sklearn.ensemble import IsolationForest

        embeddings = self.get_batch_embeddings(review_texts)
        embeddings_array = np.array(embeddings)

        # Isolation Forest: unsupervised anomaly detection algorithm
        iso_forest = IsolationForest(
            contamination=contamination,  # Expected fraction of anomalies
            random_state=42,
        )
        predictions = iso_forest.fit_predict(embeddings_array)

        # -1 = anomaly, 1 = normal
        anomaly_ids = [
            review_ids[i] for i, pred in enumerate(predictions) if pred == -1
        ]

        return anomaly_ids

    def _generate_cluster_label(self, texts: list[str]) -> str:
        """Generate a human-readable label for a cluster based on content."""
        # In production, this would use an LLM to generate meaningful labels
        # For now, use simple keyword frequency
        from collections import Counter

        words = []
        for text in texts:
            words.extend(text.lower().split())

        # Filter common stop words
        stop_words = {"the", "a", "an", "is", "was", "are", "were", "it", "this", "that", "i", "my", "and", "or", "but"}
        meaningful_words = [w for w in words if w not in stop_words and len(w) > 3]

        if not meaningful_words:
            return "General"

        most_common = Counter(meaningful_words).most_common(3)
        return " / ".join([word for word, _ in most_common])

    def _extract_top_keywords(self, texts: list[str], top_n: int = 10) -> list[str]:
        """Extract the most representative keywords from a cluster."""
        from collections import Counter

        words = []
        for text in texts:
            words.extend(text.lower().split())

        stop_words = {"the", "a", "an", "is", "was", "are", "were", "it", "this", "that", "i", "my", "and", "or", "but", "to", "of", "in", "for"}
        meaningful_words = [w for w in words if w not in stop_words and len(w) > 3]

        return [word for word, _ in Counter(meaningful_words).most_common(top_n)]
