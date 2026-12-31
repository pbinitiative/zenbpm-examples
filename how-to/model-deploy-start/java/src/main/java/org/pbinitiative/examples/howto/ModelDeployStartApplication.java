package org.pbinitiative.examples.howto;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;

/**
 * Boots the application, which runs one command of {@link HowToRunner} and exits. The ZenBPM
 * Spring Boot starter provides the REST client (see application.yml).
 */
@SpringBootApplication
public class ModelDeployStartApplication {
    public static void main(String[] args) {
        SpringApplication.run(ModelDeployStartApplication.class, args);
    }
}
