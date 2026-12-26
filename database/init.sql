CREATE TABLE IF NOT EXISTS organizers (
    id INTEGER PRIMARY KEY,
    user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    type TEXT NOT NULL CHECK (length(trim(type)) > 0),
    name TEXT NOT NULL CHECK (length(trim(name)) > 0),
    country TEXT NOT NULL CHECK (length(trim(country)) > 0),
    city TEXT NOT NULL CHECK (length(trim(city)) > 0),
    address TEXT NOT NULL CHECK (length(trim(address)) > 0),
    websites TEXT,
    emails TEXT,
    phone_numbers TEXT,
    contact_persons TEXT,
    schedule TEXT,
    notes TEXT,
    latitude REAL NOT NULL CHECK (latitude >= -90 AND latitude <= 90),
    longitude REAL NOT NULL CHECK (longitude >= -180 AND longitude <= 180),
    public_visibility BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY,
    username TEXT NOT NULL CHECK (length(trim(username)) > 0),
    email TEXT NOT NULL CHECK (length(trim(email)) > 0),
    password_hash TEXT NOT NULL CHECK (length(trim(password_hash)) > 0),
    access_level INTEGER NOT NULL CHECK (access_level IN (0, 1))
);

CREATE TABLE IF NOT EXISTS sessions (
    uuid TEXT NOT NULL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS contacts (
    id INTEGER PRIMARY KEY,
    organizer_id INTEGER NOT NULL REFERENCES organizers(id) ON DELETE CASCADE,
    first_name TEXT CHECK (first_name IS NULL OR length(trim(first_name)) > 0),
    last_name TEXT CHECK (last_name IS NULL OR length(trim(last_name)) > 0),
    email TEXT COLLATE NOCASE CHECK (email IS NULL OR length(trim(email)) > 0),
    UNIQUE (organizer_id, email),
    CHECK (email IS NOT NULL OR first_name IS NOT NULL OR last_name IS NOT NULL)
);

CREATE TABLE IF NOT EXISTS contact_attempts (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    organizer_id INTEGER NOT NULL REFERENCES organizers(id) ON DELETE CASCADE,
    method TEXT NOT NULL CHECK (method IN ('email', 'phone', 'in_person')),
    status TEXT CHECK (status IN ('not_tried', 'contacted', 'confirmed', 'declined')),
    last_attempted_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    notes TEXT,
    UNIQUE (user_id, organizer_id, method)
);

CREATE TABLE IF NOT EXISTS user_notes (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    organizer_id INTEGER NOT NULL REFERENCES organizers(id) ON DELETE CASCADE,
    body TEXT NOT NULL,
    created_at TEXT
);

CREATE TABLE IF NOT EXISTS tours (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    tour_name TEXT NOT NULL COLLATE NOCASE CHECK (length(trim(tour_name)) > 0),
    project_name TEXT NOT NULL COLLATE NOCASE CHECK (length(trim(project_name)) > 0),
    start_date TEXT NOT NULL CHECK (length(trim(start_date)) > 0),
    end_date TEXT NOT NULL CHECK (length(trim(end_date)) > 0),
    UNIQUE(tour_name, project_name, user_id)
);

CREATE TABLE IF NOT EXISTS tour_stops (
    id INTEGER PRIMARY KEY,
    tour_id INTEGER NOT NULL REFERENCES tours(id) ON DELETE CASCADE,
    organizer_id INTEGER REFERENCES organizers(id),
    type TEXT NOT NULL DEFAULT 'unplanned' CHECK (type IN ('gig', 'travel_day', 'free_day', 'unplanned')),
    date TEXT NOT NULL,
    country TEXT,
    city TEXT,
    notes TEXT,
    CONSTRAINT check_location CHECK (type IN ('travel_day', 'unplanned') OR (country IS NOT NULL AND city IS NOT NULL)),
    CONSTRAINT check_organizer CHECK ((type = 'gig') = (organizer_id IS NOT NULL)),
    UNIQUE (tour_id, date)
);

CREATE TABLE IF NOT EXISTS contact_tour_stops (
    contact_id INTEGER NOT NULL REFERENCES contact_attempts(id) ON DELETE CASCADE,
    tour_stop_id INTEGER NOT NULL REFERENCES tour_stops(id) ON DELETE CASCADE,
    PRIMARY KEY (contact_id, tour_stop_id)
);

CREATE TABLE IF NOT EXISTS tour_stop_finances (
    id INTEGER PRIMARY KEY,
    tour_stop_id INTEGER NOT NULL REFERENCES tour_stops(id) ON DELETE CASCADE,
    category TEXT NOT NULL CHECK (category IN ('gig_fee', 'merch', 'food', 'transport', 'other')),
    amount REAL NOT NULL DEFAULT 0,
    notes TEXT
);

CREATE TABLE IF NOT EXISTS travels (
    id INTEGER PRIMARY KEY,
    from_stop_id INTEGER NOT NULL REFERENCES tour_stops(id) ON DELETE CASCADE,
    to_stop_id INTEGER NOT NULL REFERENCES tour_stops(id) ON DELETE CASCADE,
    mean TEXT NOT NULL CHECK (mean IN ('car', 'taxi', 'bus', 'train', 'plane')),
    cost REAL NOT NULL CHECK (cost >= 0),
    booking_status TEXT CHECK (booking_status IN ('pending', 'booked')),
    notes TEXT
);

CREATE TABLE IF NOT EXISTS accommodations (
    id INTEGER PRIMARY KEY,
    tour_stop_id INTEGER NOT NULL REFERENCES tour_stops(id) ON DELETE CASCADE,
    type TEXT NOT NULL CHECK (type IN ('hotel', 'hostel', 'airbnb', 'guesthouse', 'apartment', 'host_family', 'other')),
    cost REAL NOT NULL CHECK (cost >= 0),
    booking_status TEXT CHECK (booking_status IN ('pending', 'booked')),
    name TEXT,
    address TEXT,
    email TEXT,
    phone_number TEXT,
    notes TEXT
);

CREATE TABLE IF NOT EXISTS email_jobs (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    organizer_id INTEGER NOT NULL REFERENCES organizers(id) ON DELETE CASCADE,
    contact_id REFERENCES contacts(id) ON DELETE SET NULL,
    to_email TEXT NOT NULL,
    subject TEXT NOT NULL,
    body TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'sending', 'sent', 'failed')),
    error TEXT ,
    provider_message_id TEXT,
    attempts INTEGER NOT NULL DEFAULT 0,
    next_attempt_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_email_jobs_due ON email_jobs(status, next_attempt_at);

CREATE TABLE IF NOT EXISTS suppressions (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    email TEXT NOT NULL COLLATE NOCASE,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (user_id, email)
);

CREATE TABLE IF NOT EXISTS email_templates (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL COLLATE NOCASE,
    subject TEXT NOT NULL,
    body TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (user_id, name)
);