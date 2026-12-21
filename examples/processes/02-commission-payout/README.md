# Process 02: Commission Payout

A commission payout approval process that demonstrates AI-assisted pre-validation using OpenAI and user tasks for manual approval.

Adapted from the [zenbpm-workshop-workers](https://github.com/pbinitiative/zenbpm-workshop-workers).

## What You'll Learn

- How to use **user tasks** for human interaction (form filling, approval)
- How to integrate an **external AI service** (OpenAI) via the `openai-connector` worker
- How to use **exclusive gateways** for conditional branching
- How to compose **multiple workers** in a single process

## Process Flow

```
[Commission Request] --> [Fill In Request Form] --> [AI Pre-Check] --> <AI OK?>
                               ^                                          |
                               |--- No (NOT_OK) --------------------------|
                                                                          |
                                                                       Yes (OK)
                                                                          v
[Done] <-- [Send Payment] <-- Yes -- <Payout Approved?> <-- [Approve Payout]
                                              |
                                             No
                                              v
                                     [Request Rejected]
```

The elements in the BPMN process:

| Name | Type |
|---|---|
| Commission payout requested | Start Event |
| Fill in request form | User Task |
| Run AI pre-check | Service Task (`openai-connector`) |
| AI check OK? | Exclusive Gateway |
| Approve commission payout | User Task |
| Payout approved? | Exclusive Gateway |
| Send payment | Service Task (`log-worker`) |
| Commission processed | End Event |
| Request rejected | End Event |

## Workers Used

| Worker | Job Type | Description |
|--------|----------|-------------|
| [log-worker](../../workers/workers/log/) | `log-worker` | Logs the payment amount (placeholder for actual payment) |
| [openai-connector](../../workers/workers/openai/) | `openai-connector` | Validates the payout via GPT-4o-mini |

## Run

> **Windows:** run the commands from Git Bash or WSL, because they use Bash syntax.

1. Set your OpenAI API key:

```bash
export OPENAI_API_KEY=sk-your-key-here
```

2. Start everything from the [`examples/`](../../) folder (the process is deployed automatically):

```bash
docker compose up -d
```

3. Start a process instance (use the `processDefinitionKey` from `docker compose logs deploy`):

```bash
curl -X POST http://localhost:8080/v1/process-instances \
  -H "Content-Type: application/json" \
  -d '{
    "processDefinitionKey": <KEY_FROM_DEPLOY>
  }'
```

4. Open the UI at http://localhost:9000 to interact with user tasks (fill the form, then approve or reject the payout).

## Test Data

See [test-data.md](test-data.md) for example inputs that trigger OK and NOT_OK decisions.

## Clean Up

```bash
docker compose down
```
