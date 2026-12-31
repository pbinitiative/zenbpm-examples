# ZenBPM Examples

Runnable examples for the [ZenBPM](https://github.com/pbinitiative/zenbpm) engine. All of them use ZenBPM 1.11.0. The [Examples page](https://zenbpm.pbinitiative.org/examples) of the documentation describes each one.

## Quick start

New to ZenBPM? Follow the [Getting Started guide](getting-started/). It begins with an empty engine and takes you through your first processes step by step.

To see finished processes run:

```bash
cd examples
docker compose up -d
```

This starts the engine and the UI, deploys the example processes and runs their workers. Open http://localhost:9000, then follow [Hello World](examples/processes/01-hello-world/) to start an instance.

To start only the engine and the UI, with nothing deployed, run `docker compose up -d` in the root of the repository.

All stacks in this repository use the same ports, so stop one with `docker compose down` in its folder before you start another.

## What is in this repository

### Code for the docs

Code that belongs to a page of the documentation.

| Folder | What it is | Docs |
|---|---|---|
| [`getting-started/`](getting-started/) | The projects behind the Getting Started chapters, one folder per chapter | [Getting Started](https://zenbpm.pbinitiative.org/category/getting-started) |
| [`how-to/`](how-to/) | The files and programs behind the how-to guides | [How-to guides](https://zenbpm.pbinitiative.org/next/category/how-to-guides) |

### Complete examples

Finished processes and applications, from the simplest to the largest.

| Example | What you get | Languages | Needs | Start it |
|---|---|---|---|---|
| [Hello World](examples/processes/01-hello-world/) | A process with one service task and its worker | Go | Docker | `docker compose up -d` in `examples/` |
| [Commission Payout](examples/processes/02-commission-payout/) | A process with user tasks and forms, and a worker that asks OpenAI to pre-check the request | Go | Docker, an OpenAI API key | `docker compose up -d` in `examples/` |
| [Employee onboarding](showcases/employee-onboarding/) | A process across four departments with user tasks and forms, a DMN decision, timers, send tasks and an event sub-process; the workers only write to the console | Go, Java | Docker | `docker compose up -d` in its folder |
| [Contract closing and commission settlement](showcases/contract-closing-commission-settlement/) | A full application: web frontend, backend, workers, a process with user tasks and a DMN decision | Java, React | Docker | `docker compose up -d` in its folder |

The two processes in `examples/` share one worker project, [`examples/workers/`](examples/workers/):

| Job type | Folder | What it does |
|---|---|---|
| `log-worker` | `workers/log/` | Reads the `log` variable and prints it |
| `openai-connector` | `workers/openai/` | Asks OpenAI GPT-4o-mini to check the data, and returns `decision` and `reason` |

## Repository structure

```
zenbpm-examples/
├── docker-compose.yml              # Engine and UI only
├── docker-compose.build.yml        # Override: build the engine and the UI from local source
├── conf/                           # Engine configuration
├── getting-started/                # Code for the docs: Getting Started chapters
├── how-to/                         # Code for the docs: how-to guides
├── examples/                       # Complete examples: processes with workers
│   ├── docker-compose.yml          # Engine, UI, both processes and the workers
│   ├── processes/
│   │   ├── 01-hello-world/
│   │   └── 02-commission-payout/
│   └── workers/                    # One Go project for all workers
├── showcases/                      # Complete examples: larger processes and applications
│   ├── contract-closing-commission-settlement/
│   └── employee-onboarding/
└── utils/
    └── scripts/deploy-process.sh   # Deploys a BPMN file over the REST API
```

## Platform

- **ZenBPM engine:** `ghcr.io/pbinitiative/zenbpm:v1.11.0` (REST on port 8080, gRPC on port 9090)
- **ZenBPM UI:** `ghcr.io/pbinitiative/zenbpm-ui:v1.11.0` (http://localhost:9000)

### Building from source

If you have the `zenbpm` and `zenbpm-ui` repositories cloned next to this one:

```bash
docker compose -f docker-compose.yml -f docker-compose.build.yml up --build
```

## Writing workers

The Getting Started chapter [First BPMN process](https://zenbpm.pbinitiative.org/getting-started/first-bpmn-process) explains how to write a job worker in Go or Java, and [`getting-started/02-first-bpmn-process/`](getting-started/02-first-bpmn-process/) has the code. The workers of the examples are in [`examples/workers/`](examples/workers/).

## License

Examples are provided under the [Apache-2.0](LICENSE) license.
