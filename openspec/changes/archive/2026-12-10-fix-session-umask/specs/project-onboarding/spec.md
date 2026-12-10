# Spec Delta

## ADDED Requirements

### Requirement: Workload umask
Onboarding workloads SHALL follow the same umask rule as sessions: when the container runtime starts the workload's exec process with umask `0000`, the workload SHALL run with `022`, and any other umask SHALL be kept. This SHALL hold whether or not the container `PATH` could be read.

#### Scenario: Runtime starts the workload with umask 0000
- **WHEN** the container runtime starts an onboarding workload such as `npm ci` with umask `0000`
- **THEN** the files and directories the workload creates, such as `node_modules`, are not world-writable

#### Scenario: Runtime umask other than 0000 is kept
- **WHEN** the container runtime starts an onboarding workload with umask `022`
- **THEN** the workload runs with umask `022`

#### Scenario: Container PATH unknown
- **WHEN** the container `PATH` could not be read and the runtime starts the workload with umask `0000`
- **THEN** the workload still runs with umask `022`
