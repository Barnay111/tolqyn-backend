-- Event poster/cover image and the "Кино" category.

ALTER TABLE events ADD COLUMN IF NOT EXISTS image_url VARCHAR(1000);

INSERT INTO categories (id, name, code, description, created_at)
VALUES ('b1b2c3d4-0002-4000-8000-000000000007', 'Кино', 'cinema', 'Фильмы и мультфильмы в кинотеатрах, кинопоказы', now())
ON CONFLICT DO NOTHING;
