-- Migration 001: Rollback create holidays table

DROP TABLE IF EXISTS holidays CASCADE;
