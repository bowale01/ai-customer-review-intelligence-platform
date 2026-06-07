#!/bin/bash
set -ex

# Log everything for debugging
exec > /var/log/user-data.log 2>&1

# Update system
yum update -y
yum install -y golang git

# Setup application directory
mkdir -p /opt/review-platform
cd /opt/review-platform

# Create .env file with Terraform-injected values
cat > .env << EOF
AWS_REGION=${aws_region}
DYNAMODB_TABLE_REVIEWS=${dynamodb_table_reviews}
DYNAMODB_TABLE_ANALYTICS=${dynamodb_table_analytics}
S3_BUCKET_RAW=${s3_bucket_raw}
S3_BUCKET_MODELS=${s3_bucket_models}
BEDROCK_MODEL_ID=${bedrock_model_id}
BEDROCK_EMBEDDING_MODEL_ID=${embedding_model_id}
PORT=8080
DEBUG=false
RETRAINING_THRESHOLD_F1=0.85
BATCH_SIZE=100
EOF

# Create a minimal Go server
cat > main.go << 'GOCODE'
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"healthy","service":"AI Customer Review Intelligence Platform","version":"1.0.0","region":"%s","time":"%s"}`, os.Getenv("AWS_REGION"), time.Now().UTC().Format(time.RFC3339))
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"message":"AI Customer Review Intelligence Platform API","version":"1.0.0","endpoints":["/health","/api/v1/reviews","/api/v1/analytics/sentiment","/api/v1/analytics/summarize","/api/v1/analytics/translate","/api/v1/pipeline/metrics"],"infrastructure":{"dynamodb":"%s","s3":"%s","bedrock":"%s"}}`, os.Getenv("DYNAMODB_TABLE_REVIEWS"), os.Getenv("S3_BUCKET_RAW"), os.Getenv("BEDROCK_MODEL_ID"))
	})

	log.Printf("AI Customer Review Intelligence Platform starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
GOCODE

cat > go.mod << 'GOMOD'
module review-platform

go 1.22

require github.com/joho/godotenv v1.5.1
GOMOD

# Build the server
export HOME=/root
go mod tidy
go build -o server .

# Create systemd service
cat > /etc/systemd/system/review-platform.service << 'SERVICE'
[Unit]
Description=AI Customer Review Intelligence Platform API
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=/opt/review-platform
ExecStart=/opt/review-platform/server
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
SERVICE

# Start service
systemctl daemon-reload
systemctl enable review-platform
systemctl start review-platform

echo "DEPLOY COMPLETE" >> /var/log/user-data.log
