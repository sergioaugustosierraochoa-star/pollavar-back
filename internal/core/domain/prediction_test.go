package domain

import (
	"testing"
	"time"
)

func TestGlobalPredictionDefinitionFromTemplateDoesNotEnablePrizeWithoutConfig(t *testing.T) {
	now := time.Date(2026, time.June, 5, 12, 0, 0, 0, time.UTC)
	definition := GlobalPredictionDefinitionFromTemplate("pool-id", GlobalPredictionTemplate{
		Code:           "global_custom_prize",
		Label:          "Custom prize",
		ValueType:      GlobalPredictionValueTypeText,
		Enabled:        true,
		PointsEnabled:  true,
		PrizeEnabled:   true,
		Points:         5,
		SortOrder:      10,
		DefaultEnabled: true,
	}, now)

	if definition.PrizeEnabled ||
		definition.PrizeType != GlobalPredictionPrizeTypeNone ||
		definition.PrizeFixedAmountCents != 0 ||
		definition.PrizePercentage != 0 ||
		definition.PrizeSharePolicy != GlobalPredictionPrizeShareSplitEqual {
		t.Fatalf("definition should not enable a prize without amount config: %#v", definition)
	}
}
