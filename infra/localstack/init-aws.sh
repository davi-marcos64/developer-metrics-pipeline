#!/usr/bin/env bash
set -euo pipefail

REGION="us-east-1"
ACCOUNT_ID="000000000000"
ENDPOINT="http://localhost:4566"

create_queue() {
  local name="$1"
  local attrs="${2:-}"
  if [ -z "$attrs" ]; then
    awslocal sqs create-queue --queue-name "$name" >/dev/null || true
  else
    awslocal sqs create-queue --queue-name "$name" --attributes "$attrs" >/dev/null || true
  fi
}

echo "Creating SQS queues..."
create_queue "raw-events-dlq" '{"VisibilityTimeout":"5"}'
create_queue "raw-events" "{\"VisibilityTimeout\":\"5\",\"RedrivePolicy\":\"{\\\"deadLetterTargetArn\\\":\\\"arn:aws:sqs:${REGION}:${ACCOUNT_ID}:raw-events-dlq\\\",\\\"maxReceiveCount\\\":\\\"3\\\"}\"}"

create_queue "processed-events-dlq" '{"VisibilityTimeout":"5"}'
create_queue "processed-events" "{\"VisibilityTimeout\":\"5\",\"RedrivePolicy\":\"{\\\"deadLetterTargetArn\\\":\\\"arn:aws:sqs:${REGION}:${ACCOUNT_ID}:processed-events-dlq\\\",\\\"maxReceiveCount\\\":\\\"3\\\"}\"}"

echo "Creating DynamoDB tables..."
awslocal dynamodb create-table \
  --table-name events \
  --attribute-definitions AttributeName=event_id,AttributeType=S AttributeName=developer_id,AttributeType=S \
  --key-schema AttributeName=event_id,KeyType=HASH \
  --global-secondary-indexes '[{"IndexName":"developer_id-index","KeySchema":[{"AttributeName":"developer_id","KeyType":"HASH"}],"Projection":{"ProjectionType":"ALL"}}]' \
  --billing-mode PAY_PER_REQUEST >/dev/null || true

awslocal dynamodb create-table \
  --table-name developer_summary \
  --attribute-definitions AttributeName=developer_id,AttributeType=S \
  --key-schema AttributeName=developer_id,KeyType=HASH \
  --billing-mode PAY_PER_REQUEST >/dev/null || true

echo "LocalStack resources ready."
