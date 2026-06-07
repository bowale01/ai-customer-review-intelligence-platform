# ─────────────────────────────────────────────
# Amazon Bedrock — Model Access
#
# Bedrock models require explicit access requests.
# This resource manages which foundation models
# your account can invoke.
#
# Note: Model access approval is near-instant for
# most models (Claude Haiku, Titan) but may take
# a few minutes for others.
# ─────────────────────────────────────────────

# Bedrock model invocation logging — tracks all
# model calls for audit and cost monitoring
resource "aws_cloudwatch_log_group" "bedrock_logs" {
  name              = "/aws/bedrock/${var.project_name}-${var.environment}"
  retention_in_days = 30
}

resource "aws_iam_role_policy" "bedrock_logging" {
  name = "bedrock-logging"
  role = aws_iam_role.app_role.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "logs:CreateLogGroup",
          "logs:CreateLogStream",
          "logs:PutLogEvents"
        ]
        Resource = "${aws_cloudwatch_log_group.bedrock_logs.arn}:*"
      }
    ]
  })
}

# ─────────────────────────────────────────────
# Bedrock Guardrails — content safety for AI outputs
# Blocks: PII, toxic content, prompt injection
# ─────────────────────────────────────────────

resource "aws_bedrock_guardrail" "review_guardrail" {
  name                      = "${var.project_name}-guardrail-${var.environment}"
  description               = "Safety guardrail for review platform AI responses"
  blocked_input_messaging   = "Your input contains content that cannot be processed."
  blocked_outputs_messaging = "The AI response was blocked for safety reasons."

  # Block sensitive information (PII)
  sensitive_information_policy_config {
    pii_entities_config {
      type   = "EMAIL"
      action = "BLOCK"
    }
    pii_entities_config {
      type   = "PHONE"
      action = "BLOCK"
    }
    pii_entities_config {
      type   = "CREDIT_DEBIT_CARD_NUMBER"
      action = "BLOCK"
    }
  }

  # Block toxic content
  content_policy_config {
    filters_config {
      type            = "HATE"
      input_strength  = "HIGH"
      output_strength = "HIGH"
    }
    filters_config {
      type            = "INSULTS"
      input_strength  = "MEDIUM"
      output_strength = "MEDIUM"
    }
    filters_config {
      type            = "PROMPT_ATTACK"
      input_strength  = "HIGH"
      output_strength = "NONE"
    }
  }
}
