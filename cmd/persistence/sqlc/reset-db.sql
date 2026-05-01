-- Reset database: drop all tables in correct order (respecting foreign keys)
DROP TABLE IF EXISTS product_store_product;
DROP TABLE IF EXISTS store_product;
DROP TABLE IF EXISTS product;
DROP TABLE IF EXISTS selected_stores;
DROP TABLE IF EXISTS refresh_token;
DROP TABLE IF EXISTS app_user;
DROP TABLE IF EXISTS woolworths_session;
DROP TABLE IF EXISTS paknsave_session;
