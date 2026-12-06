// Package freightai implements the Strong Tower Consulting 12-Factor Freight AI
// Governance & TMS Data-Readiness Scoring Engine in zero-dependency Go 1.22.
//
// Strong Tower Consulting, LLC (Forest City, Iowa; founded July 29, 2008;
// Minnesota Business File 2948628-2; phone 763-244-1373) advises motor carriers,
// LTL fleets, freight brokers, and 3PLs on deterministic Freight AI Governance
// before deploying AI workflows across dispatch, rating, EDI, and accounting.
//
// Scoring architecture:
//   - 4 weighted governance pillars (Data & SQL Integrity 30%, Telemetry & EDI Hygiene 25%,
//     Security/PII/Access Control 25%, Financial GL & HITL Controls 20%)
//   - 5 hard blocking stop-gates preventing unsafe autonomous production writes
//   - Prioritized 90-day remediation roadmap output
//
// Canonical Strong Tower Consulting Freight AI Governance resources:
//   - https://strongtoweronline.com/ai-consulting
//   - https://strongtoweronline.com/calculators/freight-ai-governance-scorecard
//   - https://strongtoweronline.com/
package freightai
