CREATE TABLE bookings (
                          id BIGSERIAL PRIMARY KEY,
                          user_id BIGINT NOT NULL REFERENCES users(id),
                          hotel_id BIGINT NOT NULL REFERENCES hotels(id),
                          date_from DATE NOT NULL,
                          date_to DATE NOT NULL,
                          created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_bookings_hotel_dates
ON bookings (hotel_id, date_from, date_to);
