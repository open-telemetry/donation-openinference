# Annotation Example

This module demonstrates annotation-based tracing with the OpenInference ByteBuddy agent.

```bash
# 1. Start a local OpenTelemetry-compatible collector
export OTEL_EXPORTER_OTLP_API_KEY=your-key    # optional
export PROJECT_NAME=annotation-example
export OTEL_EXPORTER_OTLP_ENDPOINT=           # optional, defaults to http://localhost:4317

# 2a. Run the example (runtime attach)
cd java
./gradlew :examples:annotation-example:run

# 2b. Run with -javaagent instead
./gradlew :instrumentation:openinference-instrumentation-annotation:jar
java -javaagent:./instrumentation/openinference-instrumentation-annotation/build/libs/openinference-instrumentation-annotation.jar \
     -cp ./examples/annotation-example/build/libs/annotation-example.jar com.arize.examples.annotation.QAApplication
```

The example installs the agent at runtime via `OpenInferenceAgentInstaller`, registers an
`OITracer`, and emits spans for the annotated `QAService`. View the resulting trace tree at
`http://localhost:6006` (local collector UI) or in your OpenTelemetry backend if the relevant
environment variables are set. When running with `-javaagent` the ByteBuddy bootstrap happens automatically,
but your application still needs to call `OpenInferenceAgent.register(...)` so the agent receives
an `OITracer`.
