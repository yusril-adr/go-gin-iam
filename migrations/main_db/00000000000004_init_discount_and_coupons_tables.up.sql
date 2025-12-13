CREATE TABLE discounts (
    id UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    description VARCHAR(255) NOT NULL,
    type VARCHAR(255) NOT NULL,
    value DECIMAL(10,2) NOT NULL,
    max_discount DECIMAL(10,2),
    start_date TIMESTAMP NOT NULL,
    end_date TIMESTAMP NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT FALSE,
    is_stackable BOOLEAN NOT NULL DEFAULT FALSE,

    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP DEFAULT NULL
);

CREATE TABLE discount_conditions (
    id UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    discount_id UUID NOT NULL,
    condition_type VARCHAR(255) NOT NULL,
    condition_value VARCHAR(255) NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP DEFAULT NULL,

    CONSTRAINT fk_discount_conditions_discount
        FOREIGN KEY (discount_id) REFERENCES discounts(id) ON DELETE CASCADE
);

CREATE TABLE coupon_codes (
    id UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    discount_id UUID NOT NULL,
    code VARCHAR(255) NOT NULL,
    usage_limit INT NOT NULL,
    usage_limit_per_user INT NOT NULL,
    used_count INT NOT NULL DEFAULT 0,

    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP DEFAULT NULL,

    CONSTRAINT fk_coupon_codes_discount
        FOREIGN KEY (discount_id) REFERENCES discounts(id) ON DELETE CASCADE
);

CREATE TABLE coupon_redemptions (
    id UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    coupon_id UUID NOT NULL,
    user_id UUID NOT NULL,
    booking_id UUID NOT NULL,
    redeemed_at TIMESTAMP NOT NULL DEFAULT now(),

    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP DEFAULT NULL,

    CONSTRAINT fk_coupon_redemptions_coupon
        FOREIGN KEY (coupon_id) REFERENCES coupon_codes(id) ON DELETE CASCADE,
    CONSTRAINT fk_coupon_redemptions_user
        FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE applied_discounts (
    id UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    booking_id UUID NOT NULL,
    discount_id UUID NOT NULL,
    discount_amount DECIMAL(10,2) NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    deleted_at TIMESTAMP DEFAULT NULL,

    CONSTRAINT fk_applied_discounts_discount
        FOREIGN KEY (discount_id) REFERENCES discounts(id)
);