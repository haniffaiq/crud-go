-- +goose Up
-- 0) extension & schema
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE SCHEMA IF NOT EXISTS katar;

-- 1) books
CREATE TABLE IF NOT EXISTS katar.books (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  title TEXT NOT NULL,
  author TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_books_created_at ON katar.books (created_at DESC);

-- 2) transactions
CREATE TABLE IF NOT EXISTS katar.transactions (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  date TIMESTAMPTZ NOT NULL,
  description TEXT NOT NULL,
  category TEXT NOT NULL,
  type TEXT NOT NULL CHECK (type IN ('MASUK','KELUAR')),
  amount BIGINT NOT NULL CHECK (amount >= 0),
  attachments TEXT[] NOT NULL DEFAULT '{}',
  created_by TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 3) users
CREATE TABLE IF NOT EXISTS katar.users (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email TEXT NOT NULL UNIQUE,
  password TEXT NOT NULL,
  name TEXT NOT NULL,
  role TEXT NOT NULL DEFAULT 'user'
       CHECK (role IN ('user','admin','finance','writer','content')),
  is_active BOOLEAN NOT NULL DEFAULT true,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_users_email ON katar.users(email);

-- (opsional) seed DEV
-- INSERT INTO katar.users(email,password,name,role) VALUES (...);

-- +goose Down
DROP INDEX IF EXISTS katar.idx_users_email;
DROP TABLE IF EXISTS katar.users;
DROP TABLE IF EXISTS katar.transactions;
DROP INDEX IF EXISTS katar.idx_books_created_at;
DROP TABLE IF EXISTS katar.books;
-- (jangan drop schema/extension kalau share environment)
