-- Baseline schema matching the 15 GORM models in Narwastu-Connect-Backend.

CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    provider TEXT NOT NULL,
    provider_id TEXT NOT NULL,
    email TEXT,
    name TEXT,
    avatar_url TEXT,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_users_provider ON users (provider);
CREATE INDEX IF NOT EXISTS idx_users_provider_id ON users (provider_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users (email);

CREATE TABLE IF NOT EXISTS verses (
    id BIGSERIAL PRIMARY KEY,
    verse_reference TEXT,
    verse_text TEXT,
    shares BIGINT DEFAULT 0,
    created_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS verse_likes (
    id BIGSERIAL PRIMARY KEY,
    verse_id BIGINT NOT NULL REFERENCES verses(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_verse_likes_verse_id ON verse_likes (verse_id);
CREATE INDEX IF NOT EXISTS idx_verse_likes_user_id ON verse_likes (user_id);

CREATE TABLE IF NOT EXISTS events (
    id BIGSERIAL PRIMARY KEY,
    title TEXT,
    date_time TIMESTAMPTZ,
    location TEXT,
    description TEXT,
    image_url TEXT,
    deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_events_deleted_at ON events (deleted_at);

CREATE TABLE IF NOT EXISTS sites (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE,
    description TEXT,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_sites_deleted_at ON sites (deleted_at);

CREATE TABLE IF NOT EXISTS members (
    id BIGSERIAL PRIMARY KEY,
    nik TEXT DEFAULT NULL,
    full_name VARCHAR(100) NOT NULL,
    family_name VARCHAR(100),
    place_of_birth VARCHAR(50),
    date_of_birth TIMESTAMPTZ NOT NULL,
    gender VARCHAR(10),
    address TEXT,
    phone VARCHAR(20),
    email VARCHAR(100),
    baptism_date TIMESTAMPTZ,
    site_id BIGINT REFERENCES sites(id) ON UPDATE CASCADE ON DELETE SET NULL,
    marital_status VARCHAR(20),
    photo_url TEXT,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_members_nik ON members (nik);
CREATE INDEX IF NOT EXISTS idx_members_deleted_at ON members (deleted_at);

CREATE TABLE IF NOT EXISTS family_relationships (
    id BIGSERIAL PRIMARY KEY,
    member_id BIGINT REFERENCES members(id) ON DELETE CASCADE,
    family_member_id BIGINT REFERENCES members(id) ON DELETE CASCADE,
    relationship_type VARCHAR(50) NOT NULL,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_family_relationships_deleted_at ON family_relationships (deleted_at);

CREATE TABLE IF NOT EXISTS sermons (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    main_verse VARCHAR(100) NOT NULL,
    preacher VARCHAR(100) NOT NULL,
    date TIMESTAMPTZ NOT NULL,
    content TEXT NOT NULL,
    image_url TEXT,
    profile_image TEXT,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_sermons_deleted_at ON sermons (deleted_at);

CREATE TABLE IF NOT EXISTS service_schedules (
    id BIGSERIAL PRIMARY KEY,
    date TIMESTAMPTZ,
    leader TEXT,
    singers JSONB,
    tambourines JSONB,
    banners JSONB,
    musicians JSONB,
    multimedia JSONB,
    collectors JSONB,
    worship_groups JSONB,
    deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_service_schedules_deleted_at ON service_schedules (deleted_at);

CREATE TABLE IF NOT EXISTS accounts (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS transactions (
    id BIGSERIAL PRIMARY KEY,
    account_id BIGINT REFERENCES accounts(id),
    date TIMESTAMPTZ,
    type VARCHAR(10) CHECK (type IN ('DEBIT', 'CREDIT')),
    amount BIGINT,
    description TEXT,
    created_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS balances (
    id BIGSERIAL PRIMARY KEY,
    account_id BIGINT REFERENCES accounts(id),
    balance BIGINT,
    last_updated TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS organizations (
    id BIGSERIAL PRIMARY KEY,
    category VARCHAR(100) NOT NULL,
    jabatan VARCHAR(100) NOT NULL,
    nama VARCHAR(150) NOT NULL,
    quote TEXT,
    profile_pic VARCHAR(255),
    deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_organizations_deleted_at ON organizations (deleted_at);

CREATE TABLE IF NOT EXISTS warta_jemaats (
    id BIGSERIAL PRIMARY KEY,
    title TEXT,
    url TEXT,
    year BIGINT,
    month BIGINT,
    created_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS admins (
    id BIGSERIAL PRIMARY KEY,
    name TEXT,
    phone_number TEXT,
    email TEXT NOT NULL,
    password TEXT,
    role TEXT,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_admins_email ON admins (email);
