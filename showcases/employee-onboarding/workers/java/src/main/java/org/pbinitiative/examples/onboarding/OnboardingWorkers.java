package org.pbinitiative.examples.onboarding;

import java.util.Map;

import org.pbinitiative.zenbpm.grpc.JobContext;
import org.pbinitiative.zenbpm.grpc.JobWorker;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Component;

/**
 * Job workers of the employee onboarding showcase.
 *
 * <p>They do no real work: each one writes what it was asked to do to the console and
 * completes its job, so you can follow the process in the log. A worker completes its job by
 * returning; the map it returns becomes variables of the process instance.
 */
@Component
public class OnboardingWorkers {

    private static final Logger log = LoggerFactory.getLogger(OnboardingWorkers.class);

    /** Serves every send task of the process. The variable "template" says which message to send. */
    @JobWorker("send-email")
    public void sendEmail(JobContext ctx) {
        Map<String, Object> employee = employee(ctx);
        String template = String.valueOf(ctx.getVariables().get("template"));
        String to = switch (template) {
            case "first-day-invitation" -> employee.get("email") + " and " + employee.get("manager");
            case "details-reminder", "access-rejected" -> String.valueOf(employee.get("manager"));
            case "preparation-delayed" -> "the HR team";
            case "welcome" -> String.valueOf(employee.get("email"));
            default -> throw new IllegalArgumentException("unknown e-mail template \"" + template + "\"");
        };
        log.info("[send-email] {}: e-mail \"{}\" to {} about {}, first working day {} (instance {})",
                ctx.getWaitingJob().getElementId(), template, to, employee.get("name"), employee.get("startDate"),
                ctx.getWaitingJob().getInstanceKey());
    }

    @JobWorker("register-in-payroll")
    public Map<String, Object> registerInPayroll(JobContext ctx) {
        Map<String, Object> employee = employee(ctx);
        long instanceKey = ctx.getWaitingJob().getInstanceKey();
        String payrollId = "PAY-" + (instanceKey % 100000);
        log.info("[register-in-payroll] {} ({}) registered in payroll as {} from {} (instance {})",
                employee.get("name"), employee.get("department"), payrollId, employee.get("startDate"), instanceKey);
        return Map.of("payrollId", payrollId);
    }

    @JobWorker("create-user-accounts")
    public Map<String, Object> createUserAccounts(JobContext ctx) {
        Map<String, Object> employee = employee(ctx);
        String email = String.valueOf(employee.get("email"));
        String username = email.contains("@") ? email.substring(0, email.indexOf('@')) : email;
        log.info("[create-user-accounts] account \"{}\" created for {} with {} access (instance {})",
                username, employee.get("name"), ctx.getVariables().get("accessLevel"),
                ctx.getWaitingJob().getInstanceKey());
        return Map.of("username", username);
    }

    /** The variable every instance of the process starts with. */
    @SuppressWarnings("unchecked")
    private static Map<String, Object> employee(JobContext ctx) {
        Object employee = ctx.getVariables().get("employee");
        if (employee instanceof Map<?, ?> map) {
            return (Map<String, Object>) map;
        }
        throw new IllegalArgumentException("the job has no variable \"employee\"");
    }
}
