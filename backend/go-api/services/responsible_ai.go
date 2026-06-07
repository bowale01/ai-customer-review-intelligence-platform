// Responsible AI Service (Domain 4)
//
// Covers all Domain 4 objectives:
//   - Bias detection and fairness monitoring
//   - Explainability and transparency
//   - Guardrails for safe AI outputs
//   - Hallucination detection
//   - Human-centered design
//
// AWS Services: SageMaker Clarify, Bedrock Guardrails, SageMaker Model Cards,
//               Amazon A2I (Augmented AI), SageMaker Model Monitor
//
// Exam Concepts Covered:
//   - Domain 4.1: Bias, fairness, inclusivity, robustness, safety, veracity
//   - Domain 4.1: Amazon Bedrock Guardrails
//   - Domain 4.2: Transparent and explainable models
//   - Domain 4.2: SageMaker Model Cards, SageMaker Clarify
package services

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// BiasReport holds the results of a bias analysis.
//
// Domain 4.1: Bias detection across demographic groups
// Domain 4.1: SageMaker Clarify for bias detection
type BiasReport struct {
	OverallFairness    bool               `json:"overall_fairness"`
	DisparateImpact    float64            `json:"disparate_impact_ratio"`
	GroupMetrics       map[string]float64 `json:"group_flag_rates"`
	BiasedGroups       []string           `json:"biased_groups"`
	Recommendation     string             `json:"recommendation"`
	// 80% rule: disparate impact ratio >= 0.8 is considered fair
	FairnessThreshold  float64            `json:"fairness_threshold"`
	AnalyzedAt         string             `json:"analyzed_at"`
}

// ModelCard documents a model for transparency.
//
// Domain 4.2: SageMaker Model Cards — transparency documentation
// A Model Card answers: What does this model do? How was it trained?
// What are its limitations? Who should use it?
type ModelCard struct {
	ModelName          string            `json:"model_name"`
	Version            string            `json:"version"`
	Description        string            `json:"description"`
	IntendedUse        string            `json:"intended_use"`
	OutOfScopeUse      string            `json:"out_of_scope_use"`
	TrainingData       string            `json:"training_data"`
	EvaluationData     string            `json:"evaluation_data"`
	Metrics            map[string]float64 `json:"metrics"`
	EthicalConsiderations string         `json:"ethical_considerations"`
	Limitations        []string          `json:"limitations"`
	Caveats            []string          `json:"caveats"`
	CreatedAt          string            `json:"created_at"`
}

// ExplainabilityReport shows WHY a model made a prediction.
//
// Domain 4.2: Explainable AI — understanding model decisions
// Domain 4.2: SageMaker Clarify for feature importance (SHAP values)
// Transparent models: decision trees, linear regression (easy to explain)
// Black-box models: deep neural networks, LLMs (hard to explain)
type ExplainabilityReport struct {
	Prediction       string             `json:"prediction"`
	Confidence       float64            `json:"confidence"`
	FeatureImportance map[string]float64 `json:"feature_importance"`
	TopFactors       []string           `json:"top_factors"`
	// Is this model explainable or a black box?
	ModelType        string             `json:"model_type"` // "transparent" or "black_box"
	ExplainabilityMethod string         `json:"explainability_method"` // SHAP, LIME, etc.
	HumanReadable    string             `json:"human_readable_explanation"`
}

// GuardrailResult shows the output of content safety checks.
//
// Domain 4.1: Amazon Bedrock Guardrails
// Domain 5.1: Output filtering and validation
type GuardrailResult struct {
	InputSafe        bool     `json:"input_safe"`
	OutputSafe       bool     `json:"output_safe"`
	ToxicityScore    float64  `json:"toxicity_score"`
	PIIDetected      bool     `json:"pii_detected"`
	PIITypes         []string `json:"pii_types"`
	TopicsBlocked    []string `json:"topics_blocked"`
	Action           string   `json:"action"` // allow, block, redact
	RedactedContent  string   `json:"redacted_content,omitempty"`
}

// ResponsibleAIService implements Domain 4 concepts.
type ResponsibleAIService struct{}

// NewResponsibleAIService creates the service.
func NewResponsibleAIService() *ResponsibleAIService {
	return &ResponsibleAIService{}
}

// AnalyzeBias checks for unfair treatment across user segments.
//
// Domain 4.1: Bias detection, fairness, demographic groups
// Domain 4.1: SageMaker Clarify, subgroup analysis
//
// The 80% Rule (Disparate Impact):
//   If the least-favored group's rate / most-favored group's rate < 0.8
//   → Potential discrimination detected
func (r *ResponsibleAIService) AnalyzeBias(predictions []map[string]interface{}) *BiasReport {
	// Group predictions by segment
	groupRates := make(map[string]struct{ flagged, total int })

	for _, pred := range predictions {
		segment, ok := pred["user_segment"].(string)
		if !ok || segment == "" {
			segment = "unknown"
		}
		entry := groupRates[segment]
		entry.total++
		if flagged, ok := pred["is_suspicious"].(bool); ok && flagged {
			entry.flagged++
		}
		groupRates[segment] = entry
	}

	// Calculate flag rates per group
	flagRates := make(map[string]float64)
	for segment, counts := range groupRates {
		if counts.total > 0 {
			flagRates[segment] = float64(counts.flagged) / float64(counts.total)
		}
	}

	// Find min and max rates
	minRate, maxRate := math.MaxFloat64, 0.0
	for _, rate := range flagRates {
		if rate < minRate {
			minRate = rate
		}
		if rate > maxRate {
			maxRate = rate
		}
	}

	disparateImpact := 1.0
	if maxRate > 0 {
		disparateImpact = minRate / maxRate
	}

	// Identify biased groups (flagged at >2x the average rate)
	avgRate := 0.0
	for _, r := range flagRates {
		avgRate += r
	}
	if len(flagRates) > 0 {
		avgRate /= float64(len(flagRates))
	}

	var biasedGroups []string
	for segment, rate := range flagRates {
		if avgRate > 0 && rate > avgRate*2 {
			biasedGroups = append(biasedGroups, segment)
		}
	}

	isFair := disparateImpact >= 0.8
	recommendation := "Model appears fair across analyzed segments."
	if !isFair {
		recommendation = "ALERT: Disparate impact detected. Investigate training data for bias. Consider resampling or reweighting. Run SageMaker Clarify bias report."
	}

	return &BiasReport{
		OverallFairness:   isFair,
		DisparateImpact:   math.Round(disparateImpact*1000) / 1000,
		GroupMetrics:      flagRates,
		BiasedGroups:      biasedGroups,
		Recommendation:    recommendation,
		FairnessThreshold: 0.8,
		AnalyzedAt:        time.Now().UTC().Format(time.RFC3339),
	}
}

// GenerateModelCard creates a transparency document for a model.
//
// Domain 4.2: Model Cards for transparency
// Domain 4.2: SageMaker Model Cards
// Answers: What is this model? What are its limitations? Is it safe to use?
func (r *ResponsibleAIService) GenerateModelCard(modelName string) *ModelCard {
	cards := map[string]*ModelCard{
		"sentiment-classifier": {
			ModelName:   "Review Sentiment Classifier",
			Version:     "1.2.0",
			Description: "Classifies customer review text into POSITIVE, NEGATIVE, NEUTRAL, or MIXED sentiment categories.",
			IntendedUse: "Automated sentiment analysis of English-language product reviews for business intelligence dashboards.",
			OutOfScopeUse: "Not intended for: medical/legal decisions, non-English text without translation, real-time safety-critical systems.",
			TrainingData: "500,000 Amazon product reviews (2018-2023), balanced across sentiment classes. English only.",
			EvaluationData: "50,000 held-out reviews, stratified by product category and rating.",
			Metrics: map[string]float64{
				"accuracy":  0.94,
				"precision": 0.92,
				"recall":    0.91,
				"f1_score":  0.915,
			},
			EthicalConsiderations: "Model may perform worse on reviews containing sarcasm, cultural idioms, or non-standard English. Regular bias audits recommended.",
			Limitations: []string{
				"Accuracy drops to ~78% on sarcastic reviews",
				"May misclassify reviews mixing multiple languages",
				"Performance degrades on very short reviews (<5 words)",
				"Not validated on reviews from non-Western markets",
			},
			Caveats: []string{
				"Retrain every 90 days to account for language drift",
				"Monitor for demographic bias quarterly",
			},
			CreatedAt: "2024-11-01",
		},
		"spam-detector": {
			ModelName:   "Review Spam/Fraud Detector",
			Version:     "2.1.0",
			Description: "Binary classifier that identifies fake, spam, or fraudulent product reviews.",
			IntendedUse: "Automated flagging of suspicious reviews for human review queue.",
			OutOfScopeUse: "Not for automated deletion without human review. Not for legal proceedings without additional evidence.",
			TrainingData: "200,000 reviews (50% confirmed spam, 50% legitimate), labeled by human annotators.",
			EvaluationData: "20,000 held-out reviews with confirmed labels.",
			Metrics: map[string]float64{
				"accuracy":  0.97,
				"precision": 0.95,
				"recall":    0.89,
				"f1_score":  0.92,
			},
			EthicalConsiderations: "False positives (legitimate reviews flagged as spam) harm genuine customers. All flagged reviews should have human review option. Monitor for bias against non-native English speakers.",
			Limitations: []string{
				"11% of actual spam is missed (recall = 0.89)",
				"May over-flag short reviews from new accounts",
				"Adversarial spammers can adapt to evade detection",
			},
			Caveats: []string{
				"Never auto-delete — always route to human review",
				"Provide appeal mechanism for flagged reviewers",
			},
			CreatedAt: "2024-10-28",
		},
	}

	if card, ok := cards[modelName]; ok {
		return card
	}

	return &ModelCard{
		ModelName:   modelName,
		Version:     "unknown",
		Description: "Model card not yet created for this model.",
		Limitations: []string{"Documentation pending"},
		CreatedAt:   time.Now().UTC().Format("2006-01-02"),
	}
}

// ExplainPrediction generates a human-readable explanation for a prediction.
//
// Domain 4.2: Explainable AI, human-centered design
// Domain 4.2: SHAP values (SageMaker Clarify uses SHAP)
//
// Transparent models (decision trees, linear regression):
//   → Can show exact rules that led to prediction
// Black-box models (neural networks, LLMs):
//   → Need post-hoc methods like SHAP or LIME to approximate explanations
func (r *ResponsibleAIService) ExplainPrediction(reviewFeatures map[string]interface{}, prediction string) *ExplainabilityReport {
	// Simulate SHAP-style feature importance
	// In production: SageMaker Clarify computes actual SHAP values
	featureImportance := map[string]float64{}
	topFactors := []string{}

	wordCount, _ := reviewFeatures["word_count"].(float64)
	spamScore, _ := reviewFeatures["spam_score"].(float64)
	rating, _ := reviewFeatures["rating"].(float64)
	reviewVelocity, _ := reviewFeatures["reviews_last_24h"].(float64)

	if wordCount < 10 {
		featureImportance["word_count"] = 0.35
		topFactors = append(topFactors, fmt.Sprintf("Very short review (%v words) — common spam pattern", wordCount))
	}
	if reviewVelocity > 5 {
		featureImportance["review_velocity"] = 0.40
		topFactors = append(topFactors, fmt.Sprintf("Posted %v reviews in 24h — unusual velocity", reviewVelocity))
	}
	if rating == 1 || rating == 5 {
		featureImportance["extreme_rating"] = 0.15
		topFactors = append(topFactors, "Extreme rating (1 or 5 stars) with minimal text")
	}
	if spamScore > 0.5 {
		featureImportance["spam_score"] = 0.10
		topFactors = append(topFactors, fmt.Sprintf("ML spam model score: %.0f%%", spamScore*100))
	}

	if len(topFactors) == 0 {
		topFactors = []string{"No strong spam indicators detected"}
		featureImportance["baseline"] = 0.05
	}

	humanReadable := fmt.Sprintf(
		"Prediction: %s. Key reasons: %s",
		prediction,
		strings.Join(topFactors, "; "),
	)

	return &ExplainabilityReport{
		Prediction:           prediction,
		Confidence:           spamScore,
		FeatureImportance:    featureImportance,
		TopFactors:           topFactors,
		ModelType:            "transparent",
		ExplainabilityMethod: "SHAP (simulated — use SageMaker Clarify in production)",
		HumanReadable:        humanReadable,
	}
}

// ApplyGuardrails checks content for safety issues.
//
// Domain 4.1: Amazon Bedrock Guardrails
// Domain 5.1: Output filtering, PII detection, toxicity
// Domain 5.1: Amazon Macie for PII detection
func (r *ResponsibleAIService) ApplyGuardrails(content string) *GuardrailResult {
	result := &GuardrailResult{
		InputSafe:     true,
		OutputSafe:    true,
		ToxicityScore: 0.0,
		PIIDetected:   false,
		PIITypes:      []string{},
		TopicsBlocked: []string{},
		Action:        "allow",
	}

	contentLower := strings.ToLower(content)

	// Check for PII (Domain 5.1 — Amazon Macie detects PII in S3)
	piiPatterns := map[string][]string{
		"email":        {"@gmail.com", "@yahoo.com", "@hotmail.com", "@outlook.com"},
		"phone":        {"555-", "800-", "+1-"},
		"credit_card":  {"visa", "mastercard", "4111", "5500"},
		"ssn_pattern":  {"xxx-xx-", "social security"},
	}

	for piiType, patterns := range piiPatterns {
		for _, pattern := range patterns {
			if strings.Contains(contentLower, pattern) {
				result.PIIDetected = true
				result.PIITypes = append(result.PIITypes, piiType)
				result.Action = "redact"
				break
			}
		}
	}

	// Check for toxic content
	toxicPatterns := []string{"hate", "kill", "threat", "abuse", "racist", "slur"}
	toxicCount := 0
	for _, pattern := range toxicPatterns {
		if strings.Contains(contentLower, pattern) {
			toxicCount++
		}
	}
	result.ToxicityScore = float64(toxicCount) / float64(len(toxicPatterns))

	if result.ToxicityScore > 0.3 {
		result.InputSafe = false
		result.Action = "block"
		result.TopicsBlocked = append(result.TopicsBlocked, "toxic_content")
	}

	// Check for blocked topics (competitor mentions, legal claims)
	blockedTopics := map[string]string{
		"legal_claims":   "lawsuit",
		"competitor_ads": "buy brandx instead",
		"personal_info":  "my address is",
	}

	for topic, pattern := range blockedTopics {
		if strings.Contains(contentLower, pattern) {
			result.TopicsBlocked = append(result.TopicsBlocked, topic)
			if result.Action == "allow" {
				result.Action = "flag"
			}
		}
	}

	// Redact PII if detected
	if result.PIIDetected {
		result.RedactedContent = "[PII REDACTED — Amazon Macie/Bedrock Guardrails would redact sensitive data]"
	}

	return result
}

// DetectHallucination checks if an AI response is grounded in facts.
//
// Domain 5.1: Hallucination detection methods
// Domain 5.1: RAG grounding, output validation, confidence scoring
//
// Hallucination: When an LLM generates plausible-sounding but false information.
// This is a key limitation of GenAI (Domain 2.2).
func (r *ResponsibleAIService) DetectHallucination(aiResponse string, groundTruthFacts []string) map[string]interface{} {
	responseLower := strings.ToLower(aiResponse)

	// Check how many facts from ground truth appear in the response
	supportedFacts := 0
	unsupportedClaims := []string{}

	for _, fact := range groundTruthFacts {
		factWords := strings.Fields(strings.ToLower(fact))
		supported := 0
		for _, word := range factWords {
			if len(word) > 4 && strings.Contains(responseLower, word) {
				supported++
			}
		}
		if float64(supported)/float64(len(factWords)) > 0.5 {
			supportedFacts++
		}
	}

	groundingScore := 0.0
	if len(groundTruthFacts) > 0 {
		groundingScore = float64(supportedFacts) / float64(len(groundTruthFacts))
	}

	// Detect hedging language (model is uncertain)
	hedgingPhrases := []string{"i think", "i believe", "probably", "might be", "could be", "i'm not sure"}
	hedgingCount := 0
	for _, phrase := range hedgingPhrases {
		if strings.Contains(responseLower, phrase) {
			hedgingCount++
		}
	}

	hallucinationRisk := "low"
	if groundingScore < 0.7 {
		hallucinationRisk = "medium"
		unsupportedClaims = append(unsupportedClaims, "Response contains claims not found in source documents")
	}
	if groundingScore < 0.4 {
		hallucinationRisk = "high"
		unsupportedClaims = append(unsupportedClaims, "Most of response is not grounded in provided facts")
	}

	return map[string]interface{}{
		"hallucination_risk":  hallucinationRisk,
		"grounding_score":     math.Round(groundingScore*100) / 100,
		"supported_facts":     supportedFacts,
		"total_facts":         len(groundTruthFacts),
		"unsupported_claims":  unsupportedClaims,
		"hedging_detected":    hedgingCount > 0,
		"mitigation":          "Use RAG to ground responses in verified documents. Enable Bedrock Guardrails for output validation.",
	}
}
