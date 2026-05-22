package repository

import (
	"context"
	"errors"
	"strconv"

	"developer-metrics-pipeline/aggregator/internal/domain"
	"developer-metrics-pipeline/aggregator/internal/usecase"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/smithy-go"
)

var ErrNotFound = errors.New("not found")

type DynamoRepository struct {
	client       *dynamodb.Client
	eventsTable  string
	summaryTable string
}

func NewDynamoRepository(client *dynamodb.Client, eventsTable string, summaryTable string) DynamoRepository {
	return DynamoRepository{client: client, eventsTable: eventsTable, summaryTable: summaryTable}
}

func (r DynamoRepository) SaveEvent(ctx context.Context, event domain.ProcessedEvent) error {
	item, err := attributevalue.MarshalMap(event)
	if err != nil {
		return err
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.eventsTable),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(event_id)"),
	})
	if isConditionalCheckFailed(err) {
		return usecase.ErrDuplicateEvent
	}
	return err
}

func (r DynamoRepository) UpdateSummary(ctx context.Context, event domain.ProcessedEvent) error {
	key := map[string]types.AttributeValue{
		"developer_id": &types.AttributeValueMemberS{Value: event.DeveloperID},
	}

	values := map[string]types.AttributeValue{
		":v":   &types.AttributeValueMemberN{Value: strconv.Itoa(event.Value)},
		":one": &types.AttributeValueMemberN{Value: "1"},
	}

	updateExpression := ""
	switch event.MetricType {
	case domain.MetricCommits:
		updateExpression = "ADD total_commits :v, events_processed :one"
	case domain.MetricPullRequests:
		updateExpression = "ADD total_pull_requests :v, events_processed :one"
	case domain.MetricReviewTimeMinutes:
		updateExpression = "ADD review_time_sum :v, review_time_count :one, events_processed :one"
	}

	_, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 aws.String(r.summaryTable),
		Key:                       key,
		UpdateExpression:          aws.String(updateExpression),
		ExpressionAttributeValues: values,
	})
	if err != nil {
		return err
	}

	_, err = r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:        aws.String(r.summaryTable),
		Key:              key,
		UpdateExpression: aws.String("SET last_activity = :timestamp"),
		ConditionExpression: aws.String(
			"attribute_not_exists(last_activity) OR last_activity < :timestamp",
		),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":timestamp": &types.AttributeValueMemberS{Value: event.Timestamp},
		},
	})
	if isConditionalCheckFailed(err) {
		return nil
	}
	return err
}

func (r DynamoRepository) ListEventsByDeveloper(ctx context.Context, developerID string) ([]domain.ProcessedEvent, error) {
	out, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.eventsTable),
		IndexName:              aws.String("developer_id-index"),
		KeyConditionExpression: aws.String("developer_id = :developer_id"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":developer_id": &types.AttributeValueMemberS{Value: developerID},
		},
	})
	if err != nil {
		return nil, err
	}

	events := make([]domain.ProcessedEvent, 0, len(out.Items))
	for _, item := range out.Items {
		var event domain.ProcessedEvent
		if err := attributevalue.UnmarshalMap(item, &event); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, nil
}

func (r DynamoRepository) GetSummary(ctx context.Context, developerID string) (domain.Summary, error) {
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.summaryTable),
		Key: map[string]types.AttributeValue{
			"developer_id": &types.AttributeValueMemberS{Value: developerID},
		},
	})
	if err != nil {
		return domain.Summary{}, err
	}
	if len(out.Item) == 0 {
		return domain.Summary{}, ErrNotFound
	}

	totalCommits := getInt(out.Item, "total_commits")
	totalPullRequests := getInt(out.Item, "total_pull_requests")
	reviewTimeSum := getInt(out.Item, "review_time_sum")
	reviewTimeCount := getInt(out.Item, "review_time_count")
	eventsProcessed := getInt(out.Item, "events_processed")

	avgReviewTime := 0.0
	if reviewTimeCount > 0 {
		avgReviewTime = float64(reviewTimeSum) / float64(reviewTimeCount)
	}

	return domain.Summary{
		DeveloperID:          developerID,
		TotalCommits:         totalCommits,
		TotalPullRequests:    totalPullRequests,
		AvgReviewTimeMinutes: avgReviewTime,
		EventsProcessed:      eventsProcessed,
		LastActivity:         getString(out.Item, "last_activity"),
	}, nil
}

func (r DynamoRepository) Health(ctx context.Context) error {
	_, err := r.client.DescribeTable(ctx, &dynamodb.DescribeTableInput{TableName: aws.String(r.eventsTable)})
	if err != nil {
		return err
	}
	_, err = r.client.DescribeTable(ctx, &dynamodb.DescribeTableInput{TableName: aws.String(r.summaryTable)})
	return err
}

func getInt(item map[string]types.AttributeValue, key string) int {
	value, ok := item[key].(*types.AttributeValueMemberN)
	if !ok {
		return 0
	}
	parsed, err := strconv.Atoi(value.Value)
	if err != nil {
		return 0
	}
	return parsed
}

func getString(item map[string]types.AttributeValue, key string) string {
	value, ok := item[key].(*types.AttributeValueMemberS)
	if !ok {
		return ""
	}
	return value.Value
}

func isConditionalCheckFailed(err error) bool {
	if err == nil {
		return false
	}
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		return apiErr.ErrorCode() == "ConditionalCheckFailedException"
	}
	return false
}
