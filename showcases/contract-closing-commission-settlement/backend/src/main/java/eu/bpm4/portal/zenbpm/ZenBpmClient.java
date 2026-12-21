package eu.bpm4.portal.zenbpm;

import eu.bpm4.portal.zenbpm.model.CompleteJobRequest;
import eu.bpm4.portal.zenbpm.model.JobResponse;
import eu.bpm4.portal.zenbpm.model.PartitionedResponse;
import eu.bpm4.portal.zenbpm.model.ProcessDefinitionResponse;
import eu.bpm4.portal.zenbpm.model.ProcessInstanceResponse;
import org.springframework.core.ParameterizedTypeReference;
import org.springframework.http.HttpStatusCode;
import org.springframework.stereotype.Component;
import org.springframework.web.reactive.function.client.WebClient;
import reactor.core.publisher.Mono;

import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.function.Function;

@Component
public class ZenBpmClient {

    // The largest page the engine returns. Without a size it returns 10 items.
    private static final int PAGE_SIZE = 100;

    private final WebClient webClient;

    public ZenBpmClient(WebClient zenBpmWebClient) {
        this.webClient = zenBpmWebClient;
    }

    public List<JobResponse> fetchActiveTasks() {
        return fetchAllPages("/jobs", Map.of("state", "active", "jobType", "user-task-type"),
                new ParameterizedTypeReference<PartitionedResponse<JobResponse>>() {}, JobResponse::getKey);
    }

    public List<ProcessInstanceResponse> fetchActiveProcessInstances(String bpmnProcessId) {
        return fetchAllPages("/process-instances", Map.of("state", "active", "bpmnProcessId", bpmnProcessId),
                new ParameterizedTypeReference<PartitionedResponse<ProcessInstanceResponse>>() {}, ProcessInstanceResponse::getKey);
    }

    /**
     * Collects the items by key, because an item shows up on two pages when another one is created
     * between the requests.
     */
    private <T> List<T> fetchAllPages(String path, Map<String, String> filters,
                                      ParameterizedTypeReference<PartitionedResponse<T>> type,
                                      Function<T, String> keyOf) {
        Map<String, T> itemsByKey = new LinkedHashMap<>();
        PartitionedResponse<T> response;
        int page = 1;
        do {
            response = fetchPage(path, filters, page++, type);
            response.allItems().forEach(item -> itemsByKey.putIfAbsent(keyOf.apply(item), item));
        } while (!response.allItems().isEmpty() && itemsByKey.size() < response.getTotalCount());
        return List.copyOf(itemsByKey.values());
    }

    private <T> PartitionedResponse<T> fetchPage(String path, Map<String, String> filters, int page,
                                                 ParameterizedTypeReference<PartitionedResponse<T>> type) {
        return webClient.get()
                .uri(uriBuilder -> {
                    uriBuilder.path(path).queryParam("page", page).queryParam("size", PAGE_SIZE);
                    filters.forEach((name, value) -> uriBuilder.queryParam(name, value));
                    return uriBuilder.build();
                })
                .retrieve()
                .onStatus(HttpStatusCode::isError, clientResponse ->
                        clientResponse.bodyToMono(String.class)
                                .flatMap(body -> Mono.error(
                                        new ZenBpmException(clientResponse.statusCode(),
                                                "ZenBPM returned: HTTP " + clientResponse.statusCode().value() + " — " + body))))
                .bodyToMono(type)
                .blockOptional()
                .orElseGet(PartitionedResponse::new);
    }

    public void completeJob(String jobKey, Map<String, Object> variables) {
        webClient.post()
                .uri("/jobs/{jobKey}/complete", jobKey)
                .bodyValue(new CompleteJobRequest(variables))
                .retrieve()
                .onStatus(HttpStatusCode::isError, clientResponse ->
                        clientResponse.bodyToMono(String.class)
                                .flatMap(body -> Mono.error(
                                        new ZenBpmException(clientResponse.statusCode(),
                                                "ZenBPM returned: HTTP " + clientResponse.statusCode().value() + " — " + body))))
                .bodyToMono(Void.class)
                .block();
    }

    public ProcessDefinitionResponse fetchProcessDefinition(String key) {
        return webClient.get()
                .uri("/process-definitions/{key}", key)
                .retrieve()
                .bodyToMono(ProcessDefinitionResponse.class)
                .block();
    }

    public void startProcessInstance(String processKey, Map<String, Object> variables, String businessKey) {
        Map<String, Object> body = new java.util.HashMap<>();
        body.put("bpmnProcessId", processKey);
        body.put("variables", variables);
        if (businessKey != null) {
            body.put("businessKey", businessKey);
        }

        webClient.post()
                .uri("/process-instances")
                .bodyValue(body)
                .retrieve()
                .onStatus(HttpStatusCode::isError, clientResponse ->
                        clientResponse.bodyToMono(String.class)
                                .flatMap(body2 -> Mono.error(
                                        new ZenBpmException(clientResponse.statusCode(),
                                                "ZenBPM returned: HTTP " + clientResponse.statusCode().value() + " — " + body2))))
                .bodyToMono(Void.class)
                .block();
    }
}
