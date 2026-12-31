// Job workers of the employee onboarding showcase.
//
// They do no real work: each one writes what it was asked to do to the console
// and completes its job, so you can follow the process in the log.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/pbinitiative/zenbpm/pkg/zenclient"
	"github.com/pbinitiative/zenbpm/pkg/zenclient/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// employee is the variable every instance of the process starts with.
type employee struct {
	Name       string `json:"name"`
	Email      string `json:"email"`
	Department string `json:"department"`
	Manager    string `json:"manager"`
	StartDate  string `json:"startDate"`
	Remote     bool   `json:"remote"`
}

// jobVariables are the variables the workers read from a job.
type jobVariables struct {
	Employee    employee `json:"employee"`
	Template    string   `json:"template"`
	AccessLevel string   `json:"accessLevel"`
}

func readVariables(job *proto.WaitingJob) (jobVariables, *zenclient.WorkerError) {
	var v jobVariables
	if err := json.Unmarshal(job.GetInputVariables(), &v); err != nil {
		return v, &zenclient.WorkerError{Err: fmt.Errorf("cannot read the variables of job %d: %w", job.GetKey(), err)}
	}
	return v, nil
}

// sendEmail serves every send task of the process. The variable "template"
// says which message to send.
func sendEmail(ctx context.Context, job *proto.WaitingJob) (map[string]any, *zenclient.WorkerError) {
	v, werr := readVariables(job)
	if werr != nil {
		return nil, werr
	}
	recipients := map[string]string{
		"first-day-invitation": v.Employee.Email + " and " + v.Employee.Manager,
		"details-reminder":     v.Employee.Manager,
		"access-rejected":      v.Employee.Manager,
		"preparation-delayed":  "the HR team",
		"welcome":              v.Employee.Email,
	}
	to, known := recipients[v.Template]
	if !known {
		return nil, &zenclient.WorkerError{Err: fmt.Errorf("unknown e-mail template %q", v.Template)}
	}
	log.Printf("[send-email] %s: e-mail %q to %s about %s, first working day %s (instance %d)",
		job.GetElementId(), v.Template, to, v.Employee.Name, v.Employee.StartDate, job.GetInstanceKey())
	return nil, nil
}

func registerInPayroll(ctx context.Context, job *proto.WaitingJob) (map[string]any, *zenclient.WorkerError) {
	v, werr := readVariables(job)
	if werr != nil {
		return nil, werr
	}
	payrollID := fmt.Sprintf("PAY-%d", job.GetInstanceKey()%100000)
	log.Printf("[register-in-payroll] %s (%s) registered in payroll as %s from %s (instance %d)",
		v.Employee.Name, v.Employee.Department, payrollID, v.Employee.StartDate, job.GetInstanceKey())
	return map[string]any{"payrollId": payrollID}, nil
}

func createUserAccounts(ctx context.Context, job *proto.WaitingJob) (map[string]any, *zenclient.WorkerError) {
	v, werr := readVariables(job)
	if werr != nil {
		return nil, werr
	}
	username, _, _ := strings.Cut(v.Employee.Email, "@")
	log.Printf("[create-user-accounts] account %q created for %s with %s access (instance %d)",
		username, v.Employee.Name, v.AccessLevel, job.GetInstanceKey())
	return map[string]any{"username": username}, nil
}

func main() {
	grpcAddr := os.Getenv("ZENBPM_GRPC_ADDR")
	if grpcAddr == "" {
		grpcAddr = "localhost:9090"
	}
	log.Printf("Connecting to ZenBPM at %s ...", grpcAddr)

	conn, err := grpc.NewClient(grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := zenclient.NewGrpc(conn)
	workers := []struct {
		jobType string
		handler zenclient.WorkerFunc
	}{
		{"send-email", sendEmail},
		{"register-in-payroll", registerInPayroll},
		{"create-user-accounts", createUserAccounts},
	}
	for _, w := range workers {
		if _, err := client.RegisterWorker(context.Background(), "onboarding-"+w.jobType, w.handler, w.jobType); err != nil {
			log.Fatalf("Failed to register the worker for %s: %v", w.jobType, err)
		}
		log.Printf("Registered the worker for %s", w.jobType)
	}

	log.Println("All workers running. Press Ctrl+C to stop.")
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	log.Println("Shutting down.")
}
