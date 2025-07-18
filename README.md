# Endeavor

**Endeavor** is an open-source AI experimentation studio designed to help teams configure, test, and evaluate large language model (LLM) workflows with scientific rigor and speed.

## What problem does Endeavor solve?

Most AI adoption efforts fail not because the models are bad, but because the experimentation is chaotic, undocumented, and misaligned with real business goals. Endeavor helps teams overcome that by:

- Giving power users a way to define structured experiments with clear evaluation criteria
- Supporting side-by-side model comparisons across multiple tasks and prompts
- Making it easy to re-run, iterate, and share experiments
- Enabling reviewers to provide consistent feedback via tagging or voting interfaces
- Providing a UI for experimentation that’s accessible to technical and semi-technical teams

In short, Endeavor is for teams that want to stop guessing about AI and start converging.

## Current Status

We’re building the MVP focused on:
- Principal Investigators: configure, re-run, and compare experiments
- Supporting Reviewers: evaluate model outputs with consistent frameworks
- Local-first development: bootstrap UI + HTMX frontend, Go backend, OpenAI API for inference

Self-hosted model support and orchestration integrations coming Summer 2025.

## Getting Started

OpenRouter is the default inference service for Endeavor. To use Endedavor locally, you should first create an API key from [OpenRouter](https://openrouter.ai/). Then, create a `.env` file in the same directory as `docker-compose.yaml` and put your API key there.

```bash
$ cp .env.template .env
```

**.env**
```
# Inference client
ENDEAVOR_INFERENCE_ENDPOINT_URL=https://openrouter.ai
ENDEAVOR_INFERENCE_API_KEY=your_api_key_here
```

Endeavor can be run locally with [docker compose](https://docs.docker.com/compose/). The `docker-compose.yaml` file is configured with different profiles to enable multiple run modes. The most common case is to run the Endeavor studio.

```bash
$ docker-compose -f docker-compose.yaml --profile studio build
$ docker-compose -f docker-compose.yaml --profile studio up
```

Here are the available profiles:
- `studio`: Runs the full Endeavor studio
- `test`: Runs the Endeavor studio and a mock model server to enable integration testing without an OpenRouter API key

## Database Management

The `db` command is used to manage the endeavor studio database. For example, to load the default task templates into the database, you can use the following command.

```bash
$ go run cmd/db/main.go import -f templates
```

## License

This project is licensed under the BSD 3-Clause License with an additional [Commons Clause](https://commonsclause.com/). See [`LICENSE.txt`](./LICENSE.txt) for details.

## About Rotational Labs

Endeavor is developed by [Rotational Labs](https://rotational.io), a team of engineers and scientists building AI infrastructure for serious work.