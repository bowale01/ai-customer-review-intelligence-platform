# ─────────────────────────────────────────────
# SageMaker — Notebook Instance (for ML experimentation)
# Cost: ~$0.05/hour (ml.t3.medium) — destroy after screenshot
# ─────────────────────────────────────────────

resource "aws_sagemaker_notebook_instance" "ml_notebook" {
  name                  = "${var.project_name}-notebook-${var.environment}"
  instance_type         = "ml.t3.medium"
  role_arn              = aws_iam_role.app_role.arn
  direct_internet_access = "Enabled"

  tags = {
    Name = "${var.project_name}-notebook-${var.environment}"
  }
}
