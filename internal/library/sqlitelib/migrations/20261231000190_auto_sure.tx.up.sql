-- Whether a rule asks both ways to score of a trained rule (ADR 0085, board 263).
ALTER TABLE auto_rules ADD COLUMN sure INTEGER NOT NULL DEFAULT 0 CHECK (sure IN (0, 1));
