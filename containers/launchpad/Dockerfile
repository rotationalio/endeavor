# Dynamic builds
ARG BUILDER_IMAGE=python:3.12-alpine

# Build stage
FROM --platform=${BUILDPLATFORM} ${BUILDER_IMAGE}

# Build args
ARG GIT_REVISION=""

WORKDIR /app

# Copy source code
COPY launchpad/ launchpad/
COPY requirements.txt .

# Install Python dependencies
RUN python -m pip install --no-cache-dir -r requirements.txt

# Configure user and group for the celery worker
RUN addgroup --system workers && \
    adduser --system --ingroup workers worker

LABEL maintainer="Rotational Labs, Inc. <support@rotational.io>"
LABEL description="Launchpad inference server"

CMD [ "celery", "-A", "launchpad", "worker", "--loglevel=info", "--uid=worker", "--gid=workers" ]