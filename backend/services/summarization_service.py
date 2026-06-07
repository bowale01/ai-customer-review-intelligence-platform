"""
Summarization Service — Amazon Bedrock (Generative AI / LLM) Integration

Demonstrates:
- Generative AI: Creating new content (summaries) from existing content (reviews)
- Large Language Models (LLMs): Using foundation models for text generation
- Foundation Models: Pre-trained models accessed via managed API
- Async inferencing: Submit summarization job, poll for results
- Prompt engineering: Crafting effective prompts for desired output

AI Concepts Covered:
- Task 1.1: GenAI, LLM, foundation models, deep learning
- Task 1.2: When FMs are appropriate (generation tasks, limited training data)
- Task 1.3: Managed API service deployment, FM sources (Bedrock marketplace)
"""

import json

import boto3
from config.settings import settings


class SummarizationService:
    """
    Generates summaries of customer reviews using Amazon Bedrock foundation models.

    This demonstrates Generative AI — the model creates NEW text (summaries)
    that didn't exist before, based on patterns learned during pre-training
    on billions of text tokens.

    Key distinction from traditional ML:
    - Traditional ML: Classifies/predicts from fixed categories
    - Generative AI: Creates novel, open-ended text output
    """

    def __init__(self):
        self.client = boto3.client(
            "bedrock-runtime",
            region_name=settings.AWS_REGION,
        )
        self.model_id = settings.BEDROCK_MODEL_ID

    def summarize_single_review(self, review_text: str, max_words: int = 50) -> str:
        """
        Generate a concise summary of a single review using an LLM.

        This is REAL-TIME generative inference — the LLM generates
        a summary token-by-token in response to our prompt.

        Prompt Engineering: We carefully structure the prompt to get
        consistent, useful output from the foundation model.
        """
        prompt = f"""Summarize the following customer review in {max_words} words or less.
Focus on the key sentiment, main topic, and any specific issues mentioned.
Be factual and concise.

Review: {review_text}

Summary:"""

        response = self._invoke_model(prompt)
        return response

    def summarize_multiple_reviews(
        self,
        reviews: list[str],
        product_name: str = "the product",
        style: str = "concise",
    ) -> str:
        """
        Generate an aggregate summary across multiple reviews.

        This demonstrates the power of LLMs — they can synthesize
        information from multiple sources into a coherent narrative,
        something traditional ML models cannot do.

        Few-shot prompting: We provide examples of desired output format
        to guide the model's generation.
        """
        reviews_text = "\n\n".join(
            [f"Review {i+1}: {review}" for i, review in enumerate(reviews)]
        )

        style_instructions = {
            "concise": "Write a 2-3 sentence summary.",
            "detailed": "Write a comprehensive paragraph covering all major themes.",
            "bullet_points": "List the top 5 themes as bullet points with brief explanations.",
        }

        prompt = f"""You are analyzing customer reviews for {product_name}.
Synthesize the following {len(reviews)} reviews into a single summary.

{style_instructions.get(style, style_instructions['concise'])}

Include:
- Overall sentiment trend
- Most common praise points
- Most common complaints
- Any notable patterns

Reviews:
{reviews_text}

Summary:"""

        response = self._invoke_model(prompt)
        return response

    def generate_response_suggestion(
        self,
        review_text: str,
        sentiment: str,
        category: str,
    ) -> str:
        """
        Generate a suggested response to a customer review.

        This is a step toward Agentic AI — the model reasons about
        the appropriate response based on context (sentiment, category)
        and generates a tailored reply.
        """
        prompt = f"""You are a customer service representative responding to a product review.
The review has {sentiment} sentiment and is about {category}.

Guidelines:
- Be empathetic and professional
- Address specific concerns mentioned
- If negative, offer to help resolve the issue
- If positive, thank them and encourage continued engagement
- Keep response under 100 words

Customer Review: {review_text}

Response:"""

        response = self._invoke_model(prompt)
        return response

    def extract_structured_insights(self, review_text: str) -> dict:
        """
        Use the LLM to extract structured data from unstructured text.

        This demonstrates how GenAI can bridge unstructured → structured data,
        a key capability that traditional NLP often struggles with for
        complex extraction tasks.
        """
        prompt = f"""Extract structured information from this customer review.
Return a JSON object with these fields:
- "main_topic": the primary subject of the review
- "pros": list of positive aspects mentioned
- "cons": list of negative aspects mentioned
- "feature_requests": any suggestions for improvement
- "urgency": "low", "medium", or "high" based on tone

Review: {review_text}

JSON:"""

        response = self._invoke_model(prompt)

        try:
            return json.loads(response)
        except json.JSONDecodeError:
            return {
                "main_topic": "unknown",
                "pros": [],
                "cons": [],
                "feature_requests": [],
                "urgency": "low",
                "raw_response": response,
            }

    def _invoke_model(self, prompt: str) -> str:
        """
        Invoke the Bedrock foundation model.

        This is the managed API service approach — we don't host the model,
        AWS manages the infrastructure. We pay per token processed.
        """
        body = json.dumps({
            "anthropic_version": "bedrock-2023-05-31",
            "max_tokens": 1024,
            "temperature": 0.3,  # Lower temperature = more focused/deterministic output
            "messages": [
                {
                    "role": "user",
                    "content": prompt,
                }
            ],
        })

        response = self.client.invoke_model(
            modelId=self.model_id,
            body=body,
            contentType="application/json",
            accept="application/json",
        )

        response_body = json.loads(response["body"].read())
        return response_body["content"][0]["text"]
