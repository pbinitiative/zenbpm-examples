# How-to guides

Runnable companion code for the [how-to guides](https://zenbpm.pbinitiative.org/next/category/how-to-guides) in the ZenBPM documentation. Each guide solves one task; each folder here holds the files and the code the guides show.

| Folder | Guides |
|---|---|
| [`model-deploy-start/`](model-deploy-start/) | Model a process for ZenBPM · Deploy processes and decisions · Start process instances |
| [`decide-with-dmn/`](decide-with-dmn/) | Make a decision with a DMN table |
| [`handle-failures/`](handle-failures/) | Let the engine retry a failed job · Handle a business error in the process · Find and resolve an incident |
| [`wait-for-messages-and-timers/`](wait-for-messages-and-timers/) | Send a message to a process · Make a process wait · Set a deadline or a reminder on a task |

Every folder runs against the platform in the root of this repository: run `docker compose up -d` there first.
