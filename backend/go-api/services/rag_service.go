// RAG Service — Retrieval Augmented Generation (Domain 3.1)
//
// RAG grounds LLM responses in real data, reducing hallucinations.
// Instead of the model relying on training memory, it retrieves
// relevant documents first, then generates answers from that context.
//
// Flow:
//   User question → Embed question → Search vector DB → Retrieve docs
//   → Inject docs into prompt → LLM generates grounded answer
//
// AWS Services: Amazon Bedrock Knowledge Bases, OpenSearch, Aurora
//
// Exam Concepts Covered:
//   - Domain 3.1: RAG definition, vector databases, embeddings
//   - Domain 3.1: Amazon Bedrock Knowledge Bases
//   - Domain 5.1: Hallucination detection via grounding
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

// RAGService implements Retrieval Augmented Generation.
//
// Why RAG instead of just prompting the LLM?
//
//	Without RAG: LLM answers from training data (may be outdated/wrong)
//	With RAG:    LLM answers from YOUR documents (accurate, current, grounded)
//
// This directly addresses hallucination — a key GenAI limitation (Domain 2.2)
type RAGService struct {
	client  *bedrockruntime.Client
	modelID string
	// In production: OpenSearch or Aurora pgvector for vector storage
	// For demo: in-memory document store
	knowledgeBase []Document
}

// Document represents a chunk of knowledge stored in the vector database.
//
// Chunking (Domain 2.1): Breaking large documents into smaller pieces
// so embeddings capture focused meaning rather than diluted context.
type Document struct {
	ID        string    `json:"id"`
	Content   string    `json:"content"`
	Source    string    `json:"source"`
	Embedding []float64 `json:"embedding,omitempty"`
	Metadata  map[string]string `json:"metadata"`
}

// RAGResponse is the output of a RAG query.
type RAGResponse struct {
	Answer          string     `json:"answer"`
	SourceDocuments []Document `json:"source_documents"`
	GroundingScore  float64    `json:"grounding_score"`
	// Hallucination risk: lower grounding = higher hallucination risk
	HallucinationRisk string `json:"hallucination_risk"`
}

// NewRAGService creates a new RAG service with a seeded knowledge base.
func NewRAGService(cfg aws.Config, appCfg *config.Config) *RAGService {
	svc := &RAGService{
		client:  bedrockruntime.NewFromConfig(cfg),
		modelID: appCfg.BedrockModelID,
	}
	svc.seedKnowledgeBase()
	return svc
}

// Query answers a question using RAG — retrieve then generate.
//
// This demonstrates Domain 3.1:
//   - Embeddings: numerical representations of text meaning
//   - Vector search: finding semantically similar documents
//   - Context injection: grounding the LLM in retrieved facts
//   - Grounding: reducing hallucination by anchoring to real data
func (r *RAGService) Query(ctx context.Context, question string) (*RAGResponse, error) {
	// Step 1: Retrieve relevant documents (simplified — no real vector search)
	// In production: embed question → cosine similarity search in OpenSearch
	retrieved := r.retrieveRelevantDocs(question, 3)

	if len(retrieved) == 0 {
		return &RAGResponse{
			Answer:            "I don't have enough information in my knowledge base to answer that question.",
			SourceDocuments:   []Document{},
			GroundingScore:    0.0,
			HallucinationRisk: "high",
		}, nil
	}

	// Step 2: Build context from retrieved documents
	// This is the "augmentation" in RAG — injecting real data into the prompt
	var contextBuilder strings.Builder
	for i, doc := range retrieved {
		fmt.Fprintf(&contextBuilder, "Document %d (Source: %s):\n%s\n\n", i+1, doc.Source, doc.Content)
	}

	// Step 3: Generate grounded answer
	// The LLM is instructed to ONLY use the provided context
	// This is how RAG prevents hallucination
	prompt := fmt.Sprintf(`You are a helpful assistant for a customer review platform.
Answer the question using ONLY the information provided in the context below.
If the answer is not in the context, say "I don't have that information."
Do NOT make up information.

Context:
%s

Question: %s

Answer:`, contextBuilder.String(), question)

	answer, err := r.invokeModel(ctx, prompt)
	if err != nil {
		return nil, err
	}

	// Step 4: Calculate grounding score (how well answer is supported by docs)
	groundingScore := r.calculateGroundingScore(answer, retrieved)
	hallucinationRisk := "low"
	if groundingScore < 0.5 {
		hallucinationRisk = "medium"
	}
	if groundingScore < 0.3 {
		hallucinationRisk = "high"
	}

	return &RAGResponse{
		Answer:            answer,
		SourceDocuments:   retrieved,
		GroundingScore:    groundingScore,
		HallucinationRisk: hallucinationRisk,
	}, nil
}

// AddDocument adds a document to the knowledge base.
//
// In production this would:
// 1. Chunk the document (split into ~512 token pieces)
// 2. Generate embeddings via Bedrock Titan Embeddings
// 3. Store in OpenSearch/Aurora pgvector
func (r *RAGService) AddDocument(content, source string, metadata map[string]string) string {
	doc := Document{
		ID:       fmt.Sprintf("doc-%d", len(r.knowledgeBase)+1),
		Content:  content,
		Source:   source,
		Metadata: metadata,
	}
	r.knowledgeBase = append(r.knowledgeBase, doc)
	return doc.ID
}

// retrieveRelevantDocs does keyword-based retrieval (simplified).
// Production uses cosine similarity on embeddings (vector search).
func (r *RAGService) retrieveRelevantDocs(question string, topK int) []Document {
	questionLower := strings.ToLower(question)
	words := strings.Fields(questionLower)

	type scored struct {
		doc   Document
		score int
	}

	var results []scored
	for _, doc := range r.knowledgeBase {
		contentLower := strings.ToLower(doc.Content)
		score := 0
		for _, word := range words {
			if len(word) > 3 && strings.Contains(contentLower, word) {
				score++
			}
		}
		if score > 0 {
			results = append(results, scored{doc, score})
		}
	}

	// Sort by score (simple bubble sort for demo)
	for i := 0; i < len(results)-1; i++ {
		for j := 0; j < len(results)-i-1; j++ {
			if results[j].score < results[j+1].score {
				results[j], results[j+1] = results[j+1], results[j]
			}
		}
	}

	docs := make([]Document, 0, topK)
	for i, r := range results {
		if i >= topK {
			break
		}
		docs = append(docs, r.doc)
	}
	return docs
}

// calculateGroundingScore estimates how well the answer is supported by docs.
func (r *RAGService) calculateGroundingScore(answer string, docs []Document) float64 {
	if len(docs) == 0 {
		return 0.0
	}
	answerWords := strings.Fields(strings.ToLower(answer))
	matchCount := 0
	for _, word := range answerWords {
		if len(word) <= 3 {
			continue
		}
		for _, doc := range docs {
			if strings.Contains(strings.ToLower(doc.Content), word) {
				matchCount++
				break
			}
		}
	}
	if len(answerWords) == 0 {
		return 0.0
	}
	score := float64(matchCount) / float64(len(answerWords))
	if score > 1.0 {
		score = 1.0
	}
	return score
}

func (r *RAGService) invokeModel(ctx context.Context, prompt string) (string, error) {
	type msg struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	type req struct {
		AnthropicVersion string  `json:"anthropic_version"`
		MaxTokens        int     `json:"max_tokens"`
		Temperature      float64 `json:"temperature"`
		Messages         []msg   `json:"messages"`
	}

	body, _ := json.Marshal(req{
		AnthropicVersion: "bedrock-2023-05-31",
		MaxTokens:        512,
		Temperature:      0.1, // Very low — we want factual, grounded answers
		Messages:         []msg{{Role: "user", Content: prompt}},
	})

	out, err := r.client.InvokeModel(ctx, &bedrockruntime.InvokeModelInput{
		ModelId:     aws.String(r.modelID),
		Body:        body,
		ContentType: aws.String("application/json"),
		Accept:      aws.String("application/json"),
	})
	if err != nil {
		return "", err
	}

	var resp struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(out.Body, &resp); err != nil {
		return "", err
	}
	if len(resp.Content) == 0 {
		return "", fmt.Errorf("empty response")
	}
	return resp.Content[0].Text, nil
}

// seedKnowledgeBase populates the knowledge base with product/policy documents.
func (r *RAGService) seedKnowledgeBase() {
	r.knowledgeBase = []Document{
		{
			ID:      "doc-1",
			Source:  "return_policy.txt",
			Content: "Our return policy allows customers to return any product within 30 days of purchase for a full refund or replacement. Products must be in original condition. Defective products can be returned within 90 days. Shipping costs for returns are covered by us for defective items.",
			Metadata: map[string]string{"type": "policy", "department": "customer_service"},
		},
		{
			ID:      "doc-2",
			Source:  "product_specs.txt",
			Content: "ProSound X500 Wireless Headphones: Battery life 8 hours (advertised), Bluetooth 5.2, 40mm drivers, active noise cancellation, USB-C charging, 30-hour total with case, compatible with iOS and Android, aptX and AAC codec support.",
			Metadata: map[string]string{"type": "product", "product_id": "HEADPHONE-001"},
		},
		{
			ID:      "doc-3",
			Source:  "warranty.txt",
			Content: "All ProSound products come with a 1-year manufacturer warranty covering defects in materials and workmanship. Warranty does not cover physical damage, water damage, or normal wear and tear. Ear cushion replacement is available for $15.",
			Metadata: map[string]string{"type": "warranty"},
		},
		{
			ID:      "doc-4",
			Source:  "faq.txt",
			Content: "Common issues: Bluetooth disconnecting — try forgetting the device and re-pairing. Battery draining fast — disable always-on noise cancellation. App crashing on Android — update to app version 2.1.3 or later. Touch controls too sensitive — disable in app settings under Controls.",
			Metadata: map[string]string{"type": "faq"},
		},
	}
}
