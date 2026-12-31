# Showcase: Employee Onboarding

A process that takes a new employee from the signed contract to the first working day. It involves four departments, one approval, a decision table, timers and e-mails, and it runs with the ZenBPM UI as the task list: there is no application around it.

![The employee onboarding process with the lanes HR, Hiring manager, IT and Facilities](process/employee-onboarding.png)

## What it shows

| BPMN and DMN | Where |
|---|---|
| User tasks with forms, assigned to a person or to a group | *Provide onboarding details*, *Approve privileged access*, *Set up workstation*, *Prepare desk and access badge*, *Confirm onboarding is ready* |
| Service tasks | *Register in payroll*, *Create user accounts* |
| Send tasks served by one worker | every e-mail: the job type is `send-email`, the variable `template` names the message |
| Business rule task with a DMN decision table | *Determine onboarding package* |
| Exclusive and parallel gateways | the approval, the three departments working in parallel, the skipped desk for a remote employee |
| Timers | a repeating reminder on a user task, a wait for a date from a variable, a start event of an event sub-process |
| Event sub-process that does not interrupt | *Watch the start date* |

## The process

1. **Employment contract signed** (start). The instance starts with the variable `employee`: `name`, `email`, `department`, `manager`, `startDate`, `remote`.
2. **Send first-day invitation** (send task). The employee and the hiring manager get the invitation at once, so the employee knows when to come, whatever the state of the preparation.
3. **Provide onboarding details** (user task, assigned to `employee.manager`). While the task is open, a reminder goes out every 2 days, three times at most.
4. **Determine onboarding package** (business rule task). The decision `onboarding-package` reads the department and the requested administrator access and returns the equipment and the access level.
5. **Approve privileged access** (user task, group `it-security`), only for the access level `privileged`. After a rejection the hiring manager is informed and the onboarding continues with standard access.
6. **In parallel:**
   - HR: register in payroll (service task)
   - IT: create user accounts (service task), set up workstation (user task, group `it-support`) with the equipment of the package
   - Facilities: prepare desk and access badge (user task, group `facilities`), skipped for a remote employee
7. **Confirm onboarding is ready** (user task, group `hr`).
8. **First working day** (timer on `employee.startDate`).
9. **Send welcome message** (send task), **Employee onboarded** (end).

**Watch the start date** (event sub-process): 3 days before the first working day it alerts HR, unless the onboarding is confirmed by then. The main flow goes on.

## Run it

All stacks in this repository use the same ports, so stop any other one first. Then, in this folder:

```bash
docker compose up -d
```

This starts the engine and the UI, deploys the decision and the process, and builds and runs the workers. Follow the workers in a second terminal:

```bash
docker compose logs -f workers
```

Start an instance. `startDate` is a date and time with an offset:

```bash
curl -X POST http://localhost:8080/v1/process-instances \
  -H "Content-Type: application/json" \
  -d '{
    "bpmnProcessId": "employee-onboarding",
    "variables": {
      "employee": {
        "name": "Jana Novak",
        "email": "jana.novak@example.com",
        "department": "engineering",
        "manager": "petr.svoboda",
        "startDate": "2027-03-01T09:00:00+01:00",
        "remote": false
      }
    }
  }'
```

Then open http://localhost:9000, open the instance of **Employee onboarding** and complete its user tasks on the **Jobs** tab. The workers complete the other tasks and write what they did to their log.

Things to try:

- Answer **Yes** to administrator access in *Provide onboarding details*: for `engineering`, and for every department except `sales`, IT security is asked to approve. Reject it and the accounts are created with standard access.
- Start an instance with `"remote": true`: Facilities gets no task.
- Start an instance with a `startDate` less than 3 days away: HR is alerted at once.
- Use a `startDate` in the past: the process does not wait before the welcome message.

Stop everything with `docker compose down`.

### With the Java workers

The same workers exist in Go and in Java. `docker compose up -d` runs the Go ones. To run the Java ones instead, add the second compose file:

```bash
docker compose -f docker-compose.yml -f docker-compose.java.yml up -d --build
```

`--build` is needed when you switch, because both variants build the same service.

## Workers

The workers do no real work. Each one writes a line to the console and completes its job. They are written twice, in Go ([`workers/go/`](workers/go/)) and in Java with Spring Boot ([`workers/java/`](workers/java/)), and both do the same.

| Job type | Used by | What it writes | Variables it returns |
|---|---|---|---|
| `send-email` | the five send tasks | the template, the recipient and the employee | none |
| `register-in-payroll` | *Register in payroll* | the employee and a payroll number | `payrollId` |
| `create-user-accounts` | *Create user accounts* | the account name and the access level | `username` |

Run one variant at a time. If workers of both languages are connected, nothing breaks: the engine gives each job to exactly one worker and spreads the jobs of a type among the workers subscribed to it, so some jobs would be logged by the Go workers and some by the Java ones.

## Files

```
showcases/employee-onboarding/
├── process/
│   ├── employee-onboarding.bpmn    # The process, with the forms of its user tasks
│   ├── onboarding-package.dmn      # The decision table
│   └── employee-onboarding.png     # The diagram on this page
├── workers/
│   ├── go/                         # Job workers in Go
│   └── java/                       # The same job workers in Java (Spring Boot)
├── docker-compose.yml              # Engine, UI, deployment and the Go workers
└── docker-compose.java.yml         # Override: the Java workers instead
```
