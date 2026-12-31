# Showcase: Employee Onboarding

> **Status: Coming Soon**

A full end-to-end employee onboarding application demonstrating how ZenBPM orchestrates a real-world business process involving multiple departments, systems, and human approvals.

## Planned Architecture

```
                  ┌──────────────┐
                  │  Frontend    │  React app for HR staff
                  │  (React)     │
                  └──────┬───────┘
                         │
                  ┌──────┴───────┐
                  │  Backend     │  REST API, business logic
                  │  (Go / Node) │
                  └──────┬───────┘
                         │
           ┌─────────────┼─────────────┐
           │             │             │
    ┌──────┴──────┐ ┌────┴────┐ ┌─────┴─────┐
    │  ZenBPM     │ │ Workers │ │ External  │
    │  Engine     │ │  (Go)   │ │ Services  │
    └─────────────┘ └─────────┘ └───────────┘
```

## Process

> Draft: the process and the decision table are ready for review. The workers, the forms and the application around them are not written yet.

![The employee onboarding process with the lanes HR, Hiring manager, IT and Facilities](process/employee-onboarding.png)

| File | What it is |
|---|---|
| [`process/employee-onboarding.bpmn`](process/employee-onboarding.bpmn) | The process `employee-onboarding` |
| [`process/onboarding-package.dmn`](process/onboarding-package.dmn) | The decision `onboarding-package`: department and requested admin access give the equipment and the access level |

1. **Employment contract signed** (start). The instance starts with the variable `employee`: `name`, `email`, `department`, `manager`, `startDate`, `remote`.
2. **Send first-day invitation** (send task). The employee and the hiring manager get the invitation at once, so the employee knows when to come, whatever the state of the preparation.
3. **Provide onboarding details** (user task, assigned to `employee.manager`). While the task is open, a reminder goes out every 2 days, three times at most.
4. **Determine onboarding package** (business rule task, DMN).
5. **Approve privileged access** (user task, group `it-security`), only for the access level `privileged`. After a rejection the hiring manager is informed and the onboarding continues with standard access.
6. **In parallel:**
   - HR: register in payroll (service task)
   - IT: create user accounts (service task), set up workstation (user task, group `it-support`) with the equipment of the package
   - Facilities: prepare desk and access badge (user task, group `facilities`), skipped for a remote employee
7. **Confirm onboarding is ready** (user task, group `hr`).
8. **First working day** (timer on `employee.startDate`, a date and time with an offset such as `2027-02-01T09:00:00+01:00`).
9. **Send welcome message** (send task), **Employee onboarded** (end).

**Watch the start date** (event sub-process, does not interrupt): 3 days before the first working day it alerts HR, unless the onboarding is confirmed by then.

All e-mails are send tasks with the job type `send-email`; the input variable `template` tells the worker which message to send.

## Directory Structure

```
showcases/employee-onboarding/
├── frontend/       # React frontend
├── backend/        # API backend
├── workers/        # ZenBPM job workers
├── process/        # BPMN process definitions
└── docker-compose.yml
```

## Contributing

This showcase is under development. If you'd like to contribute, please open an issue in the [zenbpm-examples](https://github.com/pbinitiative/zenbpm-examples) repository.
