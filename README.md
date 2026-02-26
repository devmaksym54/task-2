# Task 2 – Order completion with outbox

This is the order completion thing with domain events and the outbox pattern. When a order get completed we raise a OrderCompletedEvent and store it in the outbox in the same transaction as the order update, then a background worker read from the outbox and publish to Kafka (using Sarama). Db is Spanner same as the product catalog service.

## How to run

- `make build` – build the migrate and worker binary
- `make test` – run test
- `make test-coverage` – run test with coverage and output coverage.html
- `make migrate` – run migration (need Spanner set up, can use emulator)
- `make worker` – run the outbox worker (need Spanner + Kafka)

You need to set env for Spanner (project, instance, database, and optionally SPANNER_EMULATOR_HOST) and for Kafka (KAFKA_BROKERS, KAFKA_TOPIC). See internal/pkg/config for what it read.

## Structure

Domain (order aggregate, events, event raiser, change tracker) live in internal/app/order/domain. Repo do Retrieve, UpdateConditional and OutboxMuts. The complete_order usecase load the order, call Complete(now), then build a plan with the order update and outbox insert and apply it in one transaction. Worker loop read pending outbox row, publish to Kafka, then mark processed.

REVIEW.md explain why the buggy version (direct publish after update) is bad and why outbox need to be same transaction. ANSWERS.md has the Q&A from the assignment.
