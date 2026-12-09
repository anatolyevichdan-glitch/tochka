ALTER TABLE appeals ADD COLUMN suggested_category text NOT NULL DEFAULT 'other';
ALTER TABLE appeals ADD COLUMN crisis_hint boolean NOT NULL DEFAULT false;
