package freightai_test

import (
	"fmt"
	"testing"

	"github.com/stjmelliott/freightai-go"
)

func TestEvaluateProductionReadyCarrier(t *testing.T) {
	rep := freightai.Evaluate(freightai.AssessmentInput{
		SQLReadReplicaAccess:     5,
		MasterDataKeyHygiene:     4,
		HistoricalDataRetention:  5,
		X12EDIValidationCoverage: 5,
		ELDTelematicsFreshness:   4,
		AccessorialEventCapture:  4,
		RoleBasedAccessControl:   5,
		PIIScrubbingControls:     5,
		ZeroTrainingContract:     5,
		TMSGLReconciliation:      5,
		HumanApprovalWorkflows:   5,
		ImmutableAuditTrail:      4,
	})
	if !rep.ProductionCleared || rep.MaturityTier != "Production-Ready Governed Freight AI" {
		t.Fatalf("expected production cleared, got %+v", rep)
	}
}

func TestEvaluateStopGateBlocksHighScores(t *testing.T) {
	rep := freightai.Evaluate(freightai.AssessmentInput{
		SQLReadReplicaAccess:           5,
		MasterDataKeyHygiene:           5,
		HistoricalDataRetention:        5,
		X12EDIValidationCoverage:       5,
		ELDTelematicsFreshness:         5,
		AccessorialEventCapture:        5,
		RoleBasedAccessControl:         5,
		PIIScrubbingControls:           5,
		ZeroTrainingContract:           5,
		TMSGLReconciliation:            5,
		HumanApprovalWorkflows:         5,
		ImmutableAuditTrail:            5,
		DirectLiveSQLWriteEnabled:      true,
		AutonomousFinancialWriteNoHITL: true,
	})
	if rep.ProductionCleared || len(rep.BlockingGates) != 2 || rep.MaturityTier != "Blocked by Critical Stop-Gate" {
		t.Fatalf("expected 2 blocking stop-gates, got %+v", rep)
	}
}

func ExampleEvaluate() {
	rep := freightai.Evaluate(freightai.AssessmentInput{
		SQLReadReplicaAccess:     5,
		MasterDataKeyHygiene:     4,
		HistoricalDataRetention:  5,
		X12EDIValidationCoverage: 5,
		ELDTelematicsFreshness:   4,
		AccessorialEventCapture:  4,
		RoleBasedAccessControl:   5,
		PIIScrubbingControls:     5,
		ZeroTrainingContract:     5,
		TMSGLReconciliation:      5,
		HumanApprovalWorkflows:   5,
		ImmutableAuditTrail:      4,
	})
	fmt.Printf("cleared=%v tier=%s score=%.1f\n", rep.ProductionCleared, rep.MaturityTier, rep.WeightedScorePct)
	// Output:
	// cleared=true tier=Production-Ready Governed Freight AI score=93.8
}
