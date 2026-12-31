package org.pbinitiative.examples.howto;

import java.io.File;
import java.util.List;
import java.util.Map;

import org.pbinitiative.zenbpm.client.ApiClient;
import org.pbinitiative.zenbpm.client.ApiException;
import org.pbinitiative.zenbpm.client.ApiResponse;
import org.pbinitiative.zenbpm.client.api.DmnResourceDefinitionApi;
import org.pbinitiative.zenbpm.client.api.ProcessDefinitionApi;
import org.pbinitiative.zenbpm.client.api.ProcessInstanceApi;
import org.pbinitiative.zenbpm.client.api.dto.CreateDmnResourceDefinition201Response;
import org.pbinitiative.zenbpm.client.api.dto.CreateProcessDefinition201Response;
import org.pbinitiative.zenbpm.client.api.dto.CreateProcessInstanceRequest;
import org.pbinitiative.zenbpm.client.api.dto.ElementInstance;
import org.pbinitiative.zenbpm.client.api.dto.ProcessDefinitionSimple;
import org.pbinitiative.zenbpm.client.api.dto.ProcessInstance;
import org.pbinitiative.zenbpm.client.api.dto.ProcessInstancePage;
import org.pbinitiative.zenbpm.client.api.dto.ProcessInstancesSimple;
import org.pbinitiative.zenbpm.rest.ZenbpmClientService;
import org.springframework.boot.CommandLineRunner;
import org.springframework.stereotype.Component;

/**
 * Runs the Java examples of the ZenBPM how-to guides "Deploy processes and decisions" and
 * "Start process instances". Pass one command: deploy, start, archive or delete.
 */
@Component
public class HowToRunner implements CommandLineRunner {

    private static final String PROCESS_ID = "order-shipping";
    private static final File BPMN_FILE = new File("../order-shipping.bpmn");
    private static final File DMN_FILE = new File("../shipping-cost.dmn");

    private final ProcessDefinitionApi processDefinitionApi;
    private final ProcessInstanceApi processInstanceApi;
    private final DmnResourceDefinitionApi dmnResourceDefinitionApi;

    public HowToRunner(ZenbpmClientService zenbpmClientService) {
        ApiClient apiClient = zenbpmClientService.getApiClient();
        this.processDefinitionApi = new ProcessDefinitionApi(apiClient);
        this.processInstanceApi = new ProcessInstanceApi(apiClient);
        this.dmnResourceDefinitionApi = new DmnResourceDefinitionApi(apiClient);
    }

    @Override
    public void run(String... args) throws ApiException {
        String command = args.length == 1 ? args[0] : "";
        switch (command) {
            case "deploy" -> runDeploy();
            case "start" -> runStart();
            case "archive" -> runArchive();
            case "delete" -> runDelete();
            default -> throw new IllegalArgumentException(
                    "Pass one command: deploy, start, archive or delete");
        }
    }

    /** Deploys the process and the decision and lists the versions of the process. */
    private void runDeploy() throws ApiException {
        long key = deployProcess(BPMN_FILE);
        System.out.printf("process deployed: key %d%n", key);

        for (ProcessDefinitionSimple version : listVersions(PROCESS_ID)) {
            System.out.printf("  version %d: key %d, version tag %s, archived: %b%n",
                    version.getVersion(), version.getKey(), version.getVersionTag(),
                    version.getArchivedAt() != null);
        }

        long dmnKey = deployDecision(DMN_FILE);
        System.out.printf("decision file deployed: key %d%n", dmnKey);
    }

    /** Deploys a BPMN file and returns the key of its process definition. */
    long deployProcess(File bpmnFile) throws ApiException {
        ApiResponse<CreateProcessDefinition201Response> response =
                processDefinitionApi.createProcessDefinitionWithHttpInfo(bpmnFile);
        // 201: a new version; 200: the same content as the latest version
        System.out.printf("new version: %b%n", response.getStatusCode() == 201);
        return response.getData().getProcessDefinitionKey();
    }

    /** Returns the versions of a process, newest first. */
    List<ProcessDefinitionSimple> listVersions(String bpmnProcessId) throws ApiException {
        return processDefinitionApi.getProcessDefinitions(
                null, null, null, null, null, // page, size, onlyLatest, sortBy, sortOrder
                bpmnProcessId,
                null)                         // search
                .getItems();
    }

    /** Deploys a DMN file and returns the key of its DMN resource definition. */
    long deployDecision(File dmnFile) throws ApiException {
        CreateDmnResourceDefinition201Response response =
                dmnResourceDefinitionApi.createDmnResourceDefinition(dmnFile);
        return response.getDmnResourceDefinitionKey();
    }

    /** Starts instances of the process by BPMN process ID and by key, and finds them again. */
    private void runStart() throws ApiException {
        Map<String, Object> order = Map.of(
                "id", "1001",
                "items", List.of(Map.of("sku", "BOOK-42", "quantity", 2)),
                "express", true);

        ProcessInstance started = startLatest(PROCESS_ID, "order-1001", Map.of("order", order));
        print("started the latest version", started);

        ProcessInstance pinned = startVersion(started.getProcessDefinitionKey(), Map.of("order", order));
        print("started a version by its key", pinned);

        List<ProcessInstancesSimple> found = findByBusinessKey("order-1001");
        System.out.printf("instances with business key order-1001: %d%n", found.size());
    }

    /** Starts the latest version of a process, with a business key and variables. */
    ProcessInstance startLatest(String bpmnProcessId, String businessKey, Map<String, Object> variables)
            throws ApiException {
        return processInstanceApi.createProcessInstance(new CreateProcessInstanceRequest()
                .bpmnProcessId(bpmnProcessId)
                .businessKey(businessKey)
                .variables(variables));
    }

    /** Starts the version of a process with the given process definition key. */
    ProcessInstance startVersion(long processDefinitionKey, Map<String, Object> variables)
            throws ApiException {
        return processInstanceApi.createProcessInstance(new CreateProcessInstanceRequest()
                .processDefinitionKey(processDefinitionKey)
                .variables(variables));
    }

    /**
     * Returns the instances with a business key, from the first page of the results. The engine
     * groups the results by partition.
     */
    List<ProcessInstancesSimple> findByBusinessKey(String businessKey) throws ApiException {
        ProcessInstancePage page = processInstanceApi.getProcessInstances(
                null, null,  // processDefinitionKey, parentProcessInstanceKey
                businessKey,
                null, null, null, null, null, null, null, null, null, null);
        return page.getPartitions().stream()
                .flatMap(partition -> partition.getItems().stream())
                .toList();
    }

    /** Archives the example process. This cannot be undone. */
    private void runArchive() throws ApiException {
        archiveProcess(latestKey(PROCESS_ID));
        System.out.printf("process %s archived: no new instances start, running ones were cancelled%n",
                PROCESS_ID);
    }

    /** Archives the process a process definition belongs to: every version of it. */
    void archiveProcess(long processDefinitionKey) throws ApiException {
        processDefinitionApi.archiveProcessDefinition(processDefinitionKey);
    }

    /** Deletes the example process, unless instances of it are left. */
    private void runDelete() throws ApiException {
        if (deleteProcess(latestKey(PROCESS_ID))) {
            System.out.printf("process %s deleted%n", PROCESS_ID);
        } else {
            System.out.printf("process %s not deleted: instances of it are left in the engine%n", PROCESS_ID);
        }
    }

    /**
     * Deletes the process a process definition belongs to: every version of it. Returns false
     * when the engine refused because instances of the process are left.
     */
    boolean deleteProcess(long processDefinitionKey) throws ApiException {
        try {
            processDefinitionApi.deleteProcessDefinition(processDefinitionKey);
            return true;
        } catch (ApiException e) {
            if (e.getCode() == 409) { // instances of the process are left
                return false;
            }
            throw e;
        }
    }

    /** Returns the key of the latest version of a process. */
    private long latestKey(String bpmnProcessId) throws ApiException {
        List<ProcessDefinitionSimple> versions = listVersions(bpmnProcessId);
        if (versions.isEmpty()) {
            throw new IllegalStateException("process " + bpmnProcessId + " is not deployed");
        }
        return versions.get(0).getKey();
    }

    private static void print(String what, ProcessInstance instance) {
        List<String> waitsIn = instance.getActiveElementInstances().stream()
                .map(ElementInstance::getElementId)
                .toList();
        System.out.printf("%s: instance %d of version %d, state %s, waiting in %s%n",
                what, instance.getKey(), instance.getVersion(), instance.getState(), waitsIn);
    }
}
