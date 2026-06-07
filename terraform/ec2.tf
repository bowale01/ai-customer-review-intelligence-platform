# ─────────────────────────────────────────────
# EC2 — Go API Server (Production)
# Runs the Go binary on a t3.micro instance
# Includes: security group, key pair, user data script
# Cost: ~$8.50/month (t3.micro on-demand)
# ─────────────────────────────────────────────

# Get latest Amazon Linux 2023 AMI
data "aws_ami" "amazon_linux" {
  most_recent = true
  owners      = ["amazon"]

  filter {
    name   = "name"
    values = ["al2023-ami-*-x86_64"]
  }

  filter {
    name   = "virtualization-type"
    values = ["hvm"]
  }
}

# Security Group — allow HTTP (8080) and SSH (22)
resource "aws_security_group" "api_server" {
  name        = "${var.project_name}-api-sg-${var.environment}"
  description = "Allow HTTP and SSH access to the Go API server"
  vpc_id      = data.aws_vpc.default.id

  ingress {
    description = "HTTP API"
    from_port   = 8080
    to_port     = 8080
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }

  ingress {
    description = "SSH"
    from_port   = 22
    to_port     = 22
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }

  egress {
    description = "All outbound"
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }

  tags = {
    Name = "${var.project_name}-api-sg-${var.environment}"
  }
}

# Use the default VPC (your existing one)
data "aws_vpc" "default" {
  default = true
}

# Get a public subnet from default VPC
data "aws_subnets" "default" {
  filter {
    name   = "vpc-id"
    values = [data.aws_vpc.default.id]
  }

  filter {
    name   = "default-for-az"
    values = ["true"]
  }
}

# EC2 Instance — runs the Go API server
resource "aws_instance" "api_server" {
  ami                    = data.aws_ami.amazon_linux.id
  instance_type          = "t3.micro"
  subnet_id              = data.aws_subnets.default.ids[0]
  vpc_security_group_ids = [aws_security_group.api_server.id]
  iam_instance_profile   = aws_iam_instance_profile.app_profile.name

  associate_public_ip_address = true

  root_block_device {
    volume_size = 30
    volume_type = "gp3"
    encrypted   = true
  }

  user_data = base64encode(templatefile("${path.module}/userdata.sh", {
    aws_region             = var.aws_region
    dynamodb_table_reviews = aws_dynamodb_table.reviews.name
    dynamodb_table_analytics = aws_dynamodb_table.analytics.name
    s3_bucket_raw          = aws_s3_bucket.raw_data.bucket
    s3_bucket_models       = aws_s3_bucket.model_artifacts.bucket
    bedrock_model_id       = "anthropic.claude-3-haiku-20240307-v1:0"
    embedding_model_id     = "amazon.titan-embed-text-v2:0"
  }))

  tags = {
    Name = "${var.project_name}-api-server-${var.environment}"
  }
}
