# Handle failures

The process of three ZenBPM how-to guides:

- [Let the engine retry a failed job](https://zenbpm.pbinitiative.org/next/how-to/retry-a-failed-job)
- [Handle a business error in the process](https://zenbpm.pbinitiative.org/next/how-to/handle-a-business-error)
- [Find and resolve an incident](https://zenbpm.pbinitiative.org/next/how-to/resolve-an-incident)

```
[Order placed] --> [Charge card] ---------------------------------------> [Order paid]
                        |
                 (error CARD_DECLINED) --> [Ask for another payment method] --> [Payment failed]
```

## Files

| Path | What it is |
|---|---|
| `order-payment.bpmn` | The process `order-payment`: the service task *Charge card* (job type `charge-card`, 3 retries) with an error boundary event for the error code `CARD_DECLINED`, and the service task *Ask for another payment method* (job type `notify-customer`) on the error path |

The process has no job workers here. You report the failures yourself, in the UI or with `curl`, as the guides show.

## Prerequisites

- The engine and the UI running: from the root of this repository run `docker compose up -d`. The UI is at http://localhost:9000.
- For the `curl` commands: on Windows, run them from Git Bash or WSL, because they use Bash syntax.

## Run it

Deploy the process and start an instance. Run the commands from this folder:

```bash
curl -X POST http://localhost:8080/v1/process-definitions \
  -H "Content-Type: application/octet-stream" \
  --data-binary @order-payment.bpmn

curl -X POST http://localhost:8080/v1/process-instances \
  -H "Content-Type: application/json" \
  -d '{
    "bpmnProcessId": "order-payment",
    "variables": { "order": { "id": "2001", "total": 59.9 } }
  }'
```

The answer holds the `key` of the instance. Read the key of its job:

```bash
curl http://localhost:8080/v1/process-instances/<instance key>/jobs
```

Fail the job without an error code. It keeps waiting, with one retry less:

```bash
curl -X POST http://localhost:8080/v1/jobs/<job key>/fail \
  -H "Content-Type: application/json" \
  -d '{ "message": "payment service unavailable" }'
```

Send the same failure twice more. The third one creates an incident. Find it and resolve it, and the job waits again with three retries:

```bash
curl http://localhost:8080/v1/process-instances/<instance key>/incidents

curl -X POST http://localhost:8080/v1/incidents/<incident key>/resolve
```

Fail the job with the error code, and the instance moves to *Ask for another payment method*:

```bash
curl -X POST http://localhost:8080/v1/jobs/<job key>/fail \
  -H "Content-Type: application/json" \
  -d '{
    "errorCode": "CARD_DECLINED",
    "message": "card declined",
    "variables": { "declineReason": "insufficient funds" }
  }'
```
