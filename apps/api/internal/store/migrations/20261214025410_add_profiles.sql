-- +goose Up
-- create "profiles" table
CREATE TABLE "profiles" ("id" uuid NOT NULL, "nickname" character varying NOT NULL, "birth_value" character varying NULL, "birth_precision" character varying NOT NULL, "sex" character varying NULL, "history_status" character varying NOT NULL, "history_status_at" timestamptz NOT NULL, PRIMARY KEY ("id"));
-- create "dose_records" table
CREATE TABLE "dose_records" ("id" uuid NOT NULL, "product_id" character varying NULL, "free_product_name" character varying NULL, "date_value" character varying NULL, "date_precision" character varying NOT NULL, "place" character varying NULL, "lot" character varying NULL, "note" character varying NULL, "record_source" character varying NOT NULL DEFAULT 'self', "profile_id" uuid NOT NULL, PRIMARY KEY ("id"), CONSTRAINT "dose_records_profiles_doses" FOREIGN KEY ("profile_id") REFERENCES "profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE);
-- create index "doserecord_profile_id" to table: "dose_records"
CREATE INDEX "doserecord_profile_id" ON "dose_records" ("profile_id");
-- create "dose_record_diseases" table
CREATE TABLE "dose_record_diseases" ("id" uuid NOT NULL, "disease_id" character varying NOT NULL, "dose_number" bigint NULL, "dose_record_id" uuid NOT NULL, PRIMARY KEY ("id"), CONSTRAINT "dose_record_diseases_dose_records_diseases" FOREIGN KEY ("dose_record_id") REFERENCES "dose_records" ("id") ON UPDATE NO ACTION ON DELETE CASCADE);
-- create index "doserecorddisease_dose_record_id_disease_id" to table: "dose_record_diseases"
CREATE UNIQUE INDEX "doserecorddisease_dose_record_id_disease_id" ON "dose_record_diseases" ("dose_record_id", "disease_id");
-- create "profile_memberships" table
CREATE TABLE "profile_memberships" ("role" character varying NOT NULL DEFAULT 'owner', "is_self" boolean NOT NULL DEFAULT false, "notify_enabled" boolean NOT NULL DEFAULT true, "account_id" uuid NOT NULL, "profile_id" uuid NOT NULL, PRIMARY KEY ("account_id", "profile_id"), CONSTRAINT "profile_memberships_accounts_account" FOREIGN KEY ("account_id") REFERENCES "accounts" ("id") ON UPDATE NO ACTION ON DELETE CASCADE, CONSTRAINT "profile_memberships_profiles_profile" FOREIGN KEY ("profile_id") REFERENCES "profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE);
-- create index "profilemembership_account_id" to table: "profile_memberships"
CREATE UNIQUE INDEX "profilemembership_account_id" ON "profile_memberships" ("account_id") WHERE is_self;
-- create index "profilemembership_profile_id" to table: "profile_memberships"
CREATE INDEX "profilemembership_profile_id" ON "profile_memberships" ("profile_id");

-- +goose Down
-- reverse: create index "profilemembership_profile_id" to table: "profile_memberships"
DROP INDEX "profilemembership_profile_id";
-- reverse: create index "profilemembership_account_id" to table: "profile_memberships"
DROP INDEX "profilemembership_account_id";
-- reverse: create "profile_memberships" table
DROP TABLE "profile_memberships";
-- reverse: create index "doserecorddisease_dose_record_id_disease_id" to table: "dose_record_diseases"
DROP INDEX "doserecorddisease_dose_record_id_disease_id";
-- reverse: create "dose_record_diseases" table
DROP TABLE "dose_record_diseases";
-- reverse: create index "doserecord_profile_id" to table: "dose_records"
DROP INDEX "doserecord_profile_id";
-- reverse: create "dose_records" table
DROP TABLE "dose_records";
-- reverse: create "profiles" table
DROP TABLE "profiles";
