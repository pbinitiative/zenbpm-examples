# Model, deploy and start

Runnable companion code for three ZenBPM how-to guides:

| Guide | What it uses here |
|---|---|
| [Model a process for ZenBPM](https://zenbpm.pbinitiative.org/next/how-to/model-a-process) | `order-shipping.bpmn` |
| [Deploy processes and decisions](https://zenbpm.pbinitiative.org/next/how-to/deploy-processes-and-decisions) | the `deploy`, `archive` and `delete` commands, `shipping-cost.dmn` |
| [Start process instances](https://zenbpm.pbinitiative.org/next/how-to/start-process-instances) | the `start` command |

```
[Order paid] --> [Reserve stock] --> <Express delivery?> --yes--> [Ship by express courier] --> <X> --> [Order shipped]
                                                         --no---> [Ship by standard post]  -->
```

## Files

| Path | What it is |
|---|---|
| `order-shipping.bpmn` | The example process: three service tasks with job types, input and output mappings and task headers, a gateway with a condition, and a gateway that joins the paths again |
| `shipping-cost.dmn` | An example decision, deployed by the `deploy` command |
| `go/` | The Go examples, with the REST client of the ZenBPM Go module |
| `java/` | The Java examples, a Spring Boot application with the ZenBPM starter |

The process has no job workers here, so its instances wait in their first service task. Workers are the subject of the next guides.

## Prerequisites

- The engine and the UI running: from the root of this repository run `docker compose up -d`. The UI is at http://localhost:9000.
- For Go: [Go](https://go.dev/dl/) 1.27.3+ (Go 1.21 and newer download it automatically). For Java: [Java](https://adoptium.net/) 17+ and [Maven](https://maven.apache.org/).
- For the `curl` commands in the guides: on Windows, run them from Git Bash or WSL, because they use Bash syntax.

## Run the commands

Run one command at a time, in this order. Both languages do the same.

| Command | What it does |
|---|---|
| `deploy` | Deploys `order-shipping.bpmn` and `shipping-cost.dmn`, then lists the versions of the process. Run it twice: the second time no new version is created. |
| `start` | Starts the latest version by its BPMN process ID with a business key, starts a version by its key, finds the instances by business key, and (Go) starts an instance at the express shipping task. |
| `archive` | Archives the process: no new instances start, and the running ones are cancelled. **This cannot be undone**: the same file can't be deployed again. |
| `delete` | Deletes the process. The engine refuses while instances of it are left, finished ones included, and says so. |

Go, from the `go/` folder:

```bash
go run . deploy
go run . start
```

Java, from the `java/` folder:

```bash
mvn -q spring-boot:run -Dspring-boot.run.arguments=deploy
mvn -q spring-boot:run -Dspring-boot.run.arguments=start
```

To start over after `archive`, reset the engine: run `docker compose down` and then `docker compose up -d` in the root of this repository. The engine keeps its data in its container, so this deletes everything it stored.
