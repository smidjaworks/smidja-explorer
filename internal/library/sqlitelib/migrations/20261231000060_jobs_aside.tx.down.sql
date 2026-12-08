-- Undoes the failed jobs set aside: they are failed jobs again.
ALTER TABLE jobs DROP COLUMN aside;
