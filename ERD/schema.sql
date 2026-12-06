ALTER TABLE "public"."role" DROP CONSTRAINT "fk_role_users";
ALTER TABLE "public"."review" DROP CONSTRAINT "fk_review_users1";
ALTER TABLE "public"."transaction" DROP CONSTRAINT "fk_transaction_users1";
ALTER TABLE "public"."transaction" DROP CONSTRAINT "fk_transaction_users2";
ALTER TABLE "public"."cart" DROP CONSTRAINT "fk_cart_users";
ALTER TABLE "public"."preorder" DROP CONSTRAINT "fk_preorder_transaction1";
ALTER TABLE "public"."product_has_genre" DROP CONSTRAINT "fk_product_has_genre_genre1";
ALTER TABLE "public"."product_has_genre" DROP CONSTRAINT "fk_product_has_genre_product1";
ALTER TABLE "public"."review" DROP CONSTRAINT "fk_review_product1";
ALTER TABLE "public"."transaction" DROP CONSTRAINT "fk_transaction_product1";
ALTER TABLE "public"."cart" DROP CONSTRAINT "fk_cart_product";
DROP TABLE IF EXISTS "public"."users";
DROP TABLE IF EXISTS "public"."role";
DROP TABLE IF EXISTS "public"."product_has_genre";
DROP TABLE IF EXISTS "public"."review";
DROP TABLE IF EXISTS "public"."transaction";
DROP TABLE IF EXISTS "public"."genre";
DROP TABLE IF EXISTS "public"."preorder";
DROP TABLE IF EXISTS "public"."product";
DROP TABLE IF EXISTS "public"."cart";
CREATE TABLE "public"."users" ( 
  "id" SERIAL,
  "username" VARCHAR(45) NOT NULL,
  "password" TEXT NOT NULL,
  "email" VARCHAR(255) NULL,
  "photo" TEXT NULL,
  CONSTRAINT "users_pkey" PRIMARY KEY ("id"),
  CONSTRAINT "users_username_key" UNIQUE ("username")
);
CREATE TABLE "public"."role" ( 
  "id" SERIAL,
  "users_id" BIGINT NOT NULL,
  "role" USER_ROLE_ENUM NOT NULL,
  CONSTRAINT "role_pkey" PRIMARY KEY ("id"),
  CONSTRAINT "role_users_unique" UNIQUE ("users_id")
);
CREATE TABLE "public"."product_has_genre" ( 
  "product_id" BIGINT NOT NULL,
  "genre_id" BIGINT NOT NULL,
  CONSTRAINT "product_has_genre_pkey" PRIMARY KEY ("product_id", "genre_id")
);
CREATE TABLE "public"."review" ( 
  "id" SERIAL,
  "users_id" BIGINT NOT NULL,
  "product_id" BIGINT NOT NULL,
  "rating" REAL NULL,
  "comment" TEXT NULL,
  CONSTRAINT "review_pkey" PRIMARY KEY ("id")
);
CREATE TABLE "public"."transaction" ( 
  "id" SERIAL,
  "payment" PAYMENT_METHOD_ENUM NULL,
  "seller" BIGINT NOT NULL,
  "buyer" BIGINT NOT NULL,
  "product_id" BIGINT NOT NULL,
  "items" INTEGER NULL,
  "status" TRANSACTION_STATUS_ENUM NULL,
  "timestamp" TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ,
  CONSTRAINT "transaction_pkey" PRIMARY KEY ("id")
);
CREATE TABLE "public"."genre" ( 
  "id" SERIAL,
  "genre" VARCHAR(45) NULL,
  CONSTRAINT "genre_pkey" PRIMARY KEY ("id")
);
CREATE TABLE "public"."preorder" ( 
  "id" SERIAL,
  "transaction_id" BIGINT NOT NULL,
  "status" PREORDER_STATUS_ENUM NULL,
  CONSTRAINT "preorder_pkey" PRIMARY KEY ("id")
);
CREATE TABLE "public"."product" ( 
  "id" SERIAL,
  "name" TEXT NOT NULL,
  "stock" INTEGER NOT NULL,
  "price" BIGINT NOT NULL,
  "rating" REAL NOT NULL,
  "thumbnail" TEXT NULL,
  "description" TEXT NULL,
  "author" TEXT NULL,
  CONSTRAINT "product_pkey" PRIMARY KEY ("id")
);
CREATE TABLE "public"."cart" ( 
  "id" SERIAL,
  "users_id" BIGINT NOT NULL,
  "product_id" BIGINT NOT NULL,
  "qty" INTEGER NOT NULL DEFAULT 1 ,
  CONSTRAINT "cart_pkey" PRIMARY KEY ("id"),
  CONSTRAINT "cart_users_product_unique" UNIQUE ("users_id", "product_id")
);
ALTER TABLE "public"."users" DISABLE TRIGGER ALL;
ALTER TABLE "public"."role" DISABLE TRIGGER ALL;
ALTER TABLE "public"."product_has_genre" DISABLE TRIGGER ALL;
ALTER TABLE "public"."review" DISABLE TRIGGER ALL;
ALTER TABLE "public"."transaction" DISABLE TRIGGER ALL;
ALTER TABLE "public"."genre" DISABLE TRIGGER ALL;
ALTER TABLE "public"."preorder" DISABLE TRIGGER ALL;
ALTER TABLE "public"."product" DISABLE TRIGGER ALL;
ALTER TABLE "public"."cart" DISABLE TRIGGER ALL;
INSERT INTO "public"."users" ("id", "username", "password", "email", "photo") VALUES (1, 'admin', '$2a$10$r.JZV7g03p0Ho7kmgGE.EOIovz4a9qHnBa1DVfw9BR/qLYiQ3dlEy', 'admin@toko.test', NULL);
INSERT INTO "public"."users" ("id", "username", "password", "email", "photo") VALUES (2, 'pegawai', '$2a$10$I7OyI6l./Aji7nI6Jq7dEeGViDDHrEm82.MMNfZ6B9KrjFm0S7Kiu', 'pegawai@toko.test', NULL);
INSERT INTO "public"."users" ("id", "username", "password", "email", "photo") VALUES (3, 'budi', '$2a$10$DFhePOdfQ2hcEb/kwfPDtO7MZnYuylAwMFg7/vpPIQXkK9/9ZuHV.', 'budi@toko.test', NULL);
INSERT INTO "public"."role" ("id", "users_id", "role") VALUES (1, 1, 'Admin');
INSERT INTO "public"."role" ("id", "users_id", "role") VALUES (2, 2, 'Staff');
INSERT INTO "public"."role" ("id", "users_id", "role") VALUES (3, 3, 'User');
INSERT INTO "public"."product_has_genre" ("product_id", "genre_id") VALUES (1, 1);
INSERT INTO "public"."product_has_genre" ("product_id", "genre_id") VALUES (2, 4);
INSERT INTO "public"."product_has_genre" ("product_id", "genre_id") VALUES (3, 2);
INSERT INTO "public"."product_has_genre" ("product_id", "genre_id") VALUES (4, 3);
INSERT INTO "public"."product_has_genre" ("product_id", "genre_id") VALUES (5, 5);
INSERT INTO "public"."product_has_genre" ("product_id", "genre_id") VALUES (6, 1);
INSERT INTO "public"."product_has_genre" ("product_id", "genre_id") VALUES (7, 2);
INSERT INTO "public"."transaction" ("id", "payment", "seller", "buyer", "product_id", "items", "status", "timestamp") VALUES (1, 'Transfer', 1, 2, 7, 1, 'Paid', '2026-12-06 12:40:16.95011');
INSERT INTO "public"."genre" ("id", "genre") VALUES (1, 'Fiksi');
INSERT INTO "public"."genre" ("id", "genre") VALUES (2, 'Non-Fiksi');
INSERT INTO "public"."genre" ("id", "genre") VALUES (3, 'Sains');
INSERT INTO "public"."genre" ("id", "genre") VALUES (4, 'Sejarah');
INSERT INTO "public"."genre" ("id", "genre") VALUES (5, 'Teknologi');
INSERT INTO "public"."preorder" ("id", "transaction_id", "status") VALUES (1, 1, 'Done');
INSERT INTO "public"."product" ("id", "name", "stock", "price", "rating", "thumbnail", "description", "author") VALUES (1, 'Perahu Kertas', 12, 85000, 4.5, NULL, 'Kisah persahabatan dan mimpi dua remaja di tengah kehidupan kota.', 'Dewi Lestari');
INSERT INTO "public"."product" ("id", "name", "stock", "price", "rating", "thumbnail", "description", "author") VALUES (2, 'Bumi Manusia', 8, 120000, 4.8, NULL, 'Roman sejarah tentang perjalanan Minke di masa kolonial.', 'Pramoedya Ananta Toer');
INSERT INTO "public"."product" ("id", "name", "stock", "price", "rating", "thumbnail", "description", "author") VALUES (3, 'Sapiens', 5, 150000, 4.7, NULL, 'Sejarah singkat umat manusia dari zaman batu hingga era modern.', 'Yuval Noah Harari');
INSERT INTO "public"."product" ("id", "name", "stock", "price", "rating", "thumbnail", "description", "author") VALUES (4, 'Cosmos', 6, 135000, 4.6, NULL, 'Penjelajahan alam semesta dan tempat manusia di dalamnya.', 'Carl Sagan');
INSERT INTO "public"."product" ("id", "name", "stock", "price", "rating", "thumbnail", "description", "author") VALUES (5, 'Clean Code', 4, 175000, 4.9, NULL, 'Panduan menulis kode yang bersih, mudah dibaca, dan mudah dirawat.', 'Robert C. Martin');
INSERT INTO "public"."product" ("id", "name", "stock", "price", "rating", "thumbnail", "description", "author") VALUES (6, 'Laskar Pelangi', 10, 90000, 4.4, NULL, 'Perjuangan anak-anak Belitung mengejar pendidikan.', 'Andrea Hirata');
INSERT INTO "public"."product" ("id", "name", "stock", "price", "rating", "thumbnail", "description", "author") VALUES (7, 'The subtle art of not giving fuck', 9, 40000, 0, 'https://encrypted-tbn1.gstatic.com/images?q=tbn:ANd9GcQ4e_9RacPZGw5rTcwpJAO4rN6gHb5bfyDSjhx8q8BhLbqCe81s', NULL, 'Mark Manson');
ALTER TABLE "public"."users" ENABLE TRIGGER ALL;
ALTER TABLE "public"."role" ENABLE TRIGGER ALL;
ALTER TABLE "public"."product_has_genre" ENABLE TRIGGER ALL;
ALTER TABLE "public"."review" ENABLE TRIGGER ALL;
ALTER TABLE "public"."transaction" ENABLE TRIGGER ALL;
ALTER TABLE "public"."genre" ENABLE TRIGGER ALL;
ALTER TABLE "public"."preorder" ENABLE TRIGGER ALL;
ALTER TABLE "public"."product" ENABLE TRIGGER ALL;
ALTER TABLE "public"."cart" ENABLE TRIGGER ALL;
ALTER TABLE "public"."role" ADD CONSTRAINT "fk_role_users" FOREIGN KEY ("users_id") REFERENCES "public"."users" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION;
ALTER TABLE "public"."product_has_genre" ADD CONSTRAINT "fk_product_has_genre_genre1" FOREIGN KEY ("genre_id") REFERENCES "public"."genre" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION;
ALTER TABLE "public"."product_has_genre" ADD CONSTRAINT "fk_product_has_genre_product1" FOREIGN KEY ("product_id") REFERENCES "public"."product" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION;
ALTER TABLE "public"."review" ADD CONSTRAINT "fk_review_product1" FOREIGN KEY ("product_id") REFERENCES "public"."product" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION;
ALTER TABLE "public"."review" ADD CONSTRAINT "fk_review_users1" FOREIGN KEY ("users_id") REFERENCES "public"."users" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION;
ALTER TABLE "public"."transaction" ADD CONSTRAINT "fk_transaction_product1" FOREIGN KEY ("product_id") REFERENCES "public"."product" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION;
ALTER TABLE "public"."transaction" ADD CONSTRAINT "fk_transaction_users1" FOREIGN KEY ("seller") REFERENCES "public"."users" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION;
ALTER TABLE "public"."transaction" ADD CONSTRAINT "fk_transaction_users2" FOREIGN KEY ("buyer") REFERENCES "public"."users" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION;
ALTER TABLE "public"."preorder" ADD CONSTRAINT "fk_preorder_transaction1" FOREIGN KEY ("transaction_id") REFERENCES "public"."transaction" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION;
ALTER TABLE "public"."cart" ADD CONSTRAINT "fk_cart_product" FOREIGN KEY ("product_id") REFERENCES "public"."product" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION;
ALTER TABLE "public"."cart" ADD CONSTRAINT "fk_cart_users" FOREIGN KEY ("users_id") REFERENCES "public"."users" ("id") ON DELETE NO ACTION ON UPDATE NO ACTION;
