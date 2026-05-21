CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS resources (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    instance_id TEXT NOT NULL UNIQUE,
    service_id TEXT NOT NULL,
    plan_id TEXT NOT NULL,
    spec JSONB NOT NULL,
    status TEXT NOT NULL DEFAULT 'active'
               CHECK (status IN ('pending', 'validating', 'provisioning', 'active', 'deprovisioning', 'failed')),
    generated_config TEXT,
    last_operation TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_resources_status ON resources(status);
CREATE INDEX idx_resources_instance_id ON resources(instance_id);