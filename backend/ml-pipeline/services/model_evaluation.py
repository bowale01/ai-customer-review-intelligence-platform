"""
Model Evaluation Service — FM Performance Metrics (Domain 3.4)

Covers every evaluation metric on the AIF-C01 exam:
- ROUGE  (Recall-Oriented Understudy for Gisting Evaluation)
- BLEU   (Bilingual Evaluation Understudy)
- BERTScore
- LLM-as-a-Judge
- Human-in-the-loop evaluation
- Business objective alignment metrics

Exam Concepts Covered:
- Domain 3.4: All FM evaluation approaches and metrics
- Domain 3.4: Amazon Bedrock Model Evaluation
- Domain 3.4: Business objective alignment (task completion, user satisfaction)
"""

import re
from collections import Counter
from typing import Optional


class FMEvaluationService:
    """
    Evaluates foundation model outputs using standard NLP metrics.

    Why evaluation matters:
    - A model that sounds good may still be wrong (hallucination)
    - Business metrics (ROI, satisfaction) matter as much as technical metrics
    - Regular evaluation triggers retraining when quality drops
    """

    # ─────────────────────────────────────────────────────────────
    # ROUGE — measures overlap between generated and reference text
    # Best for: summarization evaluation
    # ─────────────────────────────────────────────────────────────

    def rouge_n(self, generated: str, reference: str, n: int = 1) -> dict:
        """
        ROUGE-N: Measures n-gram overlap between generated and reference text.

        ROUGE-1: unigram (word) overlap
        ROUGE-2: bigram overlap (pairs of consecutive words)

        Formula:
          Recall    = matching n-grams / total n-grams in reference
          Precision = matching n-grams / total n-grams in generated
          F1        = 2 * (P * R) / (P + R)

        Example:
          Generated:  "The battery life is poor"
          Reference:  "The battery does not last long"
          ROUGE-1 recall = 2/6 = 0.33 (shared: "the", "battery")

        Used in: Amazon Bedrock Model Evaluation, SageMaker Clarify
        """
        gen_ngrams = self._get_ngrams(generated, n)
        ref_ngrams = self._get_ngrams(reference, n)

        gen_count = Counter(gen_ngrams)
        ref_count = Counter(ref_ngrams)

        # Count overlapping n-grams
        overlap = sum((gen_count & ref_count).values())

        precision = overlap / len(gen_ngrams) if gen_ngrams else 0.0
        recall = overlap / len(ref_ngrams) if ref_ngrams else 0.0
        f1 = (2 * precision * recall / (precision + recall)
              if (precision + recall) > 0 else 0.0)

        return {
            "rouge_n": n,
            "precision": round(precision, 4),
            "recall": round(recall, 4),
            "f1": round(f1, 4),
            "interpretation": self._interpret_rouge(f1),
        }

    def rouge_l(self, generated: str, reference: str) -> dict:
        """
        ROUGE-L: Measures longest common subsequence (LCS).

        Better than ROUGE-N for capturing sentence-level structure.
        Does not require consecutive matches — just order preservation.

        Example:
          Generated:  "sound quality is amazing"
          Reference:  "the sound quality is truly amazing"
          LCS:        "sound quality is amazing" (length 4)
        """
        gen_tokens = generated.lower().split()
        ref_tokens = reference.lower().split()

        lcs_length = self._lcs_length(gen_tokens, ref_tokens)

        precision = lcs_length / len(gen_tokens) if gen_tokens else 0.0
        recall = lcs_length / len(ref_tokens) if ref_tokens else 0.0
        f1 = (2 * precision * recall / (precision + recall)
              if (precision + recall) > 0 else 0.0)

        return {
            "metric": "ROUGE-L",
            "lcs_length": lcs_length,
            "precision": round(precision, 4),
            "recall": round(recall, 4),
            "f1": round(f1, 4),
            "interpretation": self._interpret_rouge(f1),
        }

    # ─────────────────────────────────────────────────────────────
    # BLEU — measures precision of n-gram matches
    # Best for: translation evaluation
    # ─────────────────────────────────────────────────────────────

    def bleu(self, generated: str, reference: str, max_n: int = 4) -> dict:
        """
        BLEU (Bilingual Evaluation Understudy): Measures translation quality.

        Unlike ROUGE (recall-focused), BLEU is precision-focused:
        "Of the words the model generated, how many appear in the reference?"

        BLEU-4 is the standard — geometric mean of 1-gram to 4-gram precision.

        Score interpretation:
          < 0.10 = Almost useless
          0.10–0.19 = Hard to get the gist
          0.20–0.29 = The gist is clear
          0.30–0.40 = Understandable to good
          0.40–0.50 = High quality
          > 0.50 = Very high quality (near human)

        Used in: Amazon Translate evaluation, multilingual model assessment
        """
        gen_tokens = generated.lower().split()
        ref_tokens = reference.lower().split()

        # Brevity penalty — penalizes very short outputs
        bp = min(1.0, len(gen_tokens) / max(len(ref_tokens), 1))

        # Calculate precision for each n-gram level
        precisions = []
        for n in range(1, max_n + 1):
            gen_ngrams = Counter(self._get_ngrams(generated, n))
            ref_ngrams = Counter(self._get_ngrams(reference, n))

            overlap = sum((gen_ngrams & ref_ngrams).values())
            total = sum(gen_ngrams.values())

            precision = overlap / total if total > 0 else 0.0
            precisions.append(precision)

        # Geometric mean of precisions
        import math
        if all(p > 0 for p in precisions):
            log_avg = sum(math.log(p) for p in precisions) / len(precisions)
            bleu_score = bp * math.exp(log_avg)
        else:
            bleu_score = 0.0

        return {
            "metric": "BLEU",
            "bleu_score": round(bleu_score, 4),
            "brevity_penalty": round(bp, 4),
            "ngram_precisions": {
                f"bleu_{i+1}": round(p, 4)
                for i, p in enumerate(precisions)
            },
            "interpretation": self._interpret_bleu(bleu_score),
        }

    # ─────────────────────────────────────────────────────────────
    # BERTScore — semantic similarity using embeddings
    # Best for: when exact word match isn't enough
    # ─────────────────────────────────────────────────────────────

    def bertscore_approximate(self, generated: str, reference: str) -> dict:
        """
        BERTScore: Measures semantic similarity using contextual embeddings.

        Unlike ROUGE/BLEU (exact word matching), BERTScore understands meaning:
          "The battery is weak" ≈ "The battery life is poor"
          ROUGE would score this low (few exact matches)
          BERTScore would score this high (same meaning)

        Real BERTScore uses BERT embeddings and cosine similarity.
        This is a simplified approximation for demonstration.

        In production: Use Amazon Bedrock Model Evaluation which
        computes BERTScore using actual transformer embeddings.

        Domain 3.4: BERTScore as an FM evaluation metric
        """
        # Simplified: word overlap with synonym awareness
        gen_words = set(generated.lower().split())
        ref_words = set(reference.lower().split())

        # Exact matches
        exact_overlap = len(gen_words & ref_words)

        # Approximate semantic similarity (simplified)
        semantic_bonus = 0
        synonym_pairs = [
            ("poor", "weak"), ("great", "excellent"), ("bad", "terrible"),
            ("good", "nice"), ("fast", "quick"), ("slow", "sluggish"),
            ("broke", "broken"), ("amazing", "incredible"),
        ]
        for word1, word2 in synonym_pairs:
            if (word1 in gen_words and word2 in ref_words) or \
               (word2 in gen_words and word1 in ref_words):
                semantic_bonus += 1

        total_matches = exact_overlap + semantic_bonus
        precision = total_matches / len(gen_words) if gen_words else 0.0
        recall = total_matches / len(ref_words) if ref_words else 0.0
        f1 = (2 * precision * recall / (precision + recall)
              if (precision + recall) > 0 else 0.0)

        return {
            "metric": "BERTScore (approximate)",
            "precision": round(min(precision, 1.0), 4),
            "recall": round(min(recall, 1.0), 4),
            "f1": round(min(f1, 1.0), 4),
            "note": "Production: use Amazon Bedrock Model Evaluation for real BERTScore",
            "advantage_over_rouge": "Captures semantic similarity, not just exact word matches",
        }

    # ─────────────────────────────────────────────────────────────
    # LLM-as-a-Judge — use another LLM to evaluate outputs
    # Best for: complex, open-ended generation tasks
    # ─────────────────────────────────────────────────────────────

    def llm_as_judge_prompt(
        self,
        question: str,
        generated_answer: str,
        reference_answer: str,
    ) -> str:
        """
        LLM-as-a-Judge: Use a powerful LLM to evaluate another LLM's output.

        Domain 3.4: LLM-as-a-judge evaluation approach

        When to use:
        - ROUGE/BLEU can't capture quality of open-ended responses
        - Human evaluation is too expensive at scale
        - You need nuanced assessment (helpfulness, accuracy, tone)

        In production: Send this prompt to Bedrock Claude and parse the score.
        Amazon Bedrock Model Evaluation automates this process.
        """
        return f"""You are an expert evaluator assessing AI-generated responses.

Rate the following response on a scale of 1-5 for each criterion:
1. Accuracy (is the information correct?)
2. Completeness (does it fully answer the question?)
3. Clarity (is it easy to understand?)
4. Helpfulness (would this satisfy the user?)

Question: {question}

Generated Response: {generated_answer}

Reference Answer: {reference_answer}

Provide scores as JSON:
{{
  "accuracy": <1-5>,
  "completeness": <1-5>,
  "clarity": <1-5>,
  "helpfulness": <1-5>,
  "overall": <1-5>,
  "reasoning": "<brief explanation>"
}}"""

    # ─────────────────────────────────────────────────────────────
    # Business Objective Alignment Metrics (Domain 3.4)
    # ─────────────────────────────────────────────────────────────

    def calculate_business_metrics(self, interactions: list[dict]) -> dict:
        """
        Business objective alignment metrics.

        Domain 3.4: Task completion rate, user satisfaction, cost per interaction

        These matter as much as technical metrics — a model with 0.95 F1
        that costs $10/query and frustrates users is worse than a 0.85 F1
        model that costs $0.001/query and users love.
        """
        if not interactions:
            return {}

        total = len(interactions)
        completed = sum(1 for i in interactions if i.get("task_completed", False))
        satisfied = sum(1 for i in interactions if i.get("user_satisfied", False))
        total_cost = sum(i.get("cost_usd", 0) for i in interactions)
        total_tokens = sum(i.get("tokens_used", 0) for i in interactions)

        return {
            # Domain 3.4: Task completion rate
            "task_completion_rate": round(completed / total, 3),

            # Domain 3.4: User satisfaction
            "user_satisfaction_rate": round(satisfied / total, 3),

            # Domain 3.4: Cost per interaction
            "cost_per_interaction_usd": round(total_cost / total, 6),

            # Domain 1.3: Business metrics — ROI
            "avg_tokens_per_interaction": round(total_tokens / total),

            # Derived business metrics
            "total_interactions": total,
            "estimated_monthly_cost": round(total_cost * 30, 2),

            # Domain 2.2: Business value metrics
            "efficiency_score": round(completed / max(total_cost * 1000, 1), 3),
        }

    # ─────────────────────────────────────────────────────────────
    # Comprehensive Evaluation Report
    # ─────────────────────────────────────────────────────────────

    def evaluate_summary(
        self,
        generated_summary: str,
        reference_summary: str,
        original_reviews: list[str],
    ) -> dict:
        """
        Run all evaluation metrics on a generated review summary.

        This is what Amazon Bedrock Model Evaluation does automatically —
        it runs ROUGE, BLEU, BERTScore, and human evaluation in one job.
        """
        rouge1 = self.rouge_n(generated_summary, reference_summary, n=1)
        rouge2 = self.rouge_n(generated_summary, reference_summary, n=2)
        rougel = self.rouge_l(generated_summary, reference_summary)
        bleu_score = self.bleu(generated_summary, reference_summary)
        bert = self.bertscore_approximate(generated_summary, reference_summary)

        # Coverage: does the summary mention key topics from reviews?
        all_review_text = " ".join(original_reviews).lower()
        summary_words = set(generated_summary.lower().split())
        review_words = set(all_review_text.split())
        coverage = len(summary_words & review_words) / max(len(summary_words), 1)

        return {
            "rouge_1": rouge1,
            "rouge_2": rouge2,
            "rouge_l": rougel,
            "bleu": bleu_score,
            "bertscore": bert,
            "coverage_score": round(min(coverage, 1.0), 3),
            "overall_quality": self._overall_quality(
                rouge1["f1"], bleu_score["bleu_score"], bert["f1"]
            ),
            "recommendation": self._get_recommendation(
                rouge1["f1"], bleu_score["bleu_score"]
            ),
        }

    # ─────────────────────────────────────────────────────────────
    # Helpers
    # ─────────────────────────────────────────────────────────────

    def _get_ngrams(self, text: str, n: int) -> list:
        tokens = re.sub(r'[^\w\s]', '', text.lower()).split()
        return [tuple(tokens[i:i+n]) for i in range(len(tokens)-n+1)]

    def _lcs_length(self, seq1: list, seq2: list) -> int:
        m, n = len(seq1), len(seq2)
        dp = [[0] * (n + 1) for _ in range(m + 1)]
        for i in range(1, m + 1):
            for j in range(1, n + 1):
                if seq1[i-1] == seq2[j-1]:
                    dp[i][j] = dp[i-1][j-1] + 1
                else:
                    dp[i][j] = max(dp[i-1][j], dp[i][j-1])
        return dp[m][n]

    def _interpret_rouge(self, f1: float) -> str:
        if f1 >= 0.5: return "Excellent — high overlap with reference"
        if f1 >= 0.3: return "Good — reasonable overlap"
        if f1 >= 0.15: return "Fair — partial overlap"
        return "Poor — low overlap with reference"

    def _interpret_bleu(self, score: float) -> str:
        if score >= 0.5: return "Very high quality (near human)"
        if score >= 0.4: return "High quality"
        if score >= 0.3: return "Understandable to good"
        if score >= 0.2: return "Gist is clear"
        if score >= 0.1: return "Hard to get the gist"
        return "Almost useless"

    def _overall_quality(self, rouge_f1: float, bleu: float, bert_f1: float) -> str:
        avg = (rouge_f1 + bleu + bert_f1) / 3
        if avg >= 0.5: return "high"
        if avg >= 0.3: return "medium"
        return "low"

    def _get_recommendation(self, rouge_f1: float, bleu: float) -> str:
        if rouge_f1 < 0.2 and bleu < 0.1:
            return "Model quality is low — consider fine-tuning or switching to a larger model"
        if rouge_f1 < 0.3:
            return "Consider few-shot prompting or RAG to improve factual grounding"
        return "Model performance is acceptable — monitor for drift over time"
