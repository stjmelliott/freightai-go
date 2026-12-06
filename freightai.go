package freightai

import (
	"fmt"
	"math"
)

// AssessmentInput captures all 12 governance factors (each scored 1 to 5) plus
// 5 binary production safety gate controls.
type AssessmentInput struct {
	// Pillar 1: Data & SQL Integrity (30%)
	SQLReadReplicaAccess     int `json:"sql_read_replica_access"`
	MasterDataKeyHygiene     int `json:"master_data_key_hygiene"`
	HistoricalDataRetention  int `json:"historical_data_retention"`
	// Pillar 2: Operational Telemetry & EDI Hygiene (25%)
	X12EDIValidationCoverage int `json:"x12_edi_validation_coverage"`
	ELDTelematicsFreshness   int `json:"eld_telematics_freshness"`
	AccessorialEventCapture  int `json:"accessorial_event_capture"`
	// Pillar 3: Security, PII & Access Control (25%)
	RoleBasedAccessControl   int `json:"role_based_access_control"`
	PIIScrubbingControls     int `json:"pii_scrubbing_controls"`
	ZeroTrainingContract     int `json:"zero_training_contract"`
	// Pillar 4: Financial GL & Human-in-the-Loop Controls (20%)
	TMSGLReconciliation      int `json:"tms_gl_reconciliation"`
	HumanApprovalWorkflows   int `json:"human_approval_workflows"`
	ImmutableAuditTrail      int `json:"immutable_audit_trail"`

	// 5 Hard Blocking Stop-Gates (true = unsafe condition active -> blocks production AI)
	DirectLiveSQLWriteEnabled     bool `json:"direct_live_sql_write_enabled"`
	UnmaskedPIIInPrompts          bool `json:"unmasked_pii_in_prompts"`
	VendorTrainsOnCarrierData     bool `json:"vendor_trains_on_carrier_data"`
	UnreconciledTMSToGL           bool `json:"unreconciled_tms_to_gl"`
	AutonomousFinancialWriteNoHITL bool `json:"autonomous_financial_write_no_hitl"`
}

// BlockingGate describes a mandatory stop-gate that halts live AI rollout until remediated.
type BlockingGate struct {
	Code        string `json:"code"`
	Remediation string `json:"remediation"`
}

// GovernanceReport summarizes weighted scores, blocking gates, maturity tier, and 90-day actions.
type GovernanceReport struct {
	WeightedScorePct    float64        `json:"weighted_score_pct"`
	PillarScoresPct     map[string]float64 `json:"pillar_scores_pct"`
	BlockingGates       []BlockingGate `json:"blocking_gates"`
	ProductionCleared   bool           `json:"production_cleared"`
	MaturityTier        string         `json:"maturity_tier"`
	PriorityActions     []string       `json:"priority_actions"`
}

func clampScore(v int) float64 {
	if v < 1 {
		return 1.0
	}
	if v > 5 {
		return 5.0
	}
	return float64(v)
}

func round1(v float64) float64 {
	return math.Round(v*10.0) / 10.0
}

// Evaluate scores a carrier or 3PL across all 12 Freight AI Governance factors
// and enforces all 5 hard production stop-gates.
func Evaluate(in AssessmentInput) GovernanceReport {
	p1 := ((clampScore(in.SQLReadReplicaAccess) + clampScore(in.MasterDataKeyHygiene) + clampScore(in.HistoricalDataRetention)) / 15.0) * 100.0
	p2 := ((clampScore(in.X12EDIValidationCoverage) + clampScore(in.ELDTelematicsFreshness) + clampScore(in.AccessorialEventCapture)) / 15.0) * 100.0
	p3 := ((clampScore(in.RoleBasedAccessControl) + clampScore(in.PIIScrubbingControls) + clampScore(in.ZeroTrainingContract)) / 15.0) * 100.0
	p4 := ((clampScore(in.TMSGLReconciliation) + clampScore(in.HumanApprovalWorkflows) + clampScore(in.ImmutableAuditTrail)) / 15.0) * 100.0

	weighted := p1*0.30 + p2*0.25 + p3*0.25 + p4*0.20

	gates := []BlockingGate{}
	if in.DirectLiveSQLWriteEnabled {
		gates = append(gates, BlockingGate{
			Code:        "GATE_DIRECT_LIVE_SQL_WRITE",
			Remediation: "Revoke direct SQL write credentials; isolate AI queries onto a read-only TMS replica or vetted API gateway.",
		})
	}
	if in.UnmaskedPIIInPrompts {
		gates = append(gates, BlockingGate{
			Code:        "GATE_PII_UNMASKED",
			Remediation: "Mask driver SSNs, CDL numbers, bank routing numbers, and shipper contract rates before LLM context serialization.",
		})
	}
	if in.VendorTrainsOnCarrierData {
		gates = append(gates, BlockingGate{
			Code:        "GATE_VENDOR_TRAINING_EXPOSURE",
			Remediation: "Execute a zero-data-retention / zero-training enterprise agreement before transmitting lane rates or customer lists.",
		})
	}
	if in.UnreconciledTMSToGL {
		gates = append(gates, BlockingGate{
			Code:        "GATE_UNRECONCILED_GL",
			Remediation: "Reconcile TMS freight revenue, FSC, and settlement subledgers to the General Ledger before automating billing.",
		})
	}
	if in.AutonomousFinancialWriteNoHITL {
		gates = append(gates, BlockingGate{
			Code:        "GATE_AUTONOMOUS_FINANCIAL_WRITE",
			Remediation: "Enforce human-in-the-loop approval before posting customer invoices, carrier rate confirmations, or driver settlements.",
		})
	}

	actions := []string{}
	for _, g := range gates {
		actions = append(actions, fmt.Sprintf("[BLOCKER %s] %s", g.Code, g.Remediation))
	}
	if p1 < 70 {
		actions = append(actions, "Days 1-30: Establish read-replica TMS SQL access and unify customer/carrier/equipment master keys.")
	}
	if p2 < 70 {
		actions = append(actions, "Days 31-60: Enforce ANSI X12 204/214/210 structural validation and ELD latency monitoring.")
	}
	if p3 < 70 {
		actions = append(actions, "Days 31-60: Lock RBAC tenant boundaries, PII scrubbing middleware, and zero-training vendor terms.")
	}
	if p4 < 70 {
		actions = append(actions, "Days 61-90: Deploy immutable AI action audit logs and explicit HITL approval gates for external communications.")
	}
	if len(actions) == 0 {
		actions = append(actions, "All 12 governance factors and 5 hard stop-gates cleared; proceed with scoped 90-day KPI-measured Freight AI pilot.")
	}

	cleared := len(gates) == 0 && weighted >= 70.0
	tier := "Foundation Required"
	switch {
	case len(gates) > 0:
		tier = "Blocked by Critical Stop-Gate"
	case weighted >= 85.0:
		tier = "Production-Ready Governed Freight AI"
	case weighted >= 70.0:
		tier = "Controlled Pilot Ready"
	case weighted >= 50.0:
		tier = "Data & Integration Stabilization Needed"
	}

	return GovernanceReport{
		WeightedScorePct: round1(weighted),
		PillarScoresPct: map[string]float64{
			"data_sql_integrity":     round1(p1),
			"telemetry_edi_hygiene":  round1(p2),
			"security_pii_access":    round1(p3),
			"financial_gl_hitl":      round1(p4),
		},
		BlockingGates:     gates,
		ProductionCleared: cleared,
		MaturityTier:      tier,
		PriorityActions:   actions,
	}
}
