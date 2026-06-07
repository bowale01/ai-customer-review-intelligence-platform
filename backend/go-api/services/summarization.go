// Summarization Service — Amazon Bedrock (Generative AI / LLM) Integration
//
// Demonstrates:
//   - Generative AI: Creating new content (summaries) from existing content (reviews)
//   - Large Language Models (LLMs): Using foundation models for text generation
//   - Foundation Models: Pre-trained models accessed via managed API
//   - Prompt engineering: Crafting effective prompts for desired output
//
// AI Concepts Covered:
//   - Task 1.1: GenAI, LLM, foundation models, deep learning
//   - Task 1.2: When FMs are appropriate (generation tasks, limited training data)
//   - Task 1.3: Managed API service deployment, FM sources (Bedrock marketplace)
package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/customer-review-intelligence/backend/config"
)

// SummarizationService generates summaries using Amazon Bedrock foundation models.
//
// This demonstrates Generative AI — the model creates NEW text (summaries)
// that didn't exist before, based on patterns learned during pre-training
// on billions of text tokens.
//
// Key distinction from traditional ML:
//   - Traditional ML: Classifies/predicts from fixed categories
//   - Generative AI: Creates novel, open-ended text output
type SummarizationService struct {
	client  *bedrockruntime.Client
	modelID string
}

// NewSummarizationService creates a new summarization service.
func NewSummarizationService(cfg aws.Config, appCfg *config.Config) *SummarizationService {
	return &SummarizationService{
		client:  bedrockruntime.NewFromConfig(cfg),
		modelID: appCfg.BedrockModelID,
	}
}

// bedrockRequest is the request body for Claude on Bedrock.
type bedrockRequest struct {
	AnthropicVersion string           `json:"anthropic_version"`
	MaxTokens        int              `json:"max_tokens"`
	Temperature      float64          `json:"temperature"`
	Messages         []bedrockMessage `json:"messages"`
}

type bedrockMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// bedrockResponse is the response from Claude on Bedrock.
type bedrockResponse struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
}

// SummarizeSingleReview generates a concise summary of a single review using an LLM.
//
// This is REAL-TIME generative inference — the LLM generates
// a summary token-by-token in response to our prompt.
func (s *SummarizationService) SummarizeSingleReview(ctx context.Context, reviewText string, maxWords int) (string, error) {
	if maxWords == 0 {
		maxWords = 50
	}

	prompt := fmt.Sprintf(`Summarize the following customer review in %d words or less.
Focus on the key sentiment, main topic, and any specific issues mentioned.
Be factual and concise.

Review: %s

Summary:`, maxWords, reviewText)

	return s.invokeModel(ctx, prompt)
}

// SummarizeMultipleReviews generates an aggregate summary across multiple reviews.
//
// This demonstrates the power of LLMs — they can synthesize
// information from multiple sources into a coherent narrative,
// something traditional ML models cannot do.
func (s *SummarizationService) SummarizeMultipleReviews(ctx context.Context, reviews []string, productName, style string) (string, error) {
	if productName == "" {
		productName = "the product"
	}
	if style == "" {
		style = "concise"
	}

	// Build numbered review list
	var reviewsText strings.Builder
	for i, review := range reviews {
		fmt.Fprintf(&reviewsText, "Review %d: %s\n\n", i+1, review)
	}

	styleInstructions := map[string]string{
		"concise":       "Write a 2-3 sentence summary.",
		"detailed":      "Write a comprehensive paragraph covering all major themes.",
		"bullet_points": "List the top 5 themes as bullet points with brief explanations.",
	}

	instruction, ok := styleInstructions[style]
	if !ok {
		instruction = styleInstructions["concise"]
	}

	prompt := fmt.Sprintf(`You are analyzing customer reviews for %s.
Synthesize the following %d reviews into a single summary.

%s

Include:
- Overall sentiment trend
- Most common praise points
- Most common complaints
- Any notable patterns

Reviews:
%s
Summary:`, productName, len(reviews), instruction, reviewsText.String())

	return s.invokeModel(ctx, prompt)
}

// GenerateResponseSuggestion generates a suggested response to a customer review.
//
// This is a step toward Agentic AI — the model reasons about
// the appropriate response based on context (sentiment, category).
func (s *SummarizationService) GenerateResponseSuggestion(ctx context.Context, reviewText, sentiment, category string) (string, error) {
	prompt := fmt.Sprintf(`You are a customer service representative responding to a product review.
The review has %s sentiment and is about %s.

Guidelines:
- Be empathetic and professional
- Address specific concerns mentioned
- If negative, offer to help resolve the issue
- If positive, thank them and encourage continued engagement
- Keep response under 100 words

Customer Review: %s

Response:`, sentiment, category, reviewText)

	return s.invokeModel(ctx, prompt)
}

// ExtractStructuredInsights uses the LLM to extract structured data from unstructured text.
//
// This demonstrates how GenAI can bridge unstructured → structured data.
func (s *SummarizationService) ExtractStructuredInsights(ctx context.Context, reviewText string) (map[string]interface{}, error) {
	prompt := fmt.Sprintf(`Extract structured information from this customer review.
Return a JSON object with these fields:
- "main_topic": the primary subject of the review
- "pros": list of positive aspects mentioned
- "cons": list of negative aspects mentioned
- "feature_requests": any suggestions for improvement
- "urgency": "low", "medium", or "high" based on tone

Review: %s

JSON:`, reviewText)

	response, err := s.invokeModel(ctx, prompt)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(response), &result); err != nil {
		// If JSON parsing fails, return raw response
		return map[string]interface{}{
			"main_topic":       "unknown",
			"pros":             []string{},
			"cons":             []string{},
			"feature_requests": []string{},
			"urgency":          "low",
			"raw_response":     response,
		}, nil
	}

	return result, nil
}

// invokeModel calls the Bedrock foundation model.
//
// This is the managed API service approach — we don't host the model,
// AWS manages the infrastructure. We pay per token processed.
func (s *SummarizationService) invokeModel(ctx context.Context, prompt string) (string, error) {
	reqBody := bedrockRequest{
		AnthropicVersion: "bedrock-2023-05-31",
		MaxTokens:        1024,
		Temperature:      0.3, // Lower temperature = more focused/deterministic output
		Messages: []bedrockMessage{
			{Role: "user", Content: prompt},
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	output, err := s.client.InvokeModel(ctx, &bedrockruntime.InvokeModelInput{
		ModelId:     aws.String(s.modelID),
		Body:        bodyBytes,
		ContentType: aws.String("application/json"),
		Accept:      aws.String("application/json"),
	})
	if err != nil {
		return "", fmt.Errorf("bedrock invoke failed: %w", err)
	}

	var resp bedrockResponse
	if err := json.Unmarshal(output.Body, &resp); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if len(resp.Content) == 0 {
		return "", fmt.Errorf("empty response from model")
	}

	return resp.Content[0].Text, nil
}
