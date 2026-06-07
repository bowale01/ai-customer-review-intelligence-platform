# System Design

## Design Principles

1. **Separation of concerns** — API layer (Go), ML training (Python), UI (React), infrastructure (Terraform) are independent
2. **Least privilege** — IAM policies scoped to specific resources, not wildcard
3. **Cost awareness** — on-demand billing everywhere, optional expensive resources behind feature flags
4. **Observability** — CloudWatch alarms, dashboards, and structured logging
5. **Reproducibility** — infrastructure as code, versioned data, pinned dependencies

## Component Design

### API Server (Go)

```
go-api/
├── main.go              → Entry point, dependency wiring
├── config/config.go     → Environment-based configuration
├── models/review.go     → Data structures (structs)
├── services/            → AWS service integrations
│   ├── sentiment.go     → Amazon Comprehend client
│   ├── summarization.go → Amazon Bedrock client
│   ├── translation.go   → Amazon Translate client
│   ├── rag_service.go   → RAG implementation
│   ├── prompt_engineering.go → Prompt technique library
│   ├── responsible_ai.go    → Bias detection, explainability
│   └── security_governance.go → Audit, compliance
├── pipeline/
│   └── data_ingestion.go    → Multi-source ingestion
└── api/routes.go        → HTTP handlers (Gin)
```

**Design choices:**
- Gin framework for routing (minimal overhead, fast)
- AWS SDK v2 (context-aware, profile-based auth)
- Goroutines for concurrent S3 writes (non-blocking)
- Atomic counters for pipeline metrics (thread-safe)

### ML Pipeline (Python)

```
ml-pipeline/
└── services/
    ├── clustering_service.py      → K-Means on text embeddings
    ├── classification_service.py  → XGBoost for category prediction
    ├── fraud_detection_service.py → Isolation Forest + rules
    ├── forecasting_service.py     → Time-series prediction
    ├── agentic_service.py         → Multi-step reasoning agent
    └── model_evaluation.py        → ROUGE, BLEU, BERTScore, business metrics
```

**Design choices:**
- scikit-learn for traditional ML (clustering, classification)
- Bedrock Titan for text embeddings
- SHAP-style explainability for transparent predictions
- Hybrid approach: rules + ML + anomaly detection for fraud

### Frontend (React)

```
frontend/src/
├── App.jsx              → Tab navigation (6 views)
├── data/mockData.js     → Sample data for offline demo
└── components/
    ├── Dashboard.jsx    → KPIs, charts, overview
    ├── ReviewFeed.jsx   → Review list with AI annotations
    ├── AISummary.jsx    → GenAI summary + Agentic demo
    ├── MLMetrics.jsx    → Model performance tracking
    ├── GenAILab.jsx     → Interactive prompt engineering
    └── ResponsibleAI.jsx → Bias, guardrails, compliance
```

**Design choices:**
- Mock data allows offline operation (no AWS calls for UI demo)
- Recharts for data visualization
- Tailwind for rapid styling without CSS files
- Each tab maps to a specific AI/ML domain

### Infrastructure (Terraform)

```
terraform/
├── main.tf         → Provider, backend config
├── variables.tf    → Parameterized inputs
├── ec2.tf          → API server instance
├── s3.tf           → Data lake + model storage
├── dynamodb.tf     → Review tables with GSIs
├── iam.tf          → Least-privilege role + policies
├── sagemaker.tf    → ML notebook instance
├── bedrock.tf      → Guardrails + logging
├── kinesis.tf      → Optional streaming (feature flag)
├── monitoring.tf   → Billing alarm + dashboard
└── outputs.tf      → Auto-generated .env content
```

**Design choices:**
- Feature flags (`enable_kinesis`, `enable_sagemaker_endpoint`) for cost control
- Account ID embedded in S3 bucket names for global uniqueness
- User data script bootstraps EC2 with Go binary on first boot
- Systemd service for auto-restart on crash

## Data Model

### DynamoDB — Reviews Table

| Attribute | Type | Key |
|-----------|------|-----|
| product_id | String | Partition Key |
| review_id | String | Sort Key |
| user_id | String | GSI Hash Key |
| ingested_at | String (ISO 8601) | GSI Sort Key |
| rating | Number | — |
| title | String | — |
| body | String | — |
| language | String | — |
| sentiment_label | String | — |
| category | String | — |
| spam_score | Number | — |

**Access patterns:**
- Get all reviews for a product (PK query)
- Get all reviews by a user (GSI: user-index)
- Get reviews by time range (GSI: time-index)

### S3 — Data Lake

```
s3://bucket/raw/year=YYYY/month=MM/day=DD/review_id.json
s3://bucket/models/model-name/version/metadata.json
s3://bucket/transcriptions/job-name.json
```

Partitioned by date for efficient batch processing. Lifecycle transitions to IA after 30 days, Glacier after 90.

## Security Design

| Layer | Implementation |
|-------|---------------|
| Network | Security group: port 8080 (HTTP) + 22 (SSH) only |
| Identity | IAM role with service-specific policies |
| Encryption at rest | KMS for S3 + DynamoDB |
| Encryption in transit | TLS 1.3 (AWS SDK enforces) |
| Content safety | Bedrock Guardrails (PII, toxicity, injection) |
| Audit | CloudWatch logs, structured logging in Go |
| Cost protection | Billing alarm at $10 threshold |

## Scalability Considerations

| Component | Current (Demo) | Production Scale |
|-----------|---------------|-----------------|
| API Server | 1x t3.micro | Auto-scaling group behind ALB |
| DynamoDB | On-demand | Provisioned capacity with auto-scaling |
| S3 | Standard | Lifecycle policies + Intelligent Tiering |
| ML Inference | Local / Serverless | SageMaker real-time endpoints |
| Streaming | Disabled | Kinesis with multiple shards |
