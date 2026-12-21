// Command model-deploy-start runs the Go examples of the ZenBPM how-to guides
// "Deploy processes and decisions" and "Start process instances" against the
// engine at http://localhost:8080.
//
// Run one command at a time, from this folder:
//
//	go run . deploy   # deploy order-shipping.bpmn and shipping-cost.dmn, list the versions
//	go run . start    # start instances: by BPMN process ID, by key, and at a chosen element
//	go run . archive  # archive the order-shipping process; this cannot be undone
//	go run . delete   # delete the order-shipping process, once none of its instances is left
package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/pbinitiative/zenbpm/pkg/zenclient"
)

const (
	engineURL = "http://localhost:8080/v1"
	bpmnFile  = "../order-shipping.bpmn"
	dmnFile   = "../shipping-cost.dmn"
	processID = "order-shipping"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: go run . deploy|start|archive|delete")
	}
	ctx := context.Background()
	client, err := zenclient.NewClientWithResponses(engineURL)
	if err != nil {
		log.Fatal(err)
	}
	switch os.Args[1] {
	case "deploy":
		err = runDeploy(ctx, client)
	case "start":
		err = runStart(ctx, client)
	case "archive":
		err = runArchive(ctx, client)
	case "delete":
		err = runDelete(ctx, client)
	default:
		err = fmt.Errorf("unknown command %q: use deploy, start, archive or delete", os.Args[1])
	}
	if err != nil {
		log.Fatal(err)
	}
}

// runDeploy deploys the process and the decision and lists the versions of the process.
func runDeploy(ctx context.Context, client *zenclient.ClientWithResponses) error {
	bpmn, err := os.ReadFile(bpmnFile)
	if err != nil {
		return err
	}
	key, created, err := deployProcess(ctx, client, bpmn)
	if err != nil {
		return err
	}
	fmt.Printf("process deployed: key %d, new version: %t\n", key, created)

	versions, err := listVersions(ctx, client, processID)
	if err != nil {
		return err
	}
	for _, v := range versions {
		fmt.Printf("  version %d: key %d, version tag %q, archived: %t\n",
			v.Version, v.Key, deref(v.VersionTag), v.ArchivedAt != nil)
	}

	dmn, err := os.ReadFile(dmnFile)
	if err != nil {
		return err
	}
	dmnKey, created, err := deployDecision(ctx, client, dmn)
	if err != nil {
		return err
	}
	fmt.Printf("decision file deployed: key %d, new version: %t\n", dmnKey, created)
	return nil
}

// deployProcess deploys a BPMN file. It returns the key of the process
// definition and whether the deployment created a new version.
func deployProcess(ctx context.Context, client *zenclient.ClientWithResponses, bpmn []byte) (int64, bool, error) {
	resp, err := client.CreateProcessDefinitionWithBodyWithResponse(ctx,
		"application/octet-stream", bytes.NewReader(bpmn))
	if err != nil {
		return 0, false, err
	}
	switch {
	case resp.JSON201 != nil: // a new version
		return resp.JSON201.ProcessDefinitionKey, true, nil
	case resp.JSON200 != nil: // the same content as the latest version
		return resp.JSON200.ProcessDefinitionKey, false, nil
	default:
		return 0, false, fmt.Errorf("deployment refused: %s: %s", resp.Status(), resp.Body)
	}
}

// listVersions returns the versions of a process, newest first.
func listVersions(ctx context.Context, client *zenclient.ClientWithResponses, bpmnProcessID string) ([]zenclient.ProcessDefinitionSimple, error) {
	resp, err := client.GetProcessDefinitionsWithResponse(ctx, &zenclient.GetProcessDefinitionsParams{
		BpmnProcessId: &bpmnProcessID,
	})
	if err != nil {
		return nil, err
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("listing failed: %s: %s", resp.Status(), resp.Body)
	}
	return resp.JSON200.Items, nil
}

// deployDecision deploys a DMN file. It returns the key of the DMN resource
// definition and whether the deployment created a new version.
func deployDecision(ctx context.Context, client *zenclient.ClientWithResponses, dmn []byte) (int64, bool, error) {
	resp, err := client.CreateDmnResourceDefinitionWithBodyWithResponse(ctx,
		"application/octet-stream", bytes.NewReader(dmn))
	if err != nil {
		return 0, false, err
	}
	switch {
	case resp.JSON201 != nil:
		return resp.JSON201.DmnResourceDefinitionKey, true, nil
	case resp.JSON200 != nil:
		return resp.JSON200.DmnResourceDefinitionKey, false, nil
	default:
		return 0, false, fmt.Errorf("deployment refused: %s: %s", resp.Status(), resp.Body)
	}
}

// runStart starts instances of the process in three ways and reads one back.
func runStart(ctx context.Context, client *zenclient.ClientWithResponses) error {
	order := map[string]any{
		"id":      "1001",
		"items":   []any{map[string]any{"sku": "BOOK-42", "quantity": 2}},
		"express": true,
	}

	started, err := startLatest(ctx, client, processID, "order-1001", map[string]any{"order": order})
	if err != nil {
		return err
	}
	printInstance("started the latest version", started)

	pinned, err := startVersion(ctx, client, started.ProcessDefinitionKey, map[string]any{"order": order})
	if err != nil {
		return err
	}
	printInstance("started a version by its key", pinned)

	found, err := findByBusinessKey(ctx, client, "order-1001")
	if err != nil {
		return err
	}
	fmt.Printf("instances with business key order-1001: %d\n", len(found))

	// Skip the stock reservation: start at the express shipping task.
	shipping, err := startAtElements(ctx, client, started.ProcessDefinitionKey,
		[]string{"Task_ShipExpress"},
		map[string]any{"order": order, "reservationId": "R-1001"})
	if err != nil {
		return err
	}
	read, err := getInstance(ctx, client, shipping.Key)
	if err != nil {
		return err
	}
	printInstance("started at Task_ShipExpress", read)
	return nil
}

// startLatest starts the latest version of a process, with a business key and variables.
func startLatest(ctx context.Context, client *zenclient.ClientWithResponses, bpmnProcessID, businessKey string, variables map[string]any) (*zenclient.ProcessInstance, error) {
	resp, err := client.CreateProcessInstanceWithResponse(ctx, zenclient.CreateProcessInstanceJSONRequestBody{
		BpmnProcessId: &bpmnProcessID,
		BusinessKey:   &businessKey,
		Variables:     &variables,
	})
	if err != nil {
		return nil, err
	}
	if resp.JSON201 == nil {
		return nil, fmt.Errorf("start refused: %s: %s", resp.Status(), resp.Body)
	}
	return resp.JSON201, nil
}

// startVersion starts the version of a process with the given process definition key.
func startVersion(ctx context.Context, client *zenclient.ClientWithResponses, processDefinitionKey int64, variables map[string]any) (*zenclient.ProcessInstance, error) {
	resp, err := client.CreateProcessInstanceWithResponse(ctx, zenclient.CreateProcessInstanceJSONRequestBody{
		ProcessDefinitionKey: &processDefinitionKey,
		Variables:            &variables,
	})
	if err != nil {
		return nil, err
	}
	if resp.JSON201 == nil {
		return nil, fmt.Errorf("start refused: %s: %s", resp.Status(), resp.Body)
	}
	return resp.JSON201, nil
}

// findByBusinessKey returns the instances with a business key, from the first
// page of the results. The engine groups the results by partition.
func findByBusinessKey(ctx context.Context, client *zenclient.ClientWithResponses, businessKey string) ([]zenclient.ProcessInstancesSimple, error) {
	resp, err := client.GetProcessInstancesWithResponse(ctx, &zenclient.GetProcessInstancesParams{
		BusinessKey: &businessKey,
	})
	if err != nil {
		return nil, err
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("search failed: %s: %s", resp.Status(), resp.Body)
	}
	var instances []zenclient.ProcessInstancesSimple
	for _, partition := range resp.JSON200.Partitions {
		instances = append(instances, partition.Items...)
	}
	return instances, nil
}

// startAtElements starts an instance at the given elements instead of its start event.
func startAtElements(ctx context.Context, client *zenclient.ClientWithResponses, processDefinitionKey int64, elementIDs []string, variables map[string]any) (*zenclient.ProcessInstance, error) {
	resp, err := client.StartProcessInstanceOnElementsWithResponse(ctx, zenclient.StartProcessInstanceOnElementsJSONRequestBody{
		ProcessDefinitionKey: processDefinitionKey,
		StartingElementIds:   elementIDs,
		Variables:            &variables,
	})
	if err != nil {
		return nil, err
	}
	if resp.JSON201 == nil {
		return nil, fmt.Errorf("start refused: %s: %s", resp.Status(), resp.Body)
	}
	return resp.JSON201, nil
}

// getInstance reads an instance, with the elements it is waiting in.
func getInstance(ctx context.Context, client *zenclient.ClientWithResponses, processInstanceKey int64) (*zenclient.ProcessInstance, error) {
	resp, err := client.GetProcessInstanceWithResponse(ctx, processInstanceKey)
	if err != nil {
		return nil, err
	}
	if resp.JSON200 == nil {
		return nil, fmt.Errorf("reading the instance failed: %s: %s", resp.Status(), resp.Body)
	}
	return resp.JSON200, nil
}

// runArchive archives the example process. This cannot be undone.
func runArchive(ctx context.Context, client *zenclient.ClientWithResponses) error {
	key, err := latestKey(ctx, client, processID)
	if err != nil {
		return err
	}
	if err := archiveProcess(ctx, client, key); err != nil {
		return err
	}
	fmt.Printf("process %s archived: no new instances start, running ones were cancelled\n", processID)
	return nil
}

// archiveProcess archives the process a process definition belongs to: every version of it.
func archiveProcess(ctx context.Context, client *zenclient.ClientWithResponses, processDefinitionKey int64) error {
	resp, err := client.ArchiveProcessDefinitionWithResponse(ctx, processDefinitionKey)
	if err != nil {
		return err
	}
	if resp.StatusCode() != http.StatusNoContent {
		return fmt.Errorf("archiving failed: %s: %s", resp.Status(), resp.Body)
	}
	return nil
}

// runDelete deletes the example process, unless instances of it are left.
func runDelete(ctx context.Context, client *zenclient.ClientWithResponses) error {
	key, err := latestKey(ctx, client, processID)
	if err != nil {
		return err
	}
	deleted, err := deleteProcess(ctx, client, key)
	if err != nil {
		return err
	}
	if deleted {
		fmt.Printf("process %s deleted\n", processID)
	} else {
		fmt.Printf("process %s not deleted: instances of it are left in the engine\n", processID)
	}
	return nil
}

// deleteProcess deletes the process a process definition belongs to: every
// version of it. It returns false when the engine refused because instances
// of the process are left.
func deleteProcess(ctx context.Context, client *zenclient.ClientWithResponses, processDefinitionKey int64) (bool, error) {
	resp, err := client.DeleteProcessDefinitionWithResponse(ctx, processDefinitionKey)
	if err != nil {
		return false, err
	}
	switch resp.StatusCode() {
	case http.StatusNoContent:
		return true, nil
	case http.StatusConflict: // instances of the process are left
		return false, nil
	default:
		return false, fmt.Errorf("deleting failed: %s: %s", resp.Status(), resp.Body)
	}
}

// latestKey returns the key of the latest version of a process.
func latestKey(ctx context.Context, client *zenclient.ClientWithResponses, bpmnProcessID string) (int64, error) {
	versions, err := listVersions(ctx, client, bpmnProcessID)
	if err != nil {
		return 0, err
	}
	if len(versions) == 0 {
		return 0, fmt.Errorf("process %s is not deployed", bpmnProcessID)
	}
	return versions[0].Key, nil
}

func printInstance(what string, instance *zenclient.ProcessInstance) {
	waitsIn := make([]string, 0, len(instance.ActiveElementInstances))
	for _, element := range instance.ActiveElementInstances {
		waitsIn = append(waitsIn, element.ElementId)
	}
	fmt.Printf("%s: instance %d of version %d, state %s, waiting in %v\n",
		what, instance.Key, instance.Version, instance.State, waitsIn)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
