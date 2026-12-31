FROM maven:3.9.9-eclipse-temurin-21 AS build

WORKDIR /workspace/app
COPY pom.xml .
COPY src ./src
RUN mvn -B package -DskipTests

FROM eclipse-temurin:21-jre-alpine
WORKDIR /app
COPY --from=build /workspace/app/target/onboarding-workers-1.0.0.jar ./onboarding-workers.jar

ENTRYPOINT ["java", "-jar", "/app/onboarding-workers.jar"]
