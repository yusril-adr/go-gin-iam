CREATE TABLE seat_types (
    id UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    multiplier DECIMAL(8,2) NOT NULL DEFAULT 1.00,

    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP DEFAULT NULL
);

CREATE TABLE seats (
    id UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    row CHAR NOT NULL,
    "column" INT NOT NULL,
    seat_type_id UUID NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP DEFAULT NULL,

    CONSTRAINT fk_seats_seat_type
        FOREIGN KEY (seat_type_id) REFERENCES seat_types(id)
);

CREATE TABLE locations (
    id UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP DEFAULT NULL
);

CREATE TABLE theaters (
    id UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    location_id UUID NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP DEFAULT NULL,

    CONSTRAINT fk_theaters_location
        FOREIGN KEY (location_id) REFERENCES locations(id)
);

CREATE TABLE theater_seats (
    id UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    theater_id UUID NOT NULL,
    seat_id UUID NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP DEFAULT NULL,

    CONSTRAINT fk_theater_seats_theater
        FOREIGN KEY (theater_id) REFERENCES theaters(id) ON DELETE CASCADE,
    CONSTRAINT fk_theater_seats_seat
        FOREIGN KEY (seat_id) REFERENCES seats(id) ON DELETE CASCADE
);

CREATE TABLE movies (
    id UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    title VARCHAR(255) NOT NULL,
    overview TEXT NOT NULL,
    genres VARCHAR(255) NOT NULL,
    poster_url VARCHAR(255) NOT NULL,
    duration_minutes INT NOT NULL,
    release_date DATE NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP DEFAULT NULL
);

CREATE TABLE screenings (
    id UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    theater_id UUID NOT NULL,
    movie_id UUID NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP DEFAULT NULL,

    CONSTRAINT fk_screenings_theater
        FOREIGN KEY (theater_id) REFERENCES theaters(id),
    CONSTRAINT fk_screenings_movie
        FOREIGN KEY (movie_id) REFERENCES movies(id)
);

CREATE TABLE screening_schedules (
    id UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    screening_id UUID NOT NULL,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP DEFAULT NULL,

    CONSTRAINT fk_screening_schedules_screening
        FOREIGN KEY (screening_id) REFERENCES screenings(id) ON DELETE CASCADE
);

CREATE TABLE screening_prices (
    id UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    screening_schedule_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    base_price INT NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP DEFAULT NULL,

    CONSTRAINT fk_screening_prices_schedule
        FOREIGN KEY (screening_schedule_id) REFERENCES screening_schedules(id) ON DELETE CASCADE
);