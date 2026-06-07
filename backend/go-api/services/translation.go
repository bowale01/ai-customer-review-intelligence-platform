// Translation Service — Amazon Translate Integration
//
// Demonstrates:
//   - NLP: Machine translation as a language understanding task
//   - Deep Learning: Neural machine translation uses encoder-decoder architectures
//   - Managed AI Service: Pre-built capability, no training needed
//   - Real-time inferencing: Instant translation on demand
//
// AI Concepts Covered:
//   - Task 1.1: NLP, deep learning (sequence-to-sequence models)
//   - Task 1.2: Multilingual support use case
//   - Task 1.3: Managed API service in production
package services

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/translate"
)

// TranslationResult holds the output of a translation operation.
type TranslationResult struct {
	TranslatedText string `json:"translated_text"`
	SourceLanguage string `json:"source_language"`
	TargetLanguage string `json:"target_language"`
}

// TranslationService provides multilingual support using Amazon Translate.
//
// Amazon Translate uses neural machine translation (NMT) — a deep learning
// approach that translates entire sentences at once rather than word-by-word,
// producing more natural translations.
type TranslationService struct {
	client *translate.Client
}

// NewTranslationService creates a new translation service.
func NewTranslationService(cfg aws.Config) *TranslationService {
	return &TranslationService{
		client: translate.NewFromConfig(cfg),
	}
}

// TranslateText translates review text between languages.
//
// Real-time inferencing — translation happens immediately.
// The neural model processes the entire sentence context
// to produce natural-sounding output.
func (t *TranslationService) TranslateText(ctx context.Context, text, sourceLang, targetLang string) (*TranslationResult, error) {
	if sourceLang == "" {
		sourceLang = "auto"
	}
	if targetLang == "" {
		targetLang = "en"
	}

	output, err := t.client.TranslateText(ctx, &translate.TranslateTextInput{
		Text:               aws.String(text),
		SourceLanguageCode: aws.String(sourceLang),
		TargetLanguageCode: aws.String(targetLang),
	})
	if err != nil {
		return nil, err
	}

	return &TranslationResult{
		TranslatedText: aws.ToString(output.TranslatedText),
		SourceLanguage: aws.ToString(output.SourceLanguageCode),
		TargetLanguage: aws.ToString(output.TargetLanguageCode),
	}, nil
}

// TranslateReviewsForAnalysis translates multiple reviews to a common language.
//
// This preprocessing step ensures all reviews can be analyzed by
// English-trained models regardless of original language.
func (t *TranslationService) TranslateReviewsForAnalysis(ctx context.Context, reviews []map[string]string, targetLang string) ([]map[string]string, error) {
	if targetLang == "" {
		targetLang = "en"
	}

	translated := make([]map[string]string, 0, len(reviews))

	for _, review := range reviews {
		lang := review["language"]
		if lang == "" {
			lang = "en"
		}

		if lang != targetLang {
			result, err := t.TranslateText(ctx, review["body"], lang, targetLang)
			if err != nil {
				// On translation failure, keep original
				review["was_translated"] = "false"
				translated = append(translated, review)
				continue
			}

			review["original_body"] = review["body"]
			review["body"] = result.TranslatedText
			review["was_translated"] = "true"
			review["original_language"] = result.SourceLanguage
		} else {
			review["was_translated"] = "false"
		}

		translated = append(translated, review)
	}

	return translated, nil
}
