# Domain 1.3: AI/ML Development Lifecycle Guide

## How This Platform Implements the Complete ML Pipeline

---

## 1. The AI/ML Pipeline — Overview

```
┌──────────┐   ┌──────────┐   ┌──────────┐   ┌──────────┐   ┌──────────┐   ┌──────────┐
│  Data    │──▶│  Data    │──▶│  Model   │──▶│  Model   │──▶│  Model   │──▶│  Model   │
│Collection│   │Preparation│   │ Training │   │Evaluation│   │Deployment│   │Monitoring│
└──────────┘   └──────────┘   └──────────┘   └──────────┘   └──────────┘   └──────────┘
      │                                                              │              │
      └──────────────────────────────────────────────────────────────┘──────────────┘
                              Feedback Loop (Retraining)
```

---

## 2. Pipeline Stages in Detail

### Stage 1: Data Collection

**What happens**: Raw review data is ingested from multiple sources.

**In this platform**:
- REST API receives review submissions
- Voice reviews transcribed via Amazon Transcribe
- Batch imports from CSV/JSON files
- Streaming ingestion from partner platforms

**AWS Services**: API Gateway, Kinesis Data Streams, S3, Amazon Transcribe

**Key considerations**:
- Data quality at source (garbage in = garbage out)
- Volume and velocity requirements
- Data privacy and consent (GDPR, CCPA)
- Storage format decisions (raw vs processed)

---

### Stage 2: Data Preparation

**What happens**: Raw data is cleaned, transformed, and made ready for model training.

**In this platform**:
- Text cleaning (remove HTML, normalize unicode, handle emojis)
- Feature engineering (word count, sentence length, punctuation patterns)
- Label assignment (human annotators tag sentiment)
- Train/validation/test split (70/15/15)
- Data augmentation (synonym replacement for minority classes)

**AWS Services**: SageMaker Processing, AWS Glue, S3

**Key considerations**:
- Handling missing data (reviews without ratings)
- Class imbalance (far more positive than negative reviews)
- Feature selection (which attributes actually predict the target)
- Data versioning (track which data trained which model)

---

### Stage 3: Model Training

**What happens**: Algorithms learn patterns from prepared data to create models.

**In this platform**:
- SageMaker training jobs with built-in algorithms
- Hyperparameter tuning (learning rate, tree depth, epochs)
- Distributed training for large datasets
- Experiment tracking (compare different approaches)

**AWS Services**: SageMaker Training, SageMaker Hyperparameter Tuning

**Key considerations**:
- Algorithm selection based on problem type
- Compute instance selection (GPU vs CPU, instance size)
- Training time vs model quality tradeoff
- Reproducibility (random seeds, data snapshots)

---

### Stage 4: Model Evaluation

**What happens**: Trained models are assessed against held-out test data using metrics.

**In this platform**:

#### ML Performance Metrics

| Metric | Formula | What It Tells You | Platform Example |
|--------|---------|-------------------|-----------------|
| **Accuracy** | (TP+TN) / Total | Overall correctness | 92% of reviews classified correctly |
| **Precision** | TP / (TP+FP) | Of predicted positives, how many are correct | 88% of "spam" predictions are actually spam |
| **Recall** | TP / (TP+FN) | Of actual positives, how many were found | Found 95% of all actual spam reviews |
| **F1 Score** | 2×(P×R)/(P+R) | Balance of precision and recall | F1=0.91 for sentiment classifier |

**Confusion Matrix Example** (Spam Detection):
```
                    Predicted
                 Spam    Legit
Actual  Spam  │  450  │   50  │  → Recall = 450/500 = 90%
        Legit │   30  │  470  │  → Specificity = 470/500 = 94%
              ─────────────────
                ↓ Precision = 450/480 = 94%
```

#### Business Metrics

| Metric | How Measured | Platform Example |
|--------|-------------|-----------------|
| **Cost per review** | Infrastructure cost / reviews processed | $0.003 per review analyzed |
| **Development cost** | Engineering hours × rate | $50K initial build, $5K/month maintenance |
| **Customer feedback** | Survey scores, response rates | 4.2/5 satisfaction with AI responses |
| **ROI** | (Value generated - Cost) / Cost | 340% ROI from automated insights |
| **Time to insight** | Submission → actionable insight | 2.3 seconds average |

**AWS Services**: SageMaker Model Monitor, CloudWatch

---

### Stage 5: Model Deployment

**What happens**: Approved models are deployed to serve predictions in production.

**Methods demonstrated in this platform**:

| Method | Description | Platform Use Case |
|--------|-------------|-------------------|
| **Managed API (SageMaker Endpoint)** | AWS-managed real-time endpoint | Live sentiment scoring |
| **Serverless Inference** | No always-on infrastructure | Low-traffic classification |
| **Batch Transform** | Process large datasets offline | Nightly re-analysis of all reviews |
| **Managed FM API (Bedrock)** | Pre-deployed foundation models | Summarization, response generation |
| **Self-hosted API** | Model in container on EC2/ECS | Custom models with specific requirements |

**AWS Services**: SageMaker Endpoints, Lambda, Bedrock, ECS

**Key considerations**:
- Latency requirements (real-time vs batch)
- Cost optimization (right-size instances, auto-scaling)
- A/B testing (canary deployments for new models)
- Rollback strategy (keep previous model version ready)

---

### Stage 6: Model Monitoring

**What happens**: Deployed models are continuously monitored for degradation.

**In this platform**:
- **Data drift detection**: Are incoming reviews different from training data?
- **Model drift detection**: Is prediction accuracy declining over time?
- **Performance monitoring**: Latency, throughput, error rates
- **Bias monitoring**: Are predictions fair across segments?

**Retraining triggers**:
- Accuracy drops below threshold (e.g., F1 < 0.85)
- Data distribution shift detected
- Scheduled retraining (monthly)
- New labeled data available (>1000 new examples)

**AWS Services**: SageMaker Model Monitor, CloudWatch Alarms, EventBridge

---

## 3. Sources of Foundation Models

### Open Source Pre-trained Models
| Source | Examples | Platform Use |
|--------|----------|-------------|
| Hugging Face | BERT, RoBERTa, DistilBERT | Sentiment embeddings |
| Meta | LLaMA | Self-hosted summarization |
| Google | T5, FLAN | Text classification |

**Pros**: Free, customizable, no vendor lock-in
**Cons**: Self-managed infrastructure, security responsibility, no SLA

### Managed FM Services (Amazon Bedrock)
| Provider | Models | Platform Use |
|----------|--------|-------------|
| Anthropic | Claude | Response generation, reasoning |
| Amazon | Titan | Embeddings, text generation |
| Meta | Llama | Cost-effective generation |
| Cohere | Command | Classification, search |

**Pros**: No infrastructure management, enterprise security, pay-per-use
**Cons**: Per-token cost, less customization, dependency on provider

### Custom Trained Models
| Approach | When to Use | Platform Example |
|----------|-------------|-----------------|
| Train from scratch | Unique domain, lots of data | Domain-specific spam detector |
| Fine-tune pre-trained | Moderate data, specific task | Sentiment model tuned on product reviews |
| Prompt engineering | No training data, quick start | Review summarization with few-shot examples |

---

## 4. Methods to Use a Model in Production

### Managed API Service
```
Client → API Gateway → Amazon Bedrock / SageMaker Endpoint → Response
```
- **Pros**: No infrastructure management, auto-scaling, high availability
- **Cons**: Less control, potential cold starts, per-request pricing
- **Platform example**: Bedrock for summarization, Comprehend for sentiment

### Self-Hosted API
```
Client → Load Balancer → ECS/EKS Container (model inside) → Response
```
- **Pros**: Full control, custom optimization, predictable pricing at scale
- **Cons**: Operational overhead, scaling responsibility, security patching
- **Platform example**: Custom clustering model on ECS for specific latency requirements

---

## 5. AWS Services by Pipeline Stage

| Pipeline Stage | AWS Services |
|---------------|-------------|
| Data Collection | API Gateway, Kinesis, S3, Transcribe |
| Data Preparation | SageMaker Processing, Glue, Glue DataBrew |
| Model Training | SageMaker Training, SageMaker Autopilot |
| Model Evaluation | SageMaker Experiments, Model Monitor |
| Deployment | SageMaker Endpoints, Lambda, Bedrock |
| Monitoring | Model Monitor, CloudWatch, EventBridge |
| Orchestration | SageMaker Pipelines, Step Functions |
| Development Tools | Amazon Q, Kiro, SageMaker Studio |

---

## 6. MLOps Fundamentals

### What is MLOps?
MLOps (Machine Learning Operations) applies DevOps principles to ML systems — enabling reliable, repeatable, and scalable ML workflows.

### Key MLOps Concepts Demonstrated

#### Experimentation
- Track different model versions, hyperparameters, and results
- Compare experiments to find best-performing approach
- **Platform implementation**: SageMaker Experiments logs every training run

#### Repeatable Processes
- Automated pipelines that can be triggered on schedule or event
- Same code produces same results (deterministic builds)
- **Platform implementation**: SageMaker Pipelines defines end-to-end workflow as code

#### Scalable Systems
- Handle 10x traffic without architecture changes
- Auto-scaling inference endpoints
- **Platform implementation**: Auto-scaling policies on SageMaker endpoints

#### Managing Technical Debt
- Model versioning (know which model is in production)
- Data versioning (know which data trained which model)
- Code versioning (infrastructure as code)
- **Platform implementation**: Model Registry tracks all model versions and metadata

#### Achieving Production Readiness
- Automated testing (unit tests, integration tests, model quality tests)
- Staging environment for validation before production
- Approval gates (human review before deployment)
- **Platform implementation**: CI/CD pipeline with quality gates

#### Model Monitoring
- Continuous evaluation of model performance
- Automated alerts when metrics degrade
- **Platform implementation**: CloudWatch dashboards + automated retraining triggers

#### Model Re-training
- Triggered by drift detection or schedule
- Uses latest data while maintaining quality
- Automated validation before promotion
- **Platform implementation**: EventBridge triggers retraining pipeline when drift detected

---

## 7. Complete MLOps Pipeline (This Platform)

```
┌─────────────────────────────────────────────────────────────────────┐
│                        CI/CD Pipeline                                 │
├─────────────────────────────────────────────────────────────────────┤
│                                                                       │
│  ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐      │
│  │  Code    │───▶│  Build   │───▶│  Test    │───▶│  Deploy  │      │
│  │  Commit  │    │  & Train │    │  & Eval  │    │  (Staged)│      │
│  └──────────┘    └──────────┘    └──────────┘    └──────────┘      │
│       │                                                │              │
│       │         ┌──────────────────────────────────────┘              │
│       │         ▼                                                     │
│       │    ┌──────────┐    ┌──────────┐    ┌──────────┐            │
│       │    │Production│───▶│ Monitor  │───▶│Retrain   │────┐       │
│       │    │ Serving  │    │ & Alert  │    │ Trigger  │    │       │
│       │    └──────────┘    └──────────┘    └──────────┘    │       │
│       │                                                      │       │
│       └──────────────────────────────────────────────────────┘       │
│                                                                       │
└─────────────────────────────────────────────────────────────────────┘
```

---

## Summary

The ML lifecycle is not linear — it's a continuous loop. This platform implements every stage with proper automation, monitoring, and feedback mechanisms, demonstrating production-grade MLOps practices using AWS services.
