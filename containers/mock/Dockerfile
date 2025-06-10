# Dynamic builds
ARG BUILDER_IMAGE=python:3.12-alpine

# Build stage
FROM --platform=${BUILDPLATFORM} ${BUILDER_IMAGE}

# Build args
ARG GIT_REVISION=""

WORKDIR /app

# Copy source code
COPY mock/ mock/

LABEL maintainer="Rotational Labs, Inc. <support@rotational.io>"
LABEL description="Mock model API server"

CMD [ "python", "-m", "mock.serve" ]