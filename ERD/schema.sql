-- Custom ENUM Types
DO $$ BEGIN
    CREATE TYPE user_role_enum AS ENUM ('Admin', 'Staff', 'User');
EXCEPTION WHEN duplicate_object THEN null; END $$;

DO $$ BEGIN
    CREATE TYPE payment_method_enum AS ENUM ('Transfer', 'COD', 'Qris', 'Other');
EXCEPTION WHEN duplicate_object THEN null; END $$;

DO $$ BEGIN
    CREATE TYPE transaction_status_enum AS ENUM ('Paid', 'Unpaid');
EXCEPTION WHEN duplicate_object THEN null; END $$;

DO $$ BEGIN
    CREATE TYPE preorder_status_enum AS ENUM ('Waiting', 'Canceled', 'Done');
EXCEPTION WHEN duplicate_object THEN null; END $$;

-- Table users (otomatis masuk ke schema 'public' di dalam database 'aas_uas')
CREATE TABLE IF NOT EXISTS users (
  id BIGSERIAL PRIMARY KEY,
  username VARCHAR(45) NOT NULL UNIQUE,
  password TEXT NOT NULL,
  email VARCHAR(255) NULL,
  photo TEXT NULL
);

-- Table role
CREATE TABLE IF NOT EXISTS role (
  id BIGSERIAL PRIMARY KEY,
  users_id BIGINT NOT NULL,
  role user_role_enum NOT NULL,
  CONSTRAINT fk_role_users
    FOREIGN KEY (users_id) REFERENCES users (id)
    ON DELETE NO ACTION ON UPDATE NO ACTION
);
CREATE INDEX IF NOT EXISTS fk_role_users_idx ON role (users_id);

-- Table product
CREATE TABLE IF NOT EXISTS product (
  id BIGSERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  stock INT NOT NULL,
  price BIGINT NOT NULL,
  rating REAL NOT NULL,
  thumbnail TEXT NULL,
  description TEXT NULL,
  author TEXT NULL
);

-- Table genre
CREATE TABLE IF NOT EXISTS genre (
  id BIGSERIAL PRIMARY KEY,
  genre VARCHAR(45) NULL
);

-- Table review
CREATE TABLE IF NOT EXISTS review (
  id BIGSERIAL PRIMARY KEY,
  users_id BIGINT NOT NULL,
  product_id BIGINT NOT NULL,
  rating REAL NULL,
  comment TEXT NULL,
  CONSTRAINT fk_review_users1
    FOREIGN KEY (users_id) REFERENCES users (id)
    ON DELETE NO ACTION ON UPDATE NO ACTION,
  CONSTRAINT fk_review_product1
    FOREIGN KEY (product_id) REFERENCES product (id)
    ON DELETE NO ACTION ON UPDATE NO ACTION
);
CREATE INDEX IF NOT EXISTS fk_review_users1_idx ON review (users_id);
CREATE INDEX IF NOT EXISTS fk_review_product1_idx ON review (product_id);

-- Table transaction
CREATE TABLE IF NOT EXISTS transaction (
  id BIGSERIAL PRIMARY KEY,
  payment payment_method_enum NULL,
  seller BIGINT NOT NULL,
  buyer BIGINT NOT NULL,
  product_id BIGINT NOT NULL,
  items INT NULL,
  status transaction_status_enum NULL,
  "timestamp" TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT fk_transaction_users1
    FOREIGN KEY (seller) REFERENCES users (id)
    ON DELETE NO ACTION ON UPDATE NO ACTION,
  CONSTRAINT fk_transaction_product1
    FOREIGN KEY (product_id) REFERENCES product (id)
    ON DELETE NO ACTION ON UPDATE NO ACTION,
  CONSTRAINT fk_transaction_users2
    FOREIGN KEY (buyer) REFERENCES users (id)
    ON DELETE NO ACTION ON UPDATE NO ACTION
);
CREATE INDEX IF NOT EXISTS fk_transaction_users1_idx ON transaction (seller);
CREATE INDEX IF NOT EXISTS fk_transaction_product1_idx ON transaction (product_id);
CREATE INDEX IF NOT EXISTS fk_transaction_users2_idx ON transaction (buyer);

-- Table product_has_genre
CREATE TABLE IF NOT EXISTS product_has_genre (
  product_id BIGINT NOT NULL,
  genre_id BIGINT NOT NULL,
  PRIMARY KEY (product_id, genre_id),
  CONSTRAINT fk_product_has_genre_product1
    FOREIGN KEY (product_id) REFERENCES product (id)
    ON DELETE NO ACTION ON UPDATE NO ACTION,
  CONSTRAINT fk_product_has_genre_genre1
    FOREIGN KEY (genre_id) REFERENCES genre (id)
    ON DELETE NO ACTION ON UPDATE NO ACTION
);
CREATE INDEX IF NOT EXISTS fk_product_has_genre_genre1_idx ON product_has_genre (genre_id);
CREATE INDEX IF NOT EXISTS fk_product_has_genre_product1_idx ON product_has_genre (product_id);

-- Table preorder
CREATE TABLE IF NOT EXISTS preorder (
  id BIGSERIAL PRIMARY KEY,
  transaction_id BIGINT NOT NULL,
  status preorder_status_enum NULL,
  CONSTRAINT fk_preorder_transaction1
    FOREIGN KEY (transaction_id) REFERENCES transaction (id)
    ON DELETE NO ACTION ON UPDATE NO ACTION
);
CREATE INDEX IF NOT EXISTS fk_preorder_transaction1_idx ON preorder (transaction_id);

-- Table cart (keranjang belanja per user)
CREATE TABLE IF NOT EXISTS cart (
  id BIGSERIAL PRIMARY KEY,
  users_id BIGINT NOT NULL,
  product_id BIGINT NOT NULL,
  qty INT NOT NULL DEFAULT 1,
  CONSTRAINT fk_cart_users
    FOREIGN KEY (users_id) REFERENCES users (id)
    ON DELETE NO ACTION ON UPDATE NO ACTION,
  CONSTRAINT fk_cart_product
    FOREIGN KEY (product_id) REFERENCES product (id)
    ON DELETE NO ACTION ON UPDATE NO ACTION,
  CONSTRAINT cart_users_product_unique UNIQUE (users_id, product_id)
);
CREATE INDEX IF NOT EXISTS fk_cart_users_idx ON cart (users_id);
CREATE INDEX IF NOT EXISTS fk_cart_product_idx ON cart (product_id);

-- Migrasi idempoten untuk DB yang sudah terlanjur dibuat
ALTER TABLE product ADD COLUMN IF NOT EXISTS author TEXT NULL;
ALTER TABLE role ADD CONSTRAINT role_users_unique UNIQUE (users_id);
