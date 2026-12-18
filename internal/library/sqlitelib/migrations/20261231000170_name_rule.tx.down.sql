-- Undoes the record of the name rule. The keys stay as they were made: a
-- build without the record folds case, so roll back only a library made
-- under that rule.
DROP TABLE name_rule;
