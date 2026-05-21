DROP TABLE IF EXISTS engage.tasks;
DROP TABLE IF EXISTS engage.deal_stage_history;
DROP TABLE IF EXISTS engage.deal_contacts;
DROP TABLE IF EXISTS engage.deals;
DROP TABLE IF EXISTS engage.pipeline_stages;
DROP TABLE IF EXISTS engage.pipelines;
DROP TABLE IF EXISTS engage.contacts;
DROP TABLE IF EXISTS engage.companies;
DELETE FROM engage.schema_migrations WHERE version = '0001_crm_spine.up.sql';
