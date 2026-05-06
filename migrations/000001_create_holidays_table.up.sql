CREATE TABLE IF NOT EXISTS holidays (
    id         SERIAL PRIMARY KEY,
    day        VARCHAR(20)  NOT NULL,
    date       DATE         NOT NULL,
    occasion   VARCHAR(255) NOT NULL,
    year       INTEGER      NOT NULL DEFAULT 2026,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Belize Public & Bank Holidays 2026
-- Source: Government of Belize Press Release PR#218-25
INSERT INTO holidays (day, date, occasion, year) VALUES
    ('Thursday',  '2026-01-01', 'New Year''s Day',                      2026),
    ('Thursday',  '2026-01-15', 'George Price Day',                     2026),
    ('Monday',    '2026-03-09', 'National Heroes and Benefactor Day',   2026),
    ('Friday',    '2026-04-03', 'Good Friday',                          2026),
    ('Saturday',  '2026-04-04', 'Holy Saturday',                        2026),
    ('Monday',    '2026-04-06', 'Easter Monday',                        2026),
    ('Friday',    '2026-05-01', 'Labour Day',                           2026),
    ('Saturday',  '2026-08-01', 'Emancipation Day',                     2026),
    ('Thursday',  '2026-09-10', 'St. George''s Caye Day',               2026),
    ('Monday',    '2026-09-21', 'Independence Day',                     2026),
    ('Monday',    '2026-10-12', 'Indigenous People''s Resistance Day',  2026),
    ('Thursday',  '2026-11-19', 'Garifuna Settlement Day',              2026),
    ('Friday',    '2026-12-25', 'Christmas Day',                        2026),
    ('Saturday',  '2026-12-26', 'Boxing Day',                           2026);
