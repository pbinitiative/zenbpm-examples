# Wait for messages and timers

The process of three ZenBPM how-to guides:

- [Send a message to a process](https://zenbpm.pbinitiative.org/next/how-to/send-a-message-to-a-process)
- [Make a process wait](https://zenbpm.pbinitiative.org/next/how-to/make-a-process-wait)
- [Set a deadline or a reminder on a task](https://zenbpm.pbinitiative.org/next/how-to/set-a-deadline-or-a-reminder-on-a-task)

```
                                      (after 1 minute) --> [Reassign the order] --> [Order reassigned]
                                              |
(Order received) --> (Payment received) --> [Pack order] --> (Pickup time) --> [Order shipped]
    message              message              |               20 seconds
                                      (every 15 seconds, 3 times) --> [Remind the packer] --> [Reminder sent]
```

## Files

| Path | What it is |
|---|---|
| `order-fulfilment.bpmn` | The process `order-fulfilment`: a message start event (`order-received`), a message catch event (`payment-received`, correlation key `order.id`), the user task *Pack order* with a repeating reminder timer and a deadline timer, and a timer that waits for the pickup time |

The times are short so that you can watch the timers fire. The process has no job workers here: you complete *Pack order* yourself, and the jobs of *Remind the packer* (job type `send-reminder`) and *Reassign the order* (`reassign-order`) stay open.

## Prerequisites

- The engine and the UI running: from the root of this repository run `docker compose up -d`. The UI is at http://localhost:9000.
- For the `curl` commands: on Windows, run them from Git Bash or WSL, because they use Bash syntax.

## Run it

Deploy the process. Run the command from this folder:

```bash
curl -X POST http://localhost:8080/v1/process-definitions \
  -H "Content-Type: application/octet-stream" \
  --data-binary @order-fulfilment.bpmn
```

Start an instance with the message `order-received`:

```bash
curl -X POST http://localhost:8080/v1/messages \
  -H "Content-Type: application/json" \
  -d '{
    "messageName": "order-received",
    "variables": { "order": { "id": "1001", "total": 59.9 } }
  }'
```

The instance waits for the payment. Send it with the order ID as the correlation key:

```bash
curl -X POST http://localhost:8080/v1/messages \
  -H "Content-Type: application/json" \
  -d '{
    "messageName": "payment-received",
    "correlationKey": "1001",
    "variables": { "payment": { "id": "P-1001", "amount": 59.9 } }
  }'
```

Open the instance in the UI. It waits in *Pack order*, and the **Event Subscriptions** tab lists its timers.

- Leave the task open: a reminder job appears every 15 seconds, three times, and after one minute the instance moves to *Reassign the order*.
- Or complete *Pack order* within the minute: the instance waits 20 seconds in *Pickup time* and then reaches *Order shipped*. It completes once the reminder jobs that already exist are completed too.
