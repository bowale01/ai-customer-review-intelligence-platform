// Package services contains AI/ML service integrations.
//
// Sentiment Analysis Service — Amazon Comprehend Integration
//
// Demonstrates:
//   - NLP (Natural Language Processing): Understanding emotional tone of text
//   - Real-time inferencing: Immediate sentiment scoring on review submission
//   - Supervised learning: Comprehend's models are trained on labeled sentiment data
//   - AWS Managed AI Service: No model training needed, pre-built capability
//
// AI Concepts Covered:
//   - Task 1.1: NLP, inferencing (real-time), deep learning (transformer models internally)
//   - Task 1.2: NLP use case, when managed services are appropriate
//   - Task 1.3: Using managed API services in production
package services

import (
	"context"
	"sort"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/comprehend"
	"github.com/aws/aws-sdk-go-v2/service/comprehend/types"
	"github.com/customer-review-intelligence/backend/models"
)

// SentimentService analyzes sentiment of customer reviews using Amazon Comprehend.
//
// Amazon Comprehend uses deep learning (neural networks) internally but
// exposes a simple API — demonstrating the "managed API service" deployment
// method where you don't manage the model infrastructure.
type SentimentService struct {
	client *comprehend.Client
}

// NewSentimentService creates a new sentiment analysis service.
func NewSentimentService(cfg aws.Config) *SentimentService {
	return &SentimentService{
		client: comprehend.NewFromConfig(cfg),
	}
}

// AnalyzeSentiment performs real-time sentiment inference on a single review.
//
// This is REAL-TIME inferencing — the model responds immediately
// (typically <100ms) for each individual request.
func (s *SentimentService) AnalyzeSentiment(ctx context.Context, text, language string) (*models.SentimentResult, error) {
	if language == "" {
		language = "en"
	}

	lang := types.LanguageCode(language)

	output, err := s.client.DetectSentiment(ctx, &comprehend.DetectSentimentInput{
		Text:         aws.String(text),
		LanguageCode: lang,
	})
	if err != nil {
		return nil, err
	}

	// Map Comprehend's output to our model
	// In AWS SDK v2, SentimentScore fields are *float32 pointers
	label := mapSentimentLabel(output.Sentiment)
	scores := map[string]float64{
		"positive": ptrToFloat64(output.SentimentScore.Positive),
		"negative": ptrToFloat64(output.SentimentScore.Negative),
		"neutral":  ptrToFloat64(output.SentimentScore.Neutral),
		"mixed":    ptrToFloat64(output.SentimentScore.Mixed),
	}

	// Confidence is the highest score among all labels
	confidence := 0.0
	for _, v := range scores {
		if v > confidence {
			confidence = v
		}
	}

	return &models.SentimentResult{
		Label:      label,
		Confidence: confidence,
		Scores:     scores,
	}, nil
}

// BatchAnalyzeSentiment performs BATCH inferencing on multiple reviews at once.
//
// Batch inferencing is more cost-effective when you have many items
// to process and don't need immediate results. Comprehend supports
// up to 25 documents per batch call.
func (s *SentimentService) BatchAnalyzeSentiment(ctx context.Context, texts []string, language string) ([]models.SentimentResult, error) {
	if language == "" {
		language = "en"
	}

	lang := types.LanguageCode(language)
	var results []models.SentimentResult

	// Comprehend batch limit is 25 documents
	batchSize := 25
	for i := 0; i < len(texts); i += batchSize {
		end := i + batchSize
		if end > len(texts) {
			end = len(texts)
		}
		batch := texts[i:end]

		output, err := s.client.BatchDetectSentiment(ctx, &comprehend.BatchDetectSentimentInput{
			TextList:     batch,
			LanguageCode: lang,
		})
		if err != nil {
			return nil, err
		}

		for _, item := range output.ResultList {
			scores := map[string]float64{
				"positive": ptrToFloat64(item.SentimentScore.Positive),
				"negative": ptrToFloat64(item.SentimentScore.Negative),
				"neutral":  ptrToFloat64(item.SentimentScore.Neutral),
				"mixed":    ptrToFloat64(item.SentimentScore.Mixed),
			}

			confidence := 0.0
			for _, v := range scores {
				if v > confidence {
					confidence = v
				}
			}

			results = append(results, models.SentimentResult{
				Label:      mapSentimentLabel(item.Sentiment),
				Confidence: confidence,
				Scores:     scores,
			})
		}
	}

	return results, nil
}

// ExtractKeyPhrases extracts key phrases from review text (NLP entity extraction).
func (s *SentimentService) ExtractKeyPhrases(ctx context.Context, text, language string) ([]string, error) {
	if language == "" {
		language = "en"
	}

	lang := types.LanguageCode(language)

	output, err := s.client.DetectKeyPhrases(ctx, &comprehend.DetectKeyPhrasesInput{
		Text:         aws.String(text),
		LanguageCode: lang,
	})
	if err != nil {
		return nil, err
	}

	// Sort by confidence score (descending)
	phrases := output.KeyPhrases
	sort.Slice(phrases, func(i, j int) bool {
		return ptrToFloat64(phrases[i].Score) > ptrToFloat64(phrases[j].Score)
	})

	// Return top 10 phrases
	result := make([]string, 0, 10)
	for i, phrase := range phrases {
		if i >= 10 {
			break
		}
		if phrase.Text != nil {
			result = append(result, *phrase.Text)
		}
	}

	return result, nil
}

// DetectLanguage detects the dominant language of a review.
func (s *SentimentService) DetectLanguage(ctx context.Context, text string) (string, error) {
	output, err := s.client.DetectDominantLanguage(ctx, &comprehend.DetectDominantLanguageInput{
		Text: aws.String(text),
	})
	if err != nil {
		return "en", err
	}

	if len(output.Languages) > 0 && output.Languages[0].LanguageCode != nil {
		return *output.Languages[0].LanguageCode, nil
	}
	return "en", nil
}

func mapSentimentLabel(sentiment types.SentimentType) models.SentimentLabel {
	switch sentiment {
	case types.SentimentTypePositive:
		return models.SentimentPositive
	case types.SentimentTypeNegative:
		return models.SentimentNegative
	case types.SentimentTypeNeutral:
		return models.SentimentNeutral
	case types.SentimentTypeMixed:
		return models.SentimentMixed
	default:
		return models.SentimentNeutral
	}
}

// ptrToFloat64 safely converts a *float32 pointer to float64.
func ptrToFloat64(p *float32) float64 {
	if p == nil {
		return 0.0
	}
	return float64(*p)
}
