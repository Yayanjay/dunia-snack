-- Migration 000003: Down migration
DROP TABLE IF EXISTS stock_adjustments CASCADE;
DROP TABLE IF EXISTS repacking_outputs CASCADE;
DROP TABLE IF EXISTS repacking_batches CASCADE;
DROP TABLE IF EXISTS raw_bulk_lots CASCADE;
