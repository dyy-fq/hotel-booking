WITH RECURSIVE dates(d) AS (
    SELECT '2025-01-01'
    UNION ALL
    SELECT date(d, '+1 day')
    FROM dates
    WHERE d < date('2025-01-01', '+89 days')
),
room_ids AS (
    SELECT id FROM rooms
)
INSERT INTO availability (id, room_id, date, is_available, price)
SELECT
    lower(hex(randomblob(4)) || '-' || hex(randomblob(2)) || '-' || hex(randomblob(2)) || '-' || hex(randomblob(2)) || '-' || hex(randomblob(6))) AS id,
    r.id AS room_id,
    d.d AS date,
    1 AS is_available,
    NULL AS price
FROM room_ids r
CROSS JOIN dates d;
