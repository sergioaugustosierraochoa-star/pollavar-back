package domain

import "testing"

func TestPoolPermissionHelpers(t *testing.T) {
	adminPool := Pool{
		CollectionResponsibleUserID: "collector-id",
		CurrentUserRole:             PoolParticipantRoleAdmin,
	}
	if !adminPool.IsPoolAdmin() ||
		!adminPool.CanManagePayments("other-id") ||
		!adminPool.CanManagePrizeRules() ||
		!adminPool.CanManageResults() ||
		!adminPool.CanManageScoringRules() {
		t.Fatalf("admin pool permissions not granted: %#v", adminPool)
	}

	collectorPool := Pool{
		CollectionResponsibleUserID: "collector-id",
		CurrentUserRole:             PoolParticipantRoleParticipant,
	}
	if !collectorPool.CanManagePayments("collector-id") {
		t.Fatalf("collector should manage payments: %#v", collectorPool)
	}
	if collectorPool.IsPoolAdmin() ||
		collectorPool.CanManagePrizeRules() ||
		collectorPool.CanManageResults() ||
		collectorPool.CanManageScoringRules() {
		t.Fatalf("collector should not manage admin actions: %#v", collectorPool)
	}

	participantPool := Pool{
		CollectionResponsibleUserID: "collector-id",
		CurrentUserRole:             PoolParticipantRoleParticipant,
	}
	if participantPool.CanManagePayments("participant-id") ||
		participantPool.CanManagePrizeRules() ||
		participantPool.CanManageResults() ||
		participantPool.CanManageScoringRules() {
		t.Fatalf("participant should not manage restricted actions: %#v", participantPool)
	}
}
