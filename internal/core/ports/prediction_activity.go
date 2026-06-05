package ports

import "context"

type PredictionActivityReader interface {
	HasPoolPredictionActivity(ctx context.Context, poolID string) (bool, error)
}
