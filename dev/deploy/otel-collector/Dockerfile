# Thin wrapper: official contrib binary + wget for Docker HEALTHCHECK (distroless upstream has no shell/tools).
FROM otel/opentelemetry-collector-contrib:0.115.1 AS upstream
FROM debian:bookworm-slim
RUN apt-get update \
	&& apt-get install -y --no-install-recommends ca-certificates wget \
	&& rm -rf /var/lib/apt/lists/*
COPY --from=upstream /otelcol-contrib /otelcol-contrib
EXPOSE 4317 4318 13133
ENTRYPOINT ["/otelcol-contrib"]
