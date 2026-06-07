# ─────────────────────────────────────────────
# Kinesis — Real-time Review Stream
# Only created when enable_kinesis = true
# Cost: ~$15/month per shard — skip for demo
# ─────────────────────────────────────────────

resource "aws_kinesis_stream" "review_stream" {
  count = var.enable_kinesis ? 1 : 0

  name             = "${var.project_name}-review-stream-${var.environment}"
  shard_count      = 1
  retention_period = 24 # hours

  stream_mode_details {
    stream_mode = "PROVISIONED"
  }
}
