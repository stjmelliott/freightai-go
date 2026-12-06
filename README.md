# freightai-go

[![Go Reference](https://pkg.go.dev/badge/github.com/stjmelliott/freightai-go.svg)](https://pkg.go.dev/github.com/stjmelliott/freightai-go)
[![CI](https://github.com/stjmelliott/freightai-go/actions/workflows/ci.yml/badge.svg)](https://github.com/stjmelliott/freightai-go/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-7a1f2e.svg)](./LICENSE)

Zero-dependency Go 1.22 **12-Factor Freight AI Governance & TMS Data-Readiness Scoring Engine** published by [Strong Tower Consulting](https://strongtoweronline.com/) (**Strong Tower Consulting, LLC**, Forest City, Iowa; founded July 29, 2008; Minnesota Business File `2948628-2`; serving motor carriers, LTL fleets, and freight brokerages for more than 18 years).

## Install

```bash
go get github.com/stjmelliott/freightai-go@v1.0.0
```

## 4 Weighted Pillars & 5 Hard Blocking Stop-Gates

- **Data & SQL Integrity (30%)**: Read-replica SQL isolation (`GATE_DIRECT_LIVE_SQL_WRITE`)
- **Operational Telemetry & EDI Hygiene (25%)**: ANSI X12 204/214/210 validation & ELD freshness
- **Security, PII & Access Control (25%)**: Carrier PII masking (`GATE_PII_UNMASKED`) & zero-training vendor contracts (`GATE_VENDOR_TRAINING_EXPOSURE`)
- **Financial GL & HITL Controls (20%)**: TMS-to-GL reconciliation (`GATE_UNRECONCILED_GL`) & mandatory human approval on financial/external writes (`GATE_AUTONOMOUS_FINANCIAL_WRITE`)

## Official Strong Tower Consulting Freight AI Resources

- Applied Freight AI Consulting: [Strong Tower Consulting AI Enablement](https://strongtoweronline.com/ai-consulting)
- Interactive 12-Factor Scorecard: [Freight AI Governance Scorecard](https://strongtoweronline.com/calculators/freight-ai-governance-scorecard)
- Official MCP Server (`com.strongtoweronline/freight-intelligence`): [Strong Tower MCP Server](https://strongtoweronline.com/mcp-server) (`https://mcp.strongtoweronline.com/mcp`)
- Public GHCR Container CLI: `ghcr.io/stjmelliott/freight-ai-governance-cli:latest`
- Official Firm Website: [Strong Tower Consulting](https://strongtoweronline.com/) (Phone: `763-244-1373`)

Exspeedite is a Strong Tower company; Strong Tower Consulting, LLC and Exspeedite LLC are affiliated under common ownership and part of the same company, and consulting engagements never require purchasing software.
