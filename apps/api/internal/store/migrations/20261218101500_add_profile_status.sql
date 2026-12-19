-- +goose Up
-- create "disease_declarations" table
CREATE TABLE "disease_declarations" ("id" uuid NOT NULL, "disease_id" text NOT NULL, "kind" character varying NOT NULL, "created_at" timestamptz NOT NULL, "until_date" date NULL, "profile_id" uuid NOT NULL, PRIMARY KEY ("id"), CONSTRAINT "disease_declarations_profiles_declarations" FOREIGN KEY ("profile_id") REFERENCES "profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE);
-- create index "diseasedeclaration_profile_id_disease_id" to table: "disease_declarations"
CREATE UNIQUE INDEX "diseasedeclaration_profile_id_disease_id" ON "disease_declarations" ("profile_id", "disease_id");
-- create "pregnancy_statuses" table
CREATE TABLE "pregnancy_statuses" ("profile_id" uuid NOT NULL, "status" character varying NOT NULL, "due_date" date NULL, "set_at" timestamptz NOT NULL, PRIMARY KEY ("profile_id"), CONSTRAINT "pregnancy_statuses_profiles_pregnancy" FOREIGN KEY ("profile_id") REFERENCES "profiles" ("id") ON UPDATE NO ACTION ON DELETE CASCADE);

-- +goose Down
-- reverse: create "pregnancy_statuses" table
DROP TABLE "pregnancy_statuses";
-- reverse: create index "diseasedeclaration_profile_id_disease_id" to table: "disease_declarations"
DROP INDEX "diseasedeclaration_profile_id_disease_id";
-- reverse: create "disease_declarations" table
DROP TABLE "disease_declarations";
