CREATE TABLE bookings (
    id UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    screening_schedule_id UUID NOT NULL,
    total_amount DECIMAL(10,2) NOT NULL,
    booking_time TIMESTAMP NOT NULL DEFAULT now(),
    status TEXT NOT NULL,
    total_price DECIMAL(10,2) NOT NULL,
    expires_at TIMESTAMP NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP DEFAULT NULL,

    CONSTRAINT fk_bookings_user
        FOREIGN KEY (user_id) REFERENCES users(id),
    CONSTRAINT fk_bookings_schedule
        FOREIGN KEY (screening_schedule_id) REFERENCES screening_schedules(id)
);

CREATE TABLE payments (
    id UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    booking_id UUID NOT NULL,
    provider TEXT NOT NULL,
    provider_reference TEXT NOT NULL,
    status TEXT NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    paid_at TIMESTAMP,

    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP DEFAULT NULL,

    CONSTRAINT fk_payments_booking
        FOREIGN KEY (booking_id) REFERENCES bookings(id) ON DELETE CASCADE
);