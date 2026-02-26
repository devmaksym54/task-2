# Code review – buggy order completion

## 1. Why direct publish breaks reliability

When you publish the event right after updating the order in a separate step, theres no atomicity between the database write and the message bus. So if the process crash or the network fail or the event bus reject the message after the order is already updated, you end up in a bad state – order is completed in the db but no event ever get delivered. Downstream stuff like inventory or billing never see the completion so their view dont match whats actually in the system. And recovery is a pain cause you cant really "republish" from the order table without duplicating logic and risk sending duplicate or missing events.

## 2. Exact failure scenario

1. The usecase update the order in the db – uc.db.Update(order) succeed and the order is now StatusCompleted.
2. Right before or during uc.eventBus.Publish(event) something go wrong – process get killed (OOM, deploy, crash), or network to the event bus timeout, or the bus return an error (broker down, validation, whatever).
3. Code return the error to the caller. Order stay completed in the db but the event never get published.
4. So in the end you have the order completed in the system of record but no OrderCompletedEvent is ever delivered. Consumers never run, system is inconsistent and theres no built-in way to retry publishing that event.

## 3. Why outbox has to be in the same transaction

The outbox row need to be written in the **same transaction** as the order update so both operations share one commit. So either both the order change and the outbox entry get committed or neither. That way theres no state where the order is updated but the outbox dont have the event – if the transaction commit, the event is always there for a worker to publish. And if the transaction fail or rollback, you dont get an "orphan" completed order without a outbox record. Then a separate worker can read pending outbox rows and publish to Kafka with at-least-once semantics. If it crash after publish but before marking processed you just retry – same event might be delivered more than once so consumers gotta be idempotent. So same transaction give you atomicity between domain state and event capture and the worker turn that into something you can retry reliably.
