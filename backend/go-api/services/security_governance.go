// Security & Governance Service (Domain 5)
//
// Covers all Domain 5 objectives:
//   - IAM roles and least-privilege access
//   - Encryption at rest and in transit
//   - Data lineage and cataloging
//   - Audit trails and logging
//   - Compliance and governance frameworks
//   - Prompt injection protection
//
// AWS Services: IAM, KMS, CloudTrail, AWS Config, Amazon Inspector,
//               AWS Audit Manager, AWS Artifact, Amazon Macie,
//               AWS PrivateLink, Amazon Bedrock Guardrails
//
// Exam Concepts Covered:
//   - Domain 5.1: All security methods for AI systems
//   - Domain 5.2: Governance and compliance regulations
package services

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"time"
)

// DataLineageRecord tracks the origin and transformation of data.
//
// Domain 5.1: Source citation, data lineage, data cataloging
// Domain 5.1: SageMaker Model Cards for documenting data origins
// Why it matters: If a model makes a bad prediction, you need to trace
// back to the data that caused it.
type DataLineageRecord struct {
	DataID          string            `json:"data_id"`
	Source          string            `json:"source"`
	IngestionTime   string            `json:"ingestion_time"`
	Transformations []string          `json:"transformations"`
	UsedInModels    []string          `json:"used_in_models"`
	DataHash        string            `json:"data_hash"` // Integrity verification
	RetentionPolicy string            `json:"retention_policy"`
	Classification  string            `json:"classification"` // public, internal, confidential, restricted
	Metadata        map[string]string `json:"metadata"`
}

// AuditLogEntry records every AI system interaction.
//
// Domain 5.1: Audit trail and logging requirements for AI interactions
// Domain 5.2: AWS CloudTrail for API call logging
// Required for: compliance, debugging, security investigations
type AuditLogEntry struct {
	EventID       string `json:"event_id"`
	Timestamp     string `json:"timestamp"`
	UserID        string `json:"user_id"`
	Action        string `json:"action"`
	Resource      string `json:"resource"`
	InputHash     string `json:"input_hash"`   // Hash, not raw input (privacy)
	OutputHash    string `json:"output_hash"`
	ModelUsed     string `json:"model_used"`
	TokensUsed    int    `json:"tokens_used"`
	Success       bool   `json:"success"`
	IPAddress     string `json:"ip_address"`
	// Compliance fields
	DataResidency string `json:"data_residency"` // Which region data was processed in
	RetentionDays int    `json:"retention_days"`
}

// ComplianceReport summarizes governance status.
//
// Domain 5.2: Governance protocols, compliance frameworks
// Domain 5.2: AWS Audit Manager, AWS Config, AWS Artifact
type ComplianceReport struct {
	GeneratedAt      string                 `json:"generated_at"`
	OverallStatus    string                 `json:"overall_status"` // compliant, non-compliant, partial
	Frameworks       []ComplianceFramework  `json:"frameworks"`
	Findings         []ComplianceFinding    `json:"findings"`
	Recommendations  []string               `json:"recommendations"`
	NextReviewDate   string                 `json:"next_review_date"`
}

// ComplianceFramework represents a governance standard.
type ComplianceFramework struct {
	Name        string  `json:"name"`
	Status      string  `json:"status"`
	Score       float64 `json:"score"`
	Description string  `json:"description"`
}

// ComplianceFinding is a specific compliance issue.
type ComplianceFinding struct {
	Severity    string `json:"severity"` // critical, high, medium, low
	Control     string `json:"control"`
	Description string `json:"description"`
	Remediation string `json:"remediation"`
	AWSService  string `json:"aws_service"`
}

// SecurityGovernanceService implements Domain 5 concepts.
type SecurityGovernanceService struct {
	auditLog []AuditLogEntry
	lineage  map[string]DataLineageRecord
}

// NewSecurityGovernanceService creates the service.
func NewSecurityGovernanceService() *SecurityGovernanceService {
	return &SecurityGovernanceService{
		auditLog: make([]AuditLogEntry, 0),
		lineage:  make(map[string]DataLineageRecord),
	}
}

// LogAIInteraction records every AI model call for audit purposes.
//
// Domain 5.1: Audit trail requirements for AI interactions
// Domain 5.2: CloudTrail logs all AWS API calls automatically
// Best practice: Log inputs/outputs as hashes (not raw) to protect privacy
func (s *SecurityGovernanceService) LogAIInteraction(
	userID, action, resource, modelUsed, inputText, outputText string,
	tokensUsed int, success bool,
) AuditLogEntry {
	entry := AuditLogEntry{
		EventID:       fmt.Sprintf("evt-%d", time.Now().UnixNano()),
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
		UserID:        userID,
		Action:        action,
		Resource:      resource,
		InputHash:     hashContent(inputText),  // Never log raw PII
		OutputHash:    hashContent(outputText),
		ModelUsed:     modelUsed,
		TokensUsed:    tokensUsed,
		Success:       success,
		DataResidency: "us-east-1",
		RetentionDays: 90,
	}

	s.auditLog = append(s.auditLog, entry)
	return entry
}

// TrackDataLineage records where data came from and how it was used.
//
// Domain 5.1: Data lineage, source citation
// Domain 5.2: Data governance strategies, data lifecycle management
func (s *SecurityGovernanceService) TrackDataLineage(
	dataID, source, classification string,
	metadata map[string]string,
) DataLineageRecord {
	record := DataLineageRecord{
		DataID:          dataID,
		Source:          source,
		IngestionTime:   time.Now().UTC().Format(time.RFC3339),
		Transformations: []string{},
		UsedInModels:    []string{},
		DataHash:        hashContent(dataID + source),
		Classification:  classification,
		Metadata:        metadata,
		RetentionPolicy: s.getRetentionPolicy(classification),
	}

	s.lineage[dataID] = record
	return record
}

// AddTransformation records a data transformation step.
//
// Domain 5.1: Data lineage — tracking every transformation
// This creates a complete audit trail from raw data to model prediction
func (s *SecurityGovernanceService) AddTransformation(dataID, transformation string) {
	if record, ok := s.lineage[dataID]; ok {
		record.Transformations = append(record.Transformations, fmt.Sprintf(
			"%s: %s", time.Now().UTC().Format(time.RFC3339), transformation,
		))
		s.lineage[dataID] = record
	}
}

// GenerateComplianceReport creates a governance status report.
//
// Domain 5.2: Governance frameworks, compliance regulations
// Domain 5.2: AWS Audit Manager automates evidence collection
// Domain 5.2: AWS Artifact provides compliance reports
func (s *SecurityGovernanceService) GenerateComplianceReport() *ComplianceReport {
	findings := s.runComplianceChecks()

	criticalCount := 0
	for _, f := range findings {
		if f.Severity == "critical" {
			criticalCount++
		}
	}

	status := "compliant"
	if criticalCount > 0 {
		status = "non-compliant"
	} else if len(findings) > 0 {
		status = "partial"
	}

	return &ComplianceReport{
		GeneratedAt:   time.Now().UTC().Format(time.RFC3339),
		OverallStatus: status,
		Frameworks: []ComplianceFramework{
			{
				Name:        "AWS Generative AI Security Scoping Matrix",
				Status:      "partial",
				Score:       0.78,
				Description: "AWS framework for scoping GenAI security controls",
			},
			{
				Name:        "NIST AI Risk Management Framework",
				Status:      "partial",
				Score:       0.72,
				Description: "US government AI risk management standard",
			},
			{
				Name:        "SOC 2 Type II (AI Controls)",
				Status:      "compliant",
				Score:       0.91,
				Description: "Security, availability, and confidentiality controls",
			},
		},
		Findings: findings,
		Recommendations: []string{
			"Enable AWS CloudTrail in all regions for complete audit coverage",
			"Configure Amazon Macie to scan S3 buckets for PII",
			"Set up Amazon Bedrock Guardrails for all production model calls",
			"Implement quarterly bias audits using SageMaker Clarify",
			"Create Model Cards for all deployed models (SageMaker Model Cards)",
			"Enable AWS Config rules for IAM least-privilege enforcement",
		},
		NextReviewDate: time.Now().AddDate(0, 3, 0).Format("2006-01-02"),
	}
}

// GetIAMRecommendations returns least-privilege IAM policy recommendations.
//
// Domain 5.1: IAM roles, policies, permissions
// Domain 5.1: AWS shared responsibility model
// Principle of least privilege: grant only the permissions needed
func (s *SecurityGovernanceService) GetIAMRecommendations() map[string]interface{} {
	return map[string]interface{}{
		"principle": "Least Privilege — grant minimum permissions required",
		"aws_shared_responsibility": map[string]string{
			"aws_responsibility":      "Security OF the cloud (hardware, infrastructure, managed services)",
			"customer_responsibility": "Security IN the cloud (IAM, data encryption, application security)",
		},
		"recommended_policies": []map[string]string{
			{
				"role":        "review-ingestion-role",
				"permissions": "dynamodb:PutItem, s3:PutObject, comprehend:DetectSentiment",
				"deny":        "dynamodb:DeleteTable, s3:DeleteBucket, iam:*",
			},
			{
				"role":        "ml-training-role",
				"permissions": "sagemaker:CreateTrainingJob, s3:GetObject, s3:PutObject",
				"deny":        "sagemaker:DeleteEndpoint (prevent accidental deletion)",
			},
			{
				"role":        "bedrock-inference-role",
				"permissions": "bedrock:InvokeModel (specific model ARNs only)",
				"deny":        "bedrock:DeleteFoundationModel, bedrock:CreateModelCustomizationJob",
			},
		},
		"encryption": map[string]string{
			"at_rest":    "AWS KMS encryption for S3, DynamoDB, SageMaker",
			"in_transit": "TLS 1.3 for all API calls (enforced by AWS SDK)",
			"key_rotation": "Enable automatic KMS key rotation annually",
		},
		"network_security": map[string]string{
			"vpc":         "Deploy in private subnets, no public internet access",
			"privatelink": "AWS PrivateLink for Bedrock/SageMaker (no traffic over internet)",
			"security_groups": "Restrict inbound to known CIDR ranges only",
		},
	}
}

// GetDataGovernanceStrategy returns data lifecycle management guidance.
//
// Domain 5.2: Data governance strategies
// Domain 5.2: Data lifecycle, logging, residency, monitoring, retention
func (s *SecurityGovernanceService) GetDataGovernanceStrategy() map[string]interface{} {
	return map[string]interface{}{
		"data_classification": map[string]string{
			"public":       "Aggregated metrics, published reports",
			"internal":     "Review text, sentiment scores",
			"confidential": "User IDs, purchase history",
			"restricted":   "PII, payment data",
		},
		"retention_policies": map[string]string{
			"raw_reviews":      "2 years (S3 Lifecycle → Glacier after 90 days)",
			"ml_training_data": "5 years (versioned in S3)",
			"audit_logs":       "7 years (CloudTrail + S3)",
			"model_artifacts":  "Indefinite (versioned in S3)",
			"pii_data":         "Delete after 30 days or on user request (GDPR)",
		},
		"data_residency": map[string]string{
			"eu_customers":  "Process in eu-west-1 (GDPR compliance)",
			"us_customers":  "Process in us-east-1",
			"cross_region":  "Never transfer PII across regions without consent",
		},
		"monitoring": map[string]string{
			"access_logging":  "S3 server access logs + CloudTrail",
			"anomaly_detection": "Amazon Macie for unusual data access patterns",
			"data_quality":    "AWS Glue Data Quality for schema validation",
		},
	}
}

// runComplianceChecks performs automated compliance checks.
func (s *SecurityGovernanceService) runComplianceChecks() []ComplianceFinding {
	return []ComplianceFinding{
		{
			Severity:    "high",
			Control:     "AI-SEC-001",
			Description: "Model Cards not created for all deployed models",
			Remediation: "Create SageMaker Model Cards for sentiment-classifier and spam-detector",
			AWSService:  "Amazon SageMaker Model Cards",
		},
		{
			Severity:    "medium",
			Control:     "AI-GOV-003",
			Description: "Bias audit not performed in last 90 days",
			Remediation: "Run SageMaker Clarify bias report on production model predictions",
			AWSService:  "Amazon SageMaker Clarify",
		},
		{
			Severity:    "medium",
			Control:     "AI-SEC-005",
			Description: "Bedrock Guardrails not configured for production endpoints",
			Remediation: "Configure content filtering and PII redaction in Bedrock Guardrails",
			AWSService:  "Amazon Bedrock Guardrails",
		},
		{
			Severity:    "low",
			Control:     "AI-OPS-002",
			Description: "Model monitoring alerts not configured for all endpoints",
			Remediation: "Set up SageMaker Model Monitor with CloudWatch alarms",
			AWSService:  "Amazon SageMaker Model Monitor",
		},
	}
}

func (s *SecurityGovernanceService) getRetentionPolicy(classification string) string {
	policies := map[string]string{
		"public":       "1 year",
		"internal":     "2 years",
		"confidential": "5 years",
		"restricted":   "7 years or delete on request",
	}
	if policy, ok := policies[classification]; ok {
		return policy
	}
	return "2 years (default)"
}

// hashContent creates a SHA-256 hash of content for audit logging.
// We log hashes, not raw content, to protect privacy.
func hashContent(content string) string {
	h := sha256.New()
	h.Write([]byte(content))
	return fmt.Sprintf("sha256:%x", h.Sum(nil))[:20] + "..."
}

// GetAuditLog returns recent audit entries.
func (s *SecurityGovernanceService) GetAuditLog(limit int) []AuditLogEntry {
	if limit <= 0 || limit > len(s.auditLog) {
		limit = len(s.auditLog)
	}
	start := len(s.auditLog) - limit
	if start < 0 {
		start = 0
	}
	return s.auditLog[start:]
}

// GetLineageRecord returns the data lineage for a specific data item.
func (s *SecurityGovernanceService) GetLineageRecord(dataID string) (*DataLineageRecord, bool) {
	record, ok := s.lineage[dataID]
	return &record, ok
}

// SanitizeForLogging removes PII from text before logging.
//
// Domain 5.1: Data leakage prevention
// Domain 5.1: Privacy-enhancing technologies
func SanitizeForLogging(text string) string {
	// In production: use Amazon Comprehend PII detection or Amazon Macie
	piiPatterns := []struct{ pattern, replacement string }{
		{"@gmail.com", "@[REDACTED]"},
		{"@yahoo.com", "@[REDACTED]"},
		{"@hotmail.com", "@[REDACTED]"},
	}

	result := text
	for _, p := range piiPatterns {
		result = strings.ReplaceAll(result, p.pattern, p.replacement)
	}
	return result
}
