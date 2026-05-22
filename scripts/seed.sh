#!/usr/bin/env bash
set -euo pipefail

ENDPOINT="${AWS_ENDPOINT:-http://localhost:4566}"
export AWS_ACCESS_KEY_ID="${AWS_ACCESS_KEY_ID:-test}"
export AWS_SECRET_ACCESS_KEY="${AWS_SECRET_ACCESS_KEY:-test}"
export AWS_DEFAULT_REGION="${AWS_DEFAULT_REGION:-us-east-1}"
QUEUE_URL=$(aws --endpoint-url="$ENDPOINT" sqs get-queue-url --queue-name raw-events --query 'QueueUrl' --output text)

send() {
  local body="$1"
  aws --endpoint-url="$ENDPOINT" sqs send-message --queue-url "$QUEUE_URL" --message-body "$body" >/dev/null
}

echo "Sending sample events to raw-events..."

send '{"event_id":"11111111-1111-4111-8111-111111111111","developer_id":"dev-123","metric_type":"commits","value":10,"repository":"org/api","timestamp":"2026-04-15T10:30:00Z"}'
send '{"event_id":"22222222-2222-4222-8222-222222222222","developer_id":"dev-123","metric_type":"pull_requests","value":2,"repository":"org/api","timestamp":"2026-04-15T11:00:00Z"}'
send '{"event_id":"33333333-3333-4333-8333-333333333333","developer_id":"dev-123","metric_type":"review_time_minutes","value":45,"repository":"org/api","timestamp":"2026-04-15T11:30:00Z"}'
send '{"event_id":"44444444-4444-4444-8444-444444444444","developer_id":"dev-456","metric_type":"commits","value":7,"repository":"org/web","timestamp":"2026-04-15T12:00:00Z"}'
send '{"event_id":"55555555-5555-4555-8555-555555555555","developer_id":"dev-456","metric_type":"pull_requests","value":1,"repository":"org/web","timestamp":"2026-04-15T12:30:00Z"}'
send '{"event_id":"66666666-6666-4666-8666-666666666666","developer_id":"dev-456","metric_type":"review_time_minutes","value":30,"repository":"org/web","timestamp":"2026-04-15T13:00:00Z"}'
send '{"event_id":"77777777-7777-4777-8777-777777777777","developer_id":"dev-789","metric_type":"commits","value":20,"repository":"org/mobile","timestamp":"2026-04-15T13:30:00Z"}'
send '{"event_id":"88888888-8888-4888-8888-888888888888","developer_id":"dev-789","metric_type":"pull_requests","value":4,"repository":"org/mobile","timestamp":"2026-04-15T14:00:00Z"}'
send '{"event_id":"99999999-9999-4999-8999-999999999999","developer_id":"dev-789","metric_type":"review_time_minutes","value":70,"repository":"org/mobile","timestamp":"2026-04-15T14:30:00Z"}'
send '{"event_id":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa","developer_id":"dev-123","metric_type":"commits","value":12,"repository":"org/api","timestamp":"2026-04-16T10:30:00Z"}'
send '{"event_id":"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb","developer_id":"dev-123","metric_type":"review_time_minutes","value":65,"repository":"org/api","timestamp":"2026-04-16T11:30:00Z"}'
send '{"event_id":"cccccccc-cccc-4ccc-8ccc-cccccccccccc","developer_id":"dev-456","metric_type":"commits","value":3,"repository":"org/web","timestamp":"2026-04-16T12:30:00Z"}'
send '{"event_id":"dddddddd-dddd-4ddd-8ddd-dddddddddddd","developer_id":"dev-456","metric_type":"review_time_minutes","value":90,"repository":"org/web","timestamp":"2026-04-16T13:30:00Z"}'
send '{"event_id":"eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee","developer_id":"dev-789","metric_type":"commits","value":8,"repository":"org/mobile","timestamp":"2026-04-16T14:30:00Z"}'
send '{"event_id":"ffffffff-ffff-4fff-8fff-ffffffffffff","developer_id":"dev-789","metric_type":"pull_requests","value":5,"repository":"org/mobile","timestamp":"2026-04-16T15:30:00Z"}'
send '{"event_id":"12121212-1212-4121-8121-121212121212","developer_id":"dev-123","metric_type":"pull_requests","value":3,"repository":"org/api","timestamp":"2026-04-17T10:30:00Z"}'
send '{"event_id":"13131313-1313-4131-8131-131313131313","developer_id":"dev-456","metric_type":"commits","value":11,"repository":"org/web","timestamp":"2026-04-17T11:30:00Z"}'
send '{"event_id":"14141414-1414-4141-8141-141414141414","developer_id":"dev-789","metric_type":"review_time_minutes","value":40,"repository":"org/mobile","timestamp":"2026-04-17T12:30:00Z"}'

# eventos duplicados.
send '{"event_id":"11111111-1111-4111-8111-111111111111","developer_id":"dev-123","metric_type":"commits","value":10,"repository":"org/api","timestamp":"2026-04-15T10:30:00Z"}'
send '{"event_id":"33333333-3333-4333-8333-333333333333","developer_id":"dev-123","metric_type":"review_time_minutes","value":45,"repository":"org/api","timestamp":"2026-04-15T11:30:00Z"}'

# eventos inválidos. eles devem ir para raw-events-dlq depois de 3 tentativas.
send '{"event_id":"not-a-uuid","developer_id":"dev-999","metric_type":"commits","value":1,"repository":"org/bad","timestamp":"2026-04-15T10:30:00Z"}'
send '{"event_id":"15151515-1515-4151-8151-151515151515","developer_id":"","metric_type":"commits","value":1,"repository":"org/bad","timestamp":"2026-04-15T10:30:00Z"}'
send '{"event_id":"16161616-1616-4161-8161-161616161616","developer_id":"dev-999","metric_type":"review_time_minutes","value":2000,"repository":"org/bad","timestamp":"2026-04-15T10:30:00Z"}'

echo "Seed finished."
echo "Try: curl http://localhost:8080/metrics/dev-123/summary"
