-- +goose Up
CREATE EXTENSION IF NOT EXISTS citext;

CREATE TYPE user_role AS ENUM ('user', 'admin');
CREATE TYPE care_role AS ENUM ('viewer', 'helper', 'manager');
CREATE TYPE care_status AS ENUM ('pending', 'accepted', 'rejected', 'revoked', 'expired');
CREATE TYPE meal_relation AS ENUM ('before_meal', 'after_meal', 'with_meal', 'not_related');
CREATE TYPE pattern AS ENUM ('daily', 'interval', 'weekly', 'monthly_cycle', 'prn');
CREATE TYPE time_label AS ENUM ('morning', 'afternoon', 'evening', 'dawn', 'other');
CREATE TYPE log_status AS ENUM ('taken', 'late', 'skipped');
CREATE TYPE log_source AS ENUM ('self', 'caregiver');
CREATE TYPE sex AS ENUM ('male', 'female', 'unknown');
CREATE TYPE note_kind AS ENUM ('symptom', 'side_effect', 'question', 'other');
CREATE TYPE dose_event_kind AS ENUM ('missed', 'dose_shift');
CREATE TYPE stock_kind AS ENUM ('dose', 'restock', 'adjust', 'expire');
CREATE TYPE preset_status AS ENUM ('draft', 'published', 'archived');
CREATE TYPE sync_op AS ENUM ('upsert', 'delete', 'append', 'supersede');
CREATE TYPE sync_entity AS ENUM (
    'patient', 'patient_note', 'medication', 'medication_log', 'dose_event',
    'stock_tx', 'catalog_item', 'settings', 'care_link', 'care_alert'
);

-- +goose Down
DROP TYPE IF EXISTS sync_entity;
DROP TYPE IF EXISTS sync_op;
DROP TYPE IF EXISTS preset_status;
DROP TYPE IF EXISTS stock_kind;
DROP TYPE IF EXISTS dose_event_kind;
DROP TYPE IF EXISTS note_kind;
DROP TYPE IF EXISTS sex;
DROP TYPE IF EXISTS log_source;
DROP TYPE IF EXISTS log_status;
DROP TYPE IF EXISTS time_label;
DROP TYPE IF EXISTS pattern;
DROP TYPE IF EXISTS meal_relation;
DROP TYPE IF EXISTS care_status;
DROP TYPE IF EXISTS care_role;
DROP TYPE IF EXISTS user_role;
DROP EXTENSION IF EXISTS citext;
