-- +goose Up
-- create "consent_records" table
CREATE TABLE "consent_records" ("id" uuid NOT NULL, "profile_id" uuid NULL, "kind" character varying NOT NULL, "text_version" character varying NOT NULL, "action" character varying NOT NULL, "at" timestamptz NOT NULL, "account_id" uuid NOT NULL, PRIMARY KEY ("id"), CONSTRAINT "consent_records_accounts_account" FOREIGN KEY ("account_id") REFERENCES "accounts" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION);
-- create index "consentrecord_account_id_kind_at" to table: "consent_records"
CREATE INDEX "consentrecord_account_id_kind_at" ON "consent_records" ("account_id", "kind", "at");
-- create "disclaimer_acceptances" table
CREATE TABLE "disclaimer_acceptances" ("id" uuid NOT NULL, "version" character varying NOT NULL, "at" timestamptz NOT NULL, "account_id" uuid NOT NULL, PRIMARY KEY ("id"), CONSTRAINT "disclaimer_acceptances_accounts_disclaimer_acceptances" FOREIGN KEY ("account_id") REFERENCES "accounts" ("id") ON UPDATE NO ACTION ON DELETE CASCADE);
-- create index "disclaimeracceptance_account_id" to table: "disclaimer_acceptances"
CREATE INDEX "disclaimeracceptance_account_id" ON "disclaimer_acceptances" ("account_id");

-- +goose Down
-- reverse: create index "disclaimeracceptance_account_id" to table: "disclaimer_acceptances"
DROP INDEX "disclaimeracceptance_account_id";
-- reverse: create "disclaimer_acceptances" table
DROP TABLE "disclaimer_acceptances";
-- reverse: create index "consentrecord_account_id_kind_at" to table: "consent_records"
DROP INDEX "consentrecord_account_id_kind_at";
-- reverse: create "consent_records" table
DROP TABLE "consent_records";
