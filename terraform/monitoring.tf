# ─────────────────────────────────────────────
# CloudWatch — Billing Alarm
# Alerts when monthly spend exceeds threshold
# ─────────────────────────────────────────────

resource "aws_cloudwatch_metric_alarm" "billing_alarm" {
  alarm_name          = "${var.project_name}-billing-alarm-${var.environment}"
  alarm_description   = "Alert when estimated charges exceed $${var.billing_alarm_threshold}"
  namespace           = "AWS/Billing"
  metric_name         = "EstimatedCharges"
  statistic           = "Maximum"
  period              = 21600 # 6 hours
  evaluation_periods  = 1
  threshold           = var.billing_alarm_threshold
  comparison_operator = "GreaterThanThreshold"
  treat_missing_data  = "notBreaching"

  dimensions = {
    Currency = "USD"
  }
}

# ─────────────────────────────────────────────
# CloudWatch — API Latency Dashboard
# ─────────────────────────────────────────────

resource "aws_cloudwatch_dashboard" "main" {
  dashboard_name = "${var.project_name}-${var.environment}"

  dashboard_body = jsonencode({
    widgets = [
      {
        type   = "metric"
        width  = 12
        height = 6
        properties = {
          title  = "Reviews Ingested (DynamoDB Writes)"
          region = var.aws_region
          period = 300
          stat   = "Sum"
          metrics = [
            ["AWS/DynamoDB", "SuccessfulRequestLatency",
              "TableName", aws_dynamodb_table.reviews.name,
              "Operation", "PutItem"]
          ]
        }
      },
      {
        type   = "metric"
        width  = 12
        height = 6
        properties = {
          title  = "Comprehend API Calls"
          region = var.aws_region
          period = 300
          stat   = "Sum"
          metrics = [
            ["AWS/Comprehend", "SuccessfulRequestCount"]
          ]
        }
      }
    ]
  })
}
