CREATE TABLE orders (
    order_id STRING(36) NOT NULL,
    customer_id STRING(36) NOT NULL,
    total_amount INT64 NOT NULL,
    status STRING(20) NOT NULL,
    version INT64 NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    completed_at TIMESTAMP
) PRIMARY KEY (order_id);

CREATE TABLE outbox_events (
    event_id STRING(36) NOT NULL,
    event_type STRING(100) NOT NULL,
    aggregate_id STRING(36) NOT NULL,
    payload JSON NOT NULL,
    status STRING(20) NOT NULL,
    created_at TIMESTAMP NOT NULL,
    processed_at TIMESTAMP
) PRIMARY KEY (event_id);

CREATE INDEX idx_outbox_status_created ON outbox_events(status, created_at);
