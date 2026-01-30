CREATE TABLE hotel_availability (
                                    id BIGSERIAL PRIMARY KEY,
                                    hotel_id BIGINT NOT NULL REFERENCES hotels(id),
                                    date_from DATE NOT NULL,
                                    date_to DATE NOT NULL
);
