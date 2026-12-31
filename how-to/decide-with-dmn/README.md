# Decide with DMN

The files of the ZenBPM how-to guide [Make a decision with a DMN table](https://zenbpm.pbinitiative.org/next/how-to/make-a-decision-with-dmn).

```
[Order paid] --> [Choose delivery] --> <By courier?> --yes--> [Hand over to courier] --> <X> --> [Order sent]
                  (DMN: delivery)                    --no---> [Send by post]         -->
```

## Files

| Path | What it is |
|---|---|
| `delivery.dmn` | The decision `delivery`: a table with two inputs (`order.express`, `order.total`), two outputs (`carrier`, `cost`) and three rules, hit policy First |
| `order-delivery.bpmn` | The process `order-delivery`: a business rule task calls the decision, an output mapping keeps its answer as `delivery`, and a gateway follows `delivery.carrier` |

The process has no job workers here, so its instances wait in *Hand over to courier* or *Send by post*.

## Prerequisites

- The engine and the UI running: from the root of this repository run `docker compose up -d`. The UI is at http://localhost:9000.
- For the `curl` commands: on Windows, run them from Git Bash or WSL, because they use Bash syntax.

## Run it

Deploy the decision first, then the process. Run the commands from this folder:

```bash
curl -X POST http://localhost:8080/v1/dmn-resource-definitions \
  -H "Content-Type: application/octet-stream" \
  --data-binary @delivery.dmn

curl -X POST http://localhost:8080/v1/process-definitions \
  -H "Content-Type: application/octet-stream" \
  --data-binary @order-delivery.bpmn
```

Start an instance:

```bash
curl -X POST http://localhost:8080/v1/process-instances \
  -H "Content-Type: application/json" \
  -d '{
    "bpmnProcessId": "order-delivery",
    "variables": { "order": { "id": "1001", "express": false, "total": 120 } }
  }'
```

Open the instance in the UI: it waits in *Send by post*, and its **Variables** tab shows `delivery`.

Evaluate the decision without a process:

```bash
curl -X POST http://localhost:8080/v1/decision-definitions/delivery/evaluate \
  -H "Content-Type: application/json" \
  -d '{
    "bindingType": "latest",
    "variables": { "order": { "express": true, "total": 40 } }
  }'
```
