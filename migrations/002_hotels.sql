CREATE TABLE hotels (
                        id BIGSERIAL PRIMARY KEY,
                        name TEXT NOT NULL,
                        city TEXT NOT NULL,
                        description TEXT,
                        is_active BOOLEAN NOT NULL DEFAULT true,
                        created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);