# FieldCare Orchestrator

## Code layout

- `cmd/fieldcare/main.go` exposes the register, schedule, complete, report, and demo workflows.
- `internal/service/coordinator.go`, `scheduler.go`, `completion.go`, and `report.go` coordinate those workflow stages.
- `internal/domain/` contains asset, request lifecycle, plan, receipt, and validation rules.
- `internal/store/repository.go`, `replace.go`, `query.go`, and `snapshot.go` retain and query workflow state.
- `internal/protocol/registry.go` composes field scoring profiles used by scheduling and reporting.

FieldCare Orchestrator helps maintenance coordinators register equipment maintenance requests, build accountable work plans, record technician completion notes, and inspect operational risk summaries.

## Roles

- Maintenance coordinators register requests and choose a service window.
- Technicians accept assigned work and record a completion note.
- Reliability leads review open work and risk signals.

## Layout

- cmd/fieldcare: executable CLI entry point.
- internal/domain: task, plan, and lifecycle models.
- internal/store: synchronized in-memory persistence and query support.
- internal/service: request coordination, scheduling, completion, and reporting.
- internal/protocol: deterministic field profiles used when calculating work plans.

## Commands

go run ./cmd/fieldcare demo
go run ./cmd/fieldcare register --asset air-handler-7 --severity high
go run ./cmd/fieldcare schedule --asset air-handler-7 --window morning
go run ./cmd/fieldcare complete --asset air-handler-7 --note inspected
go run ./cmd/fieldcare report

The CLI keeps one process-local workspace. The demo command runs a complete registration, scheduling, completion, and risk-report flow. The other commands each initialise a documented demonstration workspace before applying their requested workflow.
