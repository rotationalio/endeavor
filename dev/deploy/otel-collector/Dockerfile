# Thin wrapper: official contrib binary + wget for Docker HEALTHCHECK (distroless upstream has no shell/tools).
FROM otel/opentelemetry-collector-contrib:0.115.1 AS upstream
FROM debian:bookworm-slim
RUN apt-get update \
	&& apt-get install -y --no-install-recommends ca-certificates wget \
	&& rm -rf /var/lib/apt/lists/*
COPY --from=upstream /otelcol-contrib /otelcol-contrib
COPY docker-entrypoint.sh /docker-entrypoint.sh
RUN chmod +x /docker-entrypoint.sh
EXPOSE 4317 4318 13133
ENTRYPOINT ["/docker-entrypoint.sh"]
CMD ["--config=/etc/otelcol/config.yaml"]
