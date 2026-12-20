CREATE TABLE metrics.metrics(
    id VARCHAR NOT NULL,
    "type" VARCHAR NOT NULL,
    "value" DOUBLE PRECISION,
    delta BIGINT,
    PRIMARY KEY (id, "type")
    );