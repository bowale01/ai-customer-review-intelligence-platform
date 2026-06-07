# ─────────────────────────────────────────────
# DynamoDB — Reviews Table
# Partition key: product_id
# Sort key:      review_id
# GSI 1: query by user_id + time
# GSI 2: query by product_id + time (trend analysis)
# ─────────────────────────────────────────────

resource "aws_dynamodb_table" "reviews" {
  name         = "${var.project_name}-reviews-${var.environment}"
  billing_mode = "PAY_PER_REQUEST" # On-demand — no cost when idle

  hash_key  = "product_id"
  range_key = "review_id"

  attribute {
    name = "product_id"
    type = "S"
  }

  attribute {
    name = "review_id"
    type = "S"
  }

  attribute {
    name = "user_id"
    type = "S"
  }

  attribute {
    name = "ingested_at"
    type = "S"
  }

  # Query reviews by user
  global_secondary_index {
    name            = "user-index"
    hash_key        = "user_id"
    range_key       = "ingested_at"
    projection_type = "ALL"
  }

  # Query reviews by product over time (trend analysis)
  global_secondary_index {
    name            = "time-index"
    hash_key        = "product_id"
    range_key       = "ingested_at"
    projection_type = "ALL"
  }

  server_side_encryption {
    enabled = true
  }

  point_in_time_recovery {
    enabled = true
  }
}

# ─────────────────────────────────────────────
# DynamoDB — Analytics Table
# Stores aggregated metrics, model performance scores
# ─────────────────────────────────────────────

resource "aws_dynamodb_table" "analytics" {
  name         = "${var.project_name}-analytics-${var.environment}"
  billing_mode = "PAY_PER_REQUEST"

  hash_key  = "metric_type"
  range_key = "timestamp"

  attribute {
    name = "metric_type"
    type = "S"
  }

  attribute {
    name = "timestamp"
    type = "S"
  }

  server_side_encryption {
    enabled = true
  }
}
