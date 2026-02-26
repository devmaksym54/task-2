# Answers

## Q1 – at-least-once vs exactly-once and how consumers should handle it

The worker read a event, publish to Kafka, then mark it processed. If it crash after publishing but before updating the outbox row, when it restart it will read the same event again and publish it a second time. So its **at-least-once** not exactly-once – the same event can get sent more than once.

Consumers need to handle duplicate safely. Treat the event as idempotent – use a stable idempotency key like event_id from the outbox and skip or no-op when that key was already processed. Store processed event id's in the consumer store and check before applying side effects. When you can make the action naturally idempotent like "set order X to completed" instead of "increment counter" without dedup.

## Q2 – outbox table schema

**Columns and types:**

| Column       | Type        | Description                                           |
|-------------|-------------|-------------------------------------------------------|
| event_id    | STRING(36)  | Primary key, UUID of the outbox entry                 |
| event_type  | STRING(100) | Event type e.g. order.completed                       |
| aggregate_id| STRING(36)  | Id of the aggregate that produced the event           |
| payload     | JSON        | Serialized event body                                 |
| status      | STRING(20)  | pending or processed                                  |
| created_at  | TIMESTAMP   | When the event was written                            |
| processed_at| TIMESTAMP   | When it was successfully published (nullable)         |

**Indexes:** Primary key on event_id for unique identity and idempotent processing. Index on (status, created_at) so the worker can query WHERE status = 'pending' ORDER BY created_at and process in order.

**How to not process the same event twice:** Worker update the row with status = 'processed' and processed_at = now only after a successful publish. Once status is processed the row is excluded from the pending query so the same row dont get picked again. If the worker crash after publish but before the update the row stay pending and get read again (at-least-once). So consumers need to deduplicate by event_id or whatever idempotency key you use.

## Q3 – completed then cancelled, consumer see them in wrong order

**What go wrong:** Consumer see OrderCancelledEvent (t=1) first then OrderCompletedEvent (t=0). So it might treat the order as cancelled and then "completed" again or update state in wrong order (mark cancelled then completed) and you get wrong final state like order shown as completed even though it was cancelled.

**How to get ordering right:** Publish with a key (order_id / aggregate_id) so Kafka send all events for the same order to the same partition – consumers read in offset order so they see events for that order in the order they was produced. In the outbox the worker do SELECT ... WHERE status = 'pending' ORDER BY created_at and publish in that order – use created_at from the event (event.OccurredAt()) when writing the outbox so order reflect when it actually happened. You can also add a sequence or version per aggregate in the payload and have consumers reject or buffer out-of-order events and only apply when the sequence is the next expected one.

## Q4 – 10 million unprocessed events cause consumer was down a week

You wanna increase throughput – bigger batch size per poll, more workers (scale horizontal), tune Kafka producer (batching, compression, parallelism) so each worker can push more events per second. If some events are more critical use a separate topic or priority column and process high priority or recent one first then backfill the rest. Monitor outbox size and consumer lag, add alert and maybe throttle or pause non critical producer until backlog go down. Use multiple worker instance so several worker drain the table in parallel without stepping on each other (e.g. claim row with UPDATE ... WHERE status = 'pending' LIMIT N then publish and mark processed). And scale the Kafka consumer group so more partition can be consumed in parallel and downstream can keep up with the burst.

## Q5 – whats wrong with time.Now() in OutboxMuts

Using time.Now() for created_at when you insert the outbox row mean the timestamp is **when the repo run** not when the domain event actually occurred. That mess up ordering of events by occurrence time, make audit and debug harder (event time vs when you persisted can be different), and the worker might process or order event wrong if it rely on created_at.

Use **event.OccurredAt()** (or whatever the domain event have) instead. Thats when the domain logic raised the event and match the business meaning of "when this happened" so ordering and audit trail stay correct.
