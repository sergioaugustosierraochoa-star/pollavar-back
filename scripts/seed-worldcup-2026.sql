INSERT INTO tournaments (name, slug, sport, format_code, starts_at, ends_at)
VALUES (
    'FIFA World Cup 2026',
    'fifa-world-cup-2026',
    'football',
    'groups_plus_knockout_48_12x4_best8_thirds',
    '2026-06-11 00:00:00+00',
    '2026-07-19 23:59:59+00'
)
ON CONFLICT (slug) DO NOTHING;

WITH tournament AS (
    SELECT id FROM tournaments WHERE slug = 'fifa-world-cup-2026'
)
INSERT INTO stages (tournament_id, name, stage_type, sort_order, starts_at, ends_at)
SELECT id, 'Group Stage', 'group', 1, '2026-06-11 00:00:00+00', '2026-06-27 23:59:59+00'
FROM tournament
WHERE NOT EXISTS (
    SELECT 1 FROM stages s WHERE s.tournament_id = tournament.id AND s.name = 'Group Stage'
);

INSERT INTO teams (name, short_name, country_code)
VALUES
    ('Mexico', 'MEX', 'MEX'),
    ('South Africa', 'RSA', 'ZAF'),
    ('Korea Republic', 'KOR', 'KOR'),
    ('Czechia', 'CZE', 'CZE'),
    ('Canada', 'CAN', 'CAN'),
    ('Bosnia and Herzegovina', 'BIH', 'BIH'),
    ('Qatar', 'QAT', 'QAT'),
    ('Switzerland', 'SUI', 'CHE'),
    ('Brazil', 'BRA', 'BRA'),
    ('Morocco', 'MAR', 'MAR'),
    ('Haiti', 'HAI', 'HTI'),
    ('Scotland', 'SCO', 'SCO'),
    ('United States', 'USA', 'USA'),
    ('Paraguay', 'PAR', 'PRY'),
    ('Australia', 'AUS', 'AUS'),
    ('Turkiye', 'TUR', 'TUR'),
    ('Germany', 'GER', 'DEU'),
    ('Curacao', 'CUW', 'CUW'),
    ('Cote d''Ivoire', 'CIV', 'CIV'),
    ('Ecuador', 'ECU', 'ECU'),
    ('Netherlands', 'NED', 'NLD'),
    ('Japan', 'JPN', 'JPN'),
    ('Tunisia', 'TUN', 'TUN'),
    ('Sweden', 'SWE', 'SWE'),
    ('Belgium', 'BEL', 'BEL'),
    ('Egypt', 'EGY', 'EGY'),
    ('IR Iran', 'IRN', 'IRN'),
    ('New Zealand', 'NZL', 'NZL'),
    ('Spain', 'ESP', 'ESP'),
    ('Cabo Verde', 'CPV', 'CPV'),
    ('Saudi Arabia', 'KSA', 'SAU'),
    ('Uruguay', 'URU', 'URY'),
    ('France', 'FRA', 'FRA'),
    ('Senegal', 'SEN', 'SEN'),
    ('Norway', 'NOR', 'NOR'),
    ('Iraq', 'IRQ', 'IRQ'),
    ('Argentina', 'ARG', 'ARG'),
    ('Algeria', 'ALG', 'DZA'),
    ('Austria', 'AUT', 'AUT'),
    ('Jordan', 'JOR', 'JOR'),
    ('Portugal', 'POR', 'PRT'),
    ('Colombia', 'COL', 'COL'),
    ('Uzbekistan', 'UZB', 'UZB'),
    ('DR Congo', 'COD', 'COD'),
    ('England', 'ENG', 'ENG'),
    ('Croatia', 'CRO', 'HRV'),
    ('Ghana', 'GHA', 'GHA'),
    ('Panama', 'PAN', 'PAN')
ON CONFLICT (name) DO NOTHING;

WITH tournament AS (
    SELECT id FROM tournaments WHERE slug = 'fifa-world-cup-2026'
),
group_stage AS (
    SELECT s.id, s.tournament_id
    FROM stages s
    JOIN tournament t ON t.id = s.tournament_id
    WHERE s.name = 'Group Stage'
),
groups(name, sort_order) AS (
    VALUES
        ('A', 1), ('B', 2), ('C', 3), ('D', 4),
        ('E', 5), ('F', 6), ('G', 7), ('H', 8),
        ('I', 9), ('J', 10), ('K', 11), ('L', 12)
)
INSERT INTO tournament_groups (tournament_id, stage_id, name, sort_order)
SELECT group_stage.tournament_id, group_stage.id, groups.name, groups.sort_order
FROM group_stage
CROSS JOIN groups
ON CONFLICT (tournament_id, name) DO NOTHING;

WITH tournament AS (
    SELECT id FROM tournaments WHERE slug = 'fifa-world-cup-2026'
),
seed_teams(team_name) AS (
    VALUES
        ('Mexico'),
        ('South Africa'),
        ('Korea Republic'),
        ('Czechia'),
        ('Canada'),
        ('Bosnia and Herzegovina'),
        ('Qatar'),
        ('Switzerland'),
        ('Brazil'),
        ('Morocco'),
        ('Haiti'),
        ('Scotland'),
        ('United States'),
        ('Paraguay'),
        ('Australia'),
        ('Turkiye'),
        ('Germany'),
        ('Curacao'),
        ('Cote d''Ivoire'),
        ('Ecuador'),
        ('Netherlands'),
        ('Japan'),
        ('Tunisia'),
        ('Sweden'),
        ('Belgium'),
        ('Egypt'),
        ('IR Iran'),
        ('New Zealand'),
        ('Spain'),
        ('Cabo Verde'),
        ('Saudi Arabia'),
        ('Uruguay'),
        ('France'),
        ('Senegal'),
        ('Norway'),
        ('Iraq'),
        ('Argentina'),
        ('Algeria'),
        ('Austria'),
        ('Jordan'),
        ('Portugal'),
        ('Colombia'),
        ('Uzbekistan'),
        ('DR Congo'),
        ('England'),
        ('Croatia'),
        ('Ghana'),
        ('Panama')
)
INSERT INTO tournament_teams (tournament_id, team_id, seed_label)
SELECT tournament.id, teams.id, NULL
FROM tournament
JOIN seed_teams ON true
JOIN teams ON teams.name = seed_teams.team_name
ON CONFLICT (tournament_id, team_id) DO NOTHING;

WITH tournament AS (
    SELECT id FROM tournaments WHERE slug = 'fifa-world-cup-2026'
),
assignments(group_name, position_label, team_name) AS (
    VALUES
        ('A', 'A1', 'Mexico'),
        ('A', 'A2', 'South Africa'),
        ('A', 'A3', 'Korea Republic'),
        ('A', 'A4', 'Czechia'),
        ('B', 'B1', 'Canada'),
        ('B', 'B2', 'Bosnia and Herzegovina'),
        ('B', 'B3', 'Qatar'),
        ('B', 'B4', 'Switzerland'),
        ('C', 'C1', 'Brazil'),
        ('C', 'C2', 'Morocco'),
        ('C', 'C3', 'Haiti'),
        ('C', 'C4', 'Scotland'),
        ('D', 'D1', 'United States'),
        ('D', 'D2', 'Paraguay'),
        ('D', 'D3', 'Australia'),
        ('D', 'D4', 'Turkiye'),
        ('E', 'E1', 'Germany'),
        ('E', 'E2', 'Curacao'),
        ('E', 'E3', 'Cote d''Ivoire'),
        ('E', 'E4', 'Ecuador'),
        ('F', 'F1', 'Netherlands'),
        ('F', 'F2', 'Japan'),
        ('F', 'F3', 'Tunisia'),
        ('F', 'F4', 'Sweden'),
        ('G', 'G1', 'Belgium'),
        ('G', 'G2', 'Egypt'),
        ('G', 'G3', 'IR Iran'),
        ('G', 'G4', 'New Zealand'),
        ('H', 'H1', 'Spain'),
        ('H', 'H2', 'Cabo Verde'),
        ('H', 'H3', 'Saudi Arabia'),
        ('H', 'H4', 'Uruguay'),
        ('I', 'I1', 'France'),
        ('I', 'I2', 'Senegal'),
        ('I', 'I3', 'Norway'),
        ('I', 'I4', 'Iraq'),
        ('J', 'J1', 'Argentina'),
        ('J', 'J2', 'Algeria'),
        ('J', 'J3', 'Austria'),
        ('J', 'J4', 'Jordan'),
        ('K', 'K1', 'Portugal'),
        ('K', 'K2', 'Colombia'),
        ('K', 'K3', 'Uzbekistan'),
        ('K', 'K4', 'DR Congo'),
        ('L', 'L1', 'England'),
        ('L', 'L2', 'Croatia'),
        ('L', 'L3', 'Ghana'),
        ('L', 'L4', 'Panama')
)
INSERT INTO group_teams (group_id, team_id, position_label)
SELECT g.id, t.id, a.position_label
FROM assignments a
JOIN tournament_groups g ON g.name = a.group_name
JOIN tournament trn ON trn.id = g.tournament_id
JOIN teams t ON t.name = a.team_name
ON CONFLICT (group_id, team_id) DO NOTHING;
