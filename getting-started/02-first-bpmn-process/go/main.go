package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/pbinitiative/zenbpm/pkg/zenclient"
	"github.com/pbinitiative/zenbpm/pkg/zenclient/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Handles the "log-worker" service task of the first-bpmn-process: reads the
// "log" variable, prints it, and completes the job so the instance can finish.
func main() {
	conn, err := grpc.NewClient(
		"127.0.0.1:9090",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	zen := zenclient.NewGrpc(conn)

	// Subscribe to "log-worker" jobs.
	_, err = zen.RegisterWorker(context.Background(), "first-bpmn-process-worker",
		func(ctx context.Context, job *proto.WaitingJob) (map[string]any, *zenclient.WorkerError) {
			var vars map[string]any // input variables arrive as JSON
			if err := json.Unmarshal(job.GetInputVariables(), &vars); err != nil {
				return nil, &zenclient.WorkerError{Err: err}
			}
			fmt.Printf("[log-worker] %v\n", vars["log"])
			return map[string]any{}, nil // no output variables; job complete
		},
		"log-worker",
	)
	if err != nil {
		panic(err) // for example, the engine is not running
	}

	select {} // keep the worker running
}
