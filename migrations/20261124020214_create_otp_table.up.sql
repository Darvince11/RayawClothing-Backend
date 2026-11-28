CREATE TABLE IF NOT EXISTS otp (
    id SERIAL,
    code VARCHAR(255) NOT NULL,
    expire TIMESTAMPTZ NOT NULL,
    create_at TIMESTAMPTZ DEFAULT Now(),
    
    constraint pk_opt PRIMARY KEY (id)
);
