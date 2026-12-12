-- Trade-in prices now come from the depreciation formula in internal/tradein (engine.go, catalogue.go):
-- no more stored "up to" prices. Requests keep the grade, the full breakdown and the formula version.
DROP TABLE tradein_prices;

ALTER TABLE tradein_requests DROP CONSTRAINT tradein_requests_condition_check;
ALTER TABLE tradein_requests ADD CONSTRAINT tradein_requests_condition_check
    CHECK (condition IN ('like_new','good','fair','cracked','A','B','C','D'));
ALTER TABLE tradein_requests ADD COLUMN quote jsonb;
ALTER TABLE tradein_requests ADD COLUMN pricing_version text;
ALTER TABLE tradein_requests ADD COLUMN needs_review boolean NOT NULL DEFAULT false;
