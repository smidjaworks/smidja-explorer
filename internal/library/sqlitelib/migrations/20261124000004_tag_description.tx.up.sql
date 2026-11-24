-- What an image with the tag shows, in the owner's words (ADR 0036). Nothing reads it until phase 4.
ALTER TABLE tags ADD COLUMN description TEXT NOT NULL DEFAULT '';
