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
| [`process/onboarding-package.dmn`](process/onboarding-package.dmn) | The decision `onboarding-package`: department and requested admin access give the equipment, the access level and the orientation track |

1. **Employment contract signed** (start). The instance starts with the variable `employee`: `name`, `email`, `department`, `manager`, `startDate`, `remote`.
2. **Provide onboarding details** (user task, assigned to `employee.manager`). A reminder goes out after 2 days and the department head is notified after 5 days; neither interrupts the task.
3. **Determine onboarding package** (business rule task, DMN).
4. **Approve privileged access** (user task, group `it-security`), only for the access level `privileged`. A rejection returns the request to the hiring manager.
5. **In parallel:**
   - HR: register in payroll, schedule orientation (service tasks)
   - IT: create user accounts, order equipment (service tasks), set up workstation (user task, group `it-support`)
   - Facilities: prepare desk and access badge (user task, group `facilities`), skipped for a remote employee
6. **Confirm onboarding is ready** (user task, group `hr`).
7. **First working day** (timer on `employee.startDate`, a date and time with an offset such as `2027-02-01T09:00:00+01:00`).
8. **Send welcome message** (service task), **Hold welcome meeting** (user task, hiring manager), **Employee onboarded** (end).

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
