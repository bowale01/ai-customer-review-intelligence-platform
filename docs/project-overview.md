# Project Overview

## Problem Statement

E-commerce businesses receive thousands of customer reviews daily across multiple channels and languages. Manual review analysis is not scalable — a human can read about 50 reviews per hour, meaning 10,000 daily reviews requires 200 hours of labor per day.

## Solution

The AI Customer Review Intelligence Platform automates the entire review analysis pipeline using AI/ML services. It ingests reviews from multiple sources (REST API, CSV uploads, Kinesis streams, voice recordings), processes them through NLP and ML models, and delivers actionable insights through a real-time dashboard.

## Core Capabilities

| Capability | Technique | AWS Service |
|-----------|-----------|-------------|
| Sentiment Analysis | NLP (deep learning) | Amazon Comprehend |
| Review Summarization | Generative AI (LLM) | Amazon Bedrock (Claude) |
| Topic Discovery | Unsupervised learning (K-Means) | Amazon SageMaker |
| Spam/Fraud Detection | Anomaly detection + classification | Amazon SageMaker |
| Multilingual Support | Neural machine translation | Amazon Translate |
| Voice Review Ingestion | Speech recognition | Amazon Transcribe |
| Autonomous Responses | Agentic AI (multi-step reasoning) | Amazon Bedrock Agents |
| Trend Forecasting | Time-series ML | Amazon SageMaker (DeepAR+) |
| RAG-powered Q&A | Retrieval Augmented Generation | Bedrock + vector search |
| Content Safety | Guardrails (PII, toxicity, injection) | Amazon Bedrock Guardrails |

## Technical Decisions

**Go for the API layer** — chosen for low-latency concurrent request handling. Handles thousands of simultaneous review submissions with minimal memory footprint. Compiles to a single binary for simple container deployment.

**Python for ML training** — scikit-learn, pandas, and the SageMaker SDK are Python-first. No viable Go alternatives for model training and experimentation.

**React for the dashboard** — fast iteration for data visualization. Recharts for charts, Tailwind for styling. Runs independently of the backend.

**Terraform for infrastructure** — state-aware, plan-before-apply workflow prevents accidental changes. Supports targeted destroys for cost management. Profile-based auth works with AWS SSO.

**DynamoDB over RDS** — on-demand billing means zero cost when idle. No connection pooling needed. Scales automatically. Pay-per-request model ideal for variable review volumes.

## Data Flow

```
Review Sources → Go API → Validate → Enrich → Store (DynamoDB + S3)
                                                  │
                                    ┌─────────────┼─────────────┐
                                    ▼             ▼             ▼
                              Comprehend      Bedrock      SageMaker
                              (sentiment)    (summary)    (classify)
                                    │             │             │
                                    └─────────────┼─────────────┘
                                                  ▼
                                          React Dashboard
```

## Deployment Model

Infrastructure managed entirely through Terraform. One command to deploy, one command to destroy. No manual AWS Console steps required (except enabling Bedrock model access). All resources tagged for cost tracking and easy identification.
