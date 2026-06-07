# Domain 1.1: AI Concepts & Terminologies Guide

## How This Platform Demonstrates Each Concept

---

## 1. The AI Hierarchy

```
┌─────────────────────────────────────────────┐
│              Artificial Intelligence          │
│  ┌─────────────────────────────────────────┐ │
│  │           Machine Learning               │ │
│  │  ┌─────────────────────────────────────┐ │ │
│  │  │         Deep Learning                │ │ │
│  │  │  ┌─────────────────────────────────┐ │ │ │
│  │  │  │    Generative AI / LLMs         │ │ │ │
│  │  │  │  ┌───────────────────────────┐  │ │ │ │
│  │  │  │  │      Agentic AI           │  │ │ │ │
│  │  │  │  └───────────────────────────┘  │ │ │ │
│  │  │  └─────────────────────────────────┘ │ │ │
│  │  └─────────────────────────────────────┘ │ │
│  └─────────────────────────────────────────┘ │
└─────────────────────────────────────────────┘
```

### Artificial Intelligence (AI)
**Definition**: The broad field of creating systems that can perform tasks typically requiring human intelligence.

**In this platform**: The entire system is an AI application — it understands language, makes predictions, and generates responses without explicit programming for each scenario.

### Machine Learning (ML)
**Definition**: A subset of AI where systems learn patterns from data rather than being explicitly programmed with rules.

**In this platform**: 
- Star rating prediction learns from historical labeled reviews
- Spam detection learns patterns of fraudulent reviews from examples
- The system improves as more data is collected

### Deep Learning
**Definition**: ML using neural networks with multiple layers (deep neural networks) that can learn complex hierarchical representations.

**In this platform**:
- Sentiment analysis uses transformer-based neural networks
- Text embeddings for clustering use deep neural network encoders
- These models have millions of parameters across dozens of layers

### Generative AI (GenAI) / Large Language Models (LLMs)
**Definition**: AI systems that can generate new content (text, images, code) based on patterns learned from massive datasets. LLMs are GenAI models specifically trained on text.

**In this platform**:
- Review summarization generates concise summaries from long reviews
- Response generation creates personalized replies to customer feedback
- Uses foundation models via Amazon Bedrock (Claude, Titan, etc.)

### Agentic AI
**Definition**: AI systems that can autonomously plan, reason, use tools, and take actions to accomplish goals — going beyond single-turn generation to multi-step problem solving.

**In this platform**:
- The automated response agent plans how to address customer complaints
- It can look up order history, check policies, and compose appropriate responses
- It decides which tools to use and in what sequence without human intervention

---

## 2. Key Terminology Demonstrated

### Algorithm
**Definition**: A set of rules or instructions that a model follows to learn from data or make predictions.

**In this platform**: K-Means (clustering), Random Forest (classification), Gradient Boosting (regression) are all algorithms used in different modules.

### Model
**Definition**: The output of training an algorithm on data — a mathematical representation that can make predictions on new data.

**In this platform**: Each service uses one or more trained models (sentiment model, classification model, clustering model).

### Training
**Definition**: The process of feeding data to an algorithm so it can learn patterns and create a model.

**In this platform**: `pipeline/model_training.py` orchestrates training jobs on SageMaker with labeled review data.

### Inferencing (Prediction)
**Definition**: Using a trained model to make predictions on new, unseen data.

**Types demonstrated in this platform**:

| Type | Example in Platform | How It Works |
|------|-------------------|--------------|
| **Real-time** | Live sentiment scoring when a review is submitted | Model endpoint responds in milliseconds |
| **Batch** | Nightly re-clustering of all reviews | Process thousands of reviews in one job |
| **Asynchronous** | Review summarization queue | Submit job, get results via callback/polling |
| **Serverless** | Lambda-based classification | No always-on infrastructure, scales to zero |

### Bias
**Definition**: Systematic errors in AI predictions that unfairly favor or disadvantage certain groups, often stemming from biased training data.

**In this platform**: 
- Monitoring for sentiment bias across product categories
- Checking if fraud detection disproportionately flags reviews from certain demographics
- Bias metrics tracked in model evaluation dashboard

### Fairness
**Definition**: The principle that AI systems should treat all groups equitably and not discriminate.

**In this platform**: Fairness checks ensure the platform doesn't systematically rate reviews from certain user segments differently.

### Fit (Underfitting / Overfitting)
**Definition**: 
- **Underfitting**: Model is too simple, misses patterns (high bias)
- **Overfitting**: Model memorizes training data, fails on new data (high variance)
- **Good fit**: Model generalizes well to unseen data

**In this platform**: Model evaluation compares training vs validation metrics to detect fit issues. Cross-validation is used during training.

### Neural Network
**Definition**: A computing system inspired by biological neural networks, consisting of interconnected nodes (neurons) organized in layers.

**In this platform**: The deep learning models for NLP use transformer neural networks with attention mechanisms.

### Computer Vision
**Definition**: AI that enables machines to interpret and understand visual information from images or video.

**In this platform**: Processing review images (product photos) to detect quality issues or verify authenticity.

### Natural Language Processing (NLP)
**Definition**: AI that enables machines to understand, interpret, and generate human language.

**In this platform**: Core capability — sentiment analysis, entity extraction, summarization, translation all use NLP.

---

## 3. Data Types in AI Models

### By Label Status

| Type | Definition | Platform Example |
|------|-----------|-----------------|
| **Labeled Data** | Data with known correct answers (ground truth) | Reviews with human-assigned sentiment labels |
| **Unlabeled Data** | Raw data without annotations | New incoming reviews before analysis |

### By Structure

| Type | Definition | Platform Example |
|------|-----------|-----------------|
| **Structured** | Organized in rows/columns with defined schema | Review metadata (rating, date, user_id) |
| **Unstructured** | No predefined format | Free-text review content, images |
| **Semi-structured** | Some organization but flexible | JSON review objects with optional fields |

### By Format

| Type | Definition | Platform Example |
|------|-----------|-----------------|
| **Tabular** | Rows and columns (spreadsheet-like) | Review ratings database table |
| **Text** | Natural language content | Review body text |
| **Time-series** | Data points indexed by time | Daily review volume, sentiment trends |
| **Image** | Visual data (pixels) | Product photos attached to reviews |

---

## 4. Types of ML Learning

### Supervised Learning
**Definition**: Learning from labeled examples where the correct answer is known.

**In this platform**:
- **Classification**: Predicting review category (positive/negative/neutral), spam detection (spam/legitimate)
- **Regression**: Predicting exact star rating (1.0-5.0 continuous value)

```
Training Data: [review_text, features] → [known_label]
Prediction:    [new_review_text, features] → [predicted_label]
```

### Unsupervised Learning
**Definition**: Finding hidden patterns in data without labeled examples.

**In this platform**:
- **Clustering**: Grouping reviews by topic without predefined categories
- **Dimensionality Reduction**: Visualizing review embeddings in 2D space
- **Anomaly Detection**: Finding unusual review patterns

```
Training Data: [review_text, features] → discover groups/patterns
Output:        [cluster_id, anomaly_score]
```

### Reinforcement Learning
**Definition**: Learning through trial and error, receiving rewards or penalties for actions.

**In this platform**:
- Optimizing automated response quality based on customer satisfaction feedback
- The agent learns which response strategies lead to better outcomes

```
State:   [customer_complaint_context]
Action:  [chosen_response_strategy]
Reward:  [customer_satisfaction_score]
```

---

## 5. Foundation Models vs Traditional ML

| Aspect | Traditional ML | Foundation Models |
|--------|---------------|-------------------|
| **Training data needed** | Thousands of labeled examples | Pre-trained on billions of tokens |
| **Customization** | Train from scratch or fine-tune | Prompt engineering, RAG, fine-tuning |
| **Explainability** | Often interpretable (decision trees, linear models) | Black box, harder to explain |
| **Cost** | Lower inference cost per prediction | Higher per-token cost |
| **Use in platform** | Rating prediction, spam detection | Summarization, response generation |
| **When to choose** | Regulatory requirements, need explainability | Complex language tasks, generation |

---

## Summary

This platform is a living demonstration of AI/ML fundamentals. Each service module maps directly to exam concepts, making abstract terminology concrete through working code.
