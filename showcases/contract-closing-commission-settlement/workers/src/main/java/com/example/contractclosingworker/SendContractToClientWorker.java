package com.example.contractclosingworker;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Component;
import org.pbinitiative.zenbpm.grpc.JobContext;
import org.pbinitiative.zenbpm.grpc.JobWorker;

@Component
public class SendContractToClientWorker {

    private static final Logger log = LoggerFactory.getLogger(SendContractToClientWorker.class);

    @JobWorker("send-contract-to-client")
    public void handle(JobContext ctx) {
        log.info("Sending contract to client per email. Job '{}', variables: {}", ctx.getWaitingJob().getKey(), ctx.getVariables());
    }
}
