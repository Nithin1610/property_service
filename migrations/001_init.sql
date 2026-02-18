-- =========================
-- EXTENSIONS
-- =========================
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- =========================
-- META TABLES
-- =========================
CREATE TABLE category_details (
    id SERIAL PRIMARY KEY,
    category_name TEXT NOT NULL UNIQUE,
    category_image TEXT ,
    category_description TEXT
);

CREATE TABLE government_id_types (
    id SERIAL PRIMARY KEY,
    type_name TEXT NOT NULL UNIQUE
);

-- =========================
-- PROPERTIES
-- =========================
CREATE TABLE properties (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    host_id UUID NOT NULL,
    owner_first_name TEXT,
    owner_last_name TEXT,
    property_name TEXT NOT NULL,
    category_id INT REFERENCES category_details(id),
    default_check_in_time TIME,
    default_check_out_time TIME,
    property_description TEXT,
    government_type_id INT REFERENCES government_id_types(id),
    government_id_number TEXT,
    government_id_url TEXT,
    amenities TEXT[], 
    housing_rules TEXT[],
    cancellation_policy TEXT,
    address TEXT,
    state TEXT,
    city TEXT,
    postal_code TEXT,
    latitude DOUBLE PRECISION,
    longitude DOUBLE PRECISION,
    status TEXT CHECK (status IN ('draft','pending','active','suspended')),
    admin_approved BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    deleted_at TIMESTAMP
);


-- =========================
-- PROPERTY FILES
-- =========================
CREATE TABLE property_documents (
    id SERIAL PRIMARY KEY,
    property_id UUID REFERENCES properties(id) ON DELETE CASCADE,
    document_name TEXT,
    document_url TEXT,
    deleted_at TIMESTAMP
);

CREATE TABLE property_images (
    id SERIAL PRIMARY KEY,
    property_id UUID REFERENCES properties(id) ON DELETE CASCADE,
    image_name TEXT,
    image_url TEXT,
    image_label TEXT CHECK (image_label IN ('cover','profile'))
);

-- =========================
-- HOTEL ROOM TYPES
-- =========================
CREATE TABLE hotel_room_types (
    id SERIAL PRIMARY KEY,
    room_type TEXT UNIQUE,
    room_price DECIMAL
);

-- =========================
-- UNITS
-- =========================
CREATE TABLE units (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID REFERENCES properties(id) ON DELETE CASCADE,
    room_name TEXT DEFAULT 'Room',
    floor_number INT,
    room_type_id INT REFERENCES hotel_room_types(id),
    tenure_details_id INT,
    room_amenities TEXT,
    guest_count INT,
    check_in_time TIME,
    check_out_time TIME,
    price_per_hour DECIMAL,
    price_per_day DECIMAL,
    minimum_price_range DECIMAL,
    maximum_price_range DECIMAL,
    price_per_session DECIMAL,
    hourly_enabled BOOLEAN DEFAULT FALSE,
    auto_renewal BOOLEAN DEFAULT FALSE,
    status TEXT CHECK (status IN ('active','inactive','expired')),
    is_blocked BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW()
);

-- =========================
-- UNIT IMAGES
-- =========================
CREATE TABLE unit_images (
    id SERIAL PRIMARY KEY,
    unit_id UUID REFERENCES units(id) ON DELETE CASCADE,
    image_name TEXT,
    image_url TEXT
);

-- =========================
-- PROPERTY META TABLES
-- =========================
CREATE TABLE hotel_meta (
    property_id UUID PRIMARY KEY REFERENCES properties(id) ON DELETE CASCADE,
    star_rating INT,
    hourly_enabled BOOLEAN
);

CREATE TABLE villa_meta (
    property_id UUID PRIMARY KEY REFERENCES properties(id) ON DELETE CASCADE,
    bedrooms INT,
    bathrooms INT,
    pool_available BOOLEAN
);

CREATE TABLE venue_meta (
    property_id UUID PRIMARY KEY REFERENCES properties(id) ON DELETE CASCADE,
    capacity INT,
    events_allowed BOOLEAN
);

CREATE TABLE fitness_meta (
    property_id UUID PRIMARY KEY REFERENCES properties(id) ON DELETE CASCADE,
    fitness_type TEXT,
    default_session_minutes INT
);

CREATE TABLE microspace_meta (
    property_id UUID PRIMARY KEY REFERENCES properties(id) ON DELETE CASCADE,
    microspace_type TEXT,
    daily_only BOOLEAN
);

-- =========================
-- PROPERTY STAFF
-- =========================
CREATE TABLE property_staff (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID REFERENCES properties(id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    role TEXT,
    status TEXT,
    assigned_at TIMESTAMP DEFAULT NOW()
);

-- =========================
-- SESSIONS
-- =========================
CREATE TABLE sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID REFERENCES properties(id) ON DELETE CASCADE,
    unit_id UUID REFERENCES units(id) ON DELETE CASCADE,
    name TEXT,
    start_at TIMESTAMP,
    end_at TIMESTAMP,
    capacity INT,
    price DECIMAL,
    status TEXT
);

-- =========================
-- ROOM SUBSCRIPTIONS
-- =========================
CREATE TABLE tenure_plans (
    id SERIAL PRIMARY KEY,
    tenure_name TEXT,
    discount_percentage DECIMAL,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE room_subscriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    unit_id UUID REFERENCES units(id) ON DELETE CASCADE,
    plan_id INT REFERENCES tenure_plans(id),
    status TEXT CHECK (status IN ('active','expired','cancelled','paused')),
    start_date DATE,
    end_date DATE,
    auto_renew BOOLEAN,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE room_subscription_payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    subscription_id UUID REFERENCES room_subscriptions(id) ON DELETE CASCADE,
    amount_paid DECIMAL,
    currency TEXT,
    status TEXT CHECK (status IN ('paid','failed')),
    paid_at TIMESTAMP
);
--=================
--INSERT QUERYS
--=================
INSERT INTO government_id_types (type_name)
VALUES
('Aadharcard'),
('Pancard'),
('Passport'),
('Votercard'),
('Drivinglicense');

INSERT INTO hotel_room_types (room_type, room_price)
VALUES
('Standard', 944),
('Deluxe', 1416),
('Ultra deluxe', 1770);

INSERT INTO tenure_plans (tenure_name, discount_percentage)
VALUES
('1 Month', 0),
('3 Months', 0),
('6 Months', 5),
('12 Months', 10);

INSERT INTO category_details (category_name) VALUES
('Hotels'),
('Villas'),
('Venues'),
('Fitness'),
('Microspaces');
