INSERT INTO tournaments (
    name,
    slug,
    sport,
    format_code,
    starts_at,
    ends_at,
    theme_logo_url,
    theme_banner_url,
    theme_mascot_url,
    theme_primary_color,
    theme_secondary_color,
    theme_accent_color
)
VALUES (
    'FIFA World Cup 2026',
    'fifa-world-cup-2026',
    'football',
    'groups_plus_knockout_48_12x4_best8_thirds',
    '2026-06-11 00:00:00+00',
    '2026-07-19 23:59:59+00',
    '',
    '',
    '',
    '#007A3D',
    '#111827',
    '#C8A45D'
)
ON CONFLICT (slug) DO UPDATE SET
    theme_logo_url = EXCLUDED.theme_logo_url,
    theme_banner_url = EXCLUDED.theme_banner_url,
    theme_mascot_url = EXCLUDED.theme_mascot_url,
    theme_primary_color = EXCLUDED.theme_primary_color,
    theme_secondary_color = EXCLUDED.theme_secondary_color,
    theme_accent_color = EXCLUDED.theme_accent_color,
    updated_at = now();

WITH tournament AS (
    SELECT id FROM tournaments WHERE slug = 'fifa-world-cup-2026'
)
INSERT INTO stages (tournament_id, name, stage_type, sort_order, starts_at, ends_at)
SELECT id, 'Group Stage', 'group', 1, '2026-06-11 00:00:00+00', '2026-06-27 23:59:59+00'
FROM tournament
WHERE NOT EXISTS (
    SELECT 1 FROM stages s WHERE s.tournament_id = tournament.id AND s.name = 'Group Stage'
);

INSERT INTO teams (name, short_name, country_code, logo_url, primary_color, secondary_color, kind)
VALUES
    ('Mexico', 'MEX', 'MX', '', '#006847', '#CE1126', 'national_team'),
    ('South Africa', 'RSA', 'ZA', '', '#007A4D', '#FFB612', 'national_team'),
    ('Korea Republic', 'KOR', 'KR', '', '#CD2E3A', '#0047A0', 'national_team'),
    ('Czechia', 'CZE', 'CZ', '', '#D7141A', '#11457E', 'national_team'),
    ('Canada', 'CAN', 'CA', '', '#FF0000', '#FFFFFF', 'national_team'),
    ('Bosnia and Herzegovina', 'BIH', 'BA', '', '#002395', '#FECB00', 'national_team'),
    ('Qatar', 'QAT', 'QA', '', '#8A1538', '#FFFFFF', 'national_team'),
    ('Switzerland', 'SUI', 'CH', '', '#DA291C', '#FFFFFF', 'national_team'),
    ('Brazil', 'BRA', 'BR', '', '#009C3B', '#FFDF00', 'national_team'),
    ('Morocco', 'MAR', 'MA', '', '#C1272D', '#006233', 'national_team'),
    ('Haiti', 'HAI', 'HT', '', '#00209F', '#D21034', 'national_team'),
    ('Scotland', 'SCO', 'GB', 'https://flagcdn.com/gb-sct.svg', '#005EB8', '#FFFFFF', 'national_team'),
    ('United States', 'USA', 'US', '', '#3C3B6E', '#B22234', 'national_team'),
    ('Paraguay', 'PAR', 'PY', '', '#D52B1E', '#0038A8', 'national_team'),
    ('Australia', 'AUS', 'AU', '', '#00843D', '#FFCD00', 'national_team'),
    ('Turkiye', 'TUR', 'TR', '', '#E30A17', '#FFFFFF', 'national_team'),
    ('Germany', 'GER', 'DE', '', '#000000', '#DD0000', 'national_team'),
    ('Curacao', 'CUW', 'CW', '', '#002B7F', '#F9E814', 'national_team'),
    ('Cote d''Ivoire', 'CIV', 'CI', '', '#F77F00', '#009E60', 'national_team'),
    ('Ecuador', 'ECU', 'EC', '', '#FFD100', '#034EA2', 'national_team'),
    ('Netherlands', 'NED', 'NL', '', '#FF4F00', '#21468B', 'national_team'),
    ('Japan', 'JPN', 'JP', '', '#BC002D', '#FFFFFF', 'national_team'),
    ('Tunisia', 'TUN', 'TN', '', '#E70013', '#FFFFFF', 'national_team'),
    ('Sweden', 'SWE', 'SE', '', '#006AA7', '#FECC00', 'national_team'),
    ('Belgium', 'BEL', 'BE', '', '#000000', '#FAE042', 'national_team'),
    ('Egypt', 'EGY', 'EG', '', '#CE1126', '#000000', 'national_team'),
    ('IR Iran', 'IRN', 'IR', '', '#239F40', '#DA0000', 'national_team'),
    ('New Zealand', 'NZL', 'NZ', '', '#00247D', '#CC142B', 'national_team'),
    ('Spain', 'ESP', 'ES', '', '#AA151B', '#F1BF00', 'national_team'),
    ('Cabo Verde', 'CPV', 'CV', '', '#003893', '#CF2027', 'national_team'),
    ('Saudi Arabia', 'KSA', 'SA', '', '#006C35', '#FFFFFF', 'national_team'),
    ('Uruguay', 'URU', 'UY', '', '#0038A8', '#FFFFFF', 'national_team'),
    ('France', 'FRA', 'FR', '', '#0055A4', '#EF4135', 'national_team'),
    ('Senegal', 'SEN', 'SN', '', '#00853F', '#FDEF42', 'national_team'),
    ('Norway', 'NOR', 'NO', '', '#BA0C2F', '#00205B', 'national_team'),
    ('Iraq', 'IRQ', 'IQ', '', '#CE1126', '#007A3D', 'national_team'),
    ('Argentina', 'ARG', 'AR', '', '#74ACDF', '#F6B40E', 'national_team'),
    ('Algeria', 'ALG', 'DZ', '', '#006233', '#D21034', 'national_team'),
    ('Austria', 'AUT', 'AT', '', '#ED2939', '#FFFFFF', 'national_team'),
    ('Jordan', 'JOR', 'JO', '', '#007A3D', '#CE1126', 'national_team'),
    ('Portugal', 'POR', 'PT', '', '#006600', '#FF0000', 'national_team'),
    ('Colombia', 'COL', 'CO', '', '#FCD116', '#003893', 'national_team'),
    ('Uzbekistan', 'UZB', 'UZ', '', '#1EB53A', '#0099B5', 'national_team'),
    ('DR Congo', 'COD', 'CD', '', '#007FFF', '#F7D618', 'national_team'),
    ('England', 'ENG', 'GB', 'https://flagcdn.com/gb-eng.svg', '#FFFFFF', '#CE1124', 'national_team'),
    ('Croatia', 'CRO', 'HR', '', '#FF0000', '#171796', 'national_team'),
    ('Ghana', 'GHA', 'GH', '', '#CE1126', '#FCD116', 'national_team'),
    ('Panama', 'PAN', 'PA', '', '#005293', '#D21034', 'national_team')
ON CONFLICT (name) DO UPDATE SET
    short_name = EXCLUDED.short_name,
    country_code = EXCLUDED.country_code,
    logo_url = EXCLUDED.logo_url,
    primary_color = EXCLUDED.primary_color,
    secondary_color = EXCLUDED.secondary_color,
    kind = EXCLUDED.kind;

WITH aliases(team_name, alias) AS (
    VALUES
        ('Mexico', 'Mexico'), ('Mexico', 'México'),
        ('South Africa', 'Sudafrica'), ('South Africa', 'Sudáfrica'), ('South Africa', 'South Africa'),
        ('Korea Republic', 'Corea'), ('Korea Republic', 'Corea del Sur'), ('Korea Republic', 'Republica de Corea'), ('Korea Republic', 'República de Corea'), ('Korea Republic', 'South Korea'),
        ('Czechia', 'Chequia'), ('Czechia', 'Republica Checa'), ('Czechia', 'República Checa'), ('Czechia', 'Czech Republic'),
        ('Canada', 'Canada'), ('Canada', 'Canadá'),
        ('Bosnia and Herzegovina', 'Bosnia'), ('Bosnia and Herzegovina', 'Bosnia y Herzegovina'), ('Bosnia and Herzegovina', 'Bosnia-Herzegovina'),
        ('Qatar', 'Catar'), ('Qatar', 'Qatar'),
        ('Switzerland', 'Suiza'), ('Switzerland', 'Switzerland'),
        ('Brazil', 'Brasil'), ('Brazil', 'Brazil'),
        ('Morocco', 'Marruecos'), ('Morocco', 'Morocco'),
        ('Haiti', 'Haiti'), ('Haiti', 'Haití'),
        ('Scotland', 'Escocia'), ('Scotland', 'Scotland'),
        ('United States', 'Estados Unidos'), ('United States', 'EEUU'), ('United States', 'USA'), ('United States', 'United States'),
        ('Paraguay', 'Paraguay'),
        ('Australia', 'Australia'),
        ('Turkiye', 'Turquia'), ('Turkiye', 'Turquía'), ('Turkiye', 'Turkey'), ('Turkiye', 'Türkiye'),
        ('Germany', 'Alemania'), ('Germany', 'Germany'), ('Germany', 'Deutschland'),
        ('Curacao', 'Curazao'), ('Curacao', 'Curaçao'), ('Curacao', 'Curacao'),
        ('Cote d''Ivoire', 'Costa de Marfil'), ('Cote d''Ivoire', 'Côte d''Ivoire'), ('Cote d''Ivoire', 'Ivory Coast'),
        ('Ecuador', 'Ecuador'),
        ('Netherlands', 'Paises Bajos'), ('Netherlands', 'Países Bajos'), ('Netherlands', 'Holanda'), ('Netherlands', 'Netherlands'),
        ('Japan', 'Japon'), ('Japan', 'Japón'), ('Japan', 'Japan'),
        ('Tunisia', 'Tunez'), ('Tunisia', 'Túnez'), ('Tunisia', 'Tunisia'),
        ('Sweden', 'Suecia'), ('Sweden', 'Sweden'),
        ('Belgium', 'Belgica'), ('Belgium', 'Bélgica'), ('Belgium', 'Belgium'),
        ('Egypt', 'Egipto'), ('Egypt', 'Egypt'),
        ('IR Iran', 'Iran'), ('IR Iran', 'Irán'), ('IR Iran', 'IR Iran'),
        ('New Zealand', 'Nueva Zelanda'), ('New Zealand', 'New Zealand'),
        ('Spain', 'España'), ('Spain', 'Espana'), ('Spain', 'Spain'),
        ('Cabo Verde', 'Cabo Verde'), ('Cabo Verde', 'Cape Verde'),
        ('Saudi Arabia', 'Arabia Saudita'), ('Saudi Arabia', 'Saudi Arabia'),
        ('Uruguay', 'Uruguay'),
        ('France', 'Francia'), ('France', 'France'),
        ('Senegal', 'Senegal'), ('Senegal', 'Senégal'),
        ('Norway', 'Noruega'), ('Norway', 'Norway'),
        ('Iraq', 'Irak'), ('Iraq', 'Iraq'),
        ('Argentina', 'Argentina'),
        ('Algeria', 'Argelia'), ('Algeria', 'Algeria'),
        ('Austria', 'Austria'),
        ('Jordan', 'Jordania'), ('Jordan', 'Jordan'),
        ('Portugal', 'Portugal'),
        ('Colombia', 'Colombia'),
        ('Uzbekistan', 'Uzbekistan'), ('Uzbekistan', 'Uzbekistán'), ('Uzbekistan', 'Uzbequistan'), ('Uzbekistan', 'Uzbequistán'),
        ('DR Congo', 'RD Congo'), ('DR Congo', 'Republica Democratica del Congo'), ('DR Congo', 'República Democrática del Congo'), ('DR Congo', 'Congo DR'),
        ('England', 'Inglaterra'), ('England', 'England'),
        ('Croatia', 'Croacia'), ('Croatia', 'Croatia'),
        ('Ghana', 'Ghana'),
        ('Panama', 'Panama'), ('Panama', 'Panamá')
)
INSERT INTO team_aliases (team_id, alias)
SELECT teams.id, aliases.alias
FROM aliases
JOIN teams ON teams.name = aliases.team_name
ON CONFLICT (team_id, alias) DO NOTHING;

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
        ('F', 'F3', 'Sweden'),
        ('F', 'F4', 'Tunisia'),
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
        ('I', 'I3', 'Iraq'),
        ('I', 'I4', 'Norway'),
        ('J', 'J1', 'Argentina'),
        ('J', 'J2', 'Algeria'),
        ('J', 'J3', 'Austria'),
        ('J', 'J4', 'Jordan'),
        ('K', 'K1', 'Portugal'),
        ('K', 'K2', 'DR Congo'),
        ('K', 'K3', 'Uzbekistan'),
        ('K', 'K4', 'Colombia'),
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
ON CONFLICT (group_id, team_id) DO UPDATE
SET position_label = EXCLUDED.position_label;

WITH tournament AS (
    SELECT id FROM tournaments WHERE slug = 'fifa-world-cup-2026'
),
group_stage AS (
    SELECT s.id, s.tournament_id
    FROM stages s
    JOIN tournament t ON t.id = s.tournament_id
    WHERE s.name = 'Group Stage'
),
fixtures(match_number, group_name, home_short_name, away_short_name, starts_at, venue) AS (
    VALUES
        (1, 'A', 'MEX', 'RSA', '2026-06-11 19:00:00+00'::timestamptz, 'Mexico City Stadium'),
        (2, 'A', 'KOR', 'CZE', '2026-06-12 02:00:00+00'::timestamptz, 'Estadio Guadalajara'),
        (3, 'B', 'CAN', 'BIH', '2026-06-12 19:00:00+00'::timestamptz, 'Toronto Stadium'),
        (4, 'D', 'USA', 'PAR', '2026-06-13 01:00:00+00'::timestamptz, 'Los Angeles Stadium'),
        (5, 'C', 'HAI', 'SCO', '2026-06-14 01:00:00+00'::timestamptz, 'Boston Stadium'),
        (6, 'D', 'AUS', 'TUR', '2026-06-13 04:00:00+00'::timestamptz, 'BC Place Vancouver'),
        (7, 'C', 'BRA', 'MAR', '2026-06-13 22:00:00+00'::timestamptz, 'New York New Jersey Stadium'),
        (8, 'B', 'QAT', 'SUI', '2026-06-13 19:00:00+00'::timestamptz, 'San Francisco Bay Area Stadium'),
        (9, 'E', 'CIV', 'ECU', '2026-06-14 23:00:00+00'::timestamptz, 'Philadelphia Stadium'),
        (10, 'E', 'GER', 'CUW', '2026-06-14 17:00:00+00'::timestamptz, 'Houston Stadium'),
        (11, 'F', 'NED', 'JPN', '2026-06-14 20:00:00+00'::timestamptz, 'Dallas Stadium'),
        (12, 'F', 'SWE', 'TUN', '2026-06-15 02:00:00+00'::timestamptz, 'Estadio Monterrey'),
        (13, 'H', 'KSA', 'URU', '2026-06-15 22:00:00+00'::timestamptz, 'Miami Stadium'),
        (14, 'H', 'ESP', 'CPV', '2026-06-15 16:00:00+00'::timestamptz, 'Atlanta Stadium'),
        (15, 'G', 'IRN', 'NZL', '2026-06-16 01:00:00+00'::timestamptz, 'Los Angeles Stadium'),
        (16, 'G', 'BEL', 'EGY', '2026-06-15 19:00:00+00'::timestamptz, 'Seattle Stadium'),
        (17, 'I', 'FRA', 'SEN', '2026-06-16 19:00:00+00'::timestamptz, 'New York New Jersey Stadium'),
        (18, 'I', 'IRQ', 'NOR', '2026-06-16 22:00:00+00'::timestamptz, 'Boston Stadium'),
        (19, 'J', 'ARG', 'ALG', '2026-06-17 01:00:00+00'::timestamptz, 'Kansas City Stadium'),
        (20, 'J', 'AUT', 'JOR', '2026-06-16 04:00:00+00'::timestamptz, 'San Francisco Bay Area Stadium'),
        (21, 'L', 'GHA', 'PAN', '2026-06-17 23:00:00+00'::timestamptz, 'Toronto Stadium'),
        (22, 'L', 'ENG', 'CRO', '2026-06-17 20:00:00+00'::timestamptz, 'Dallas Stadium'),
        (23, 'K', 'POR', 'COD', '2026-06-17 19:00:00+00'::timestamptz, 'Houston Stadium'),
        (24, 'K', 'UZB', 'COL', '2026-06-18 02:00:00+00'::timestamptz, 'Mexico City Stadium'),
        (25, 'A', 'CZE', 'RSA', '2026-06-18 16:00:00+00'::timestamptz, 'Atlanta Stadium'),
        (26, 'B', 'SUI', 'BIH', '2026-06-18 19:00:00+00'::timestamptz, 'Los Angeles Stadium'),
        (27, 'B', 'CAN', 'QAT', '2026-06-18 22:00:00+00'::timestamptz, 'BC Place Vancouver'),
        (28, 'A', 'MEX', 'KOR', '2026-06-19 01:00:00+00'::timestamptz, 'Estadio Guadalajara'),
        (29, 'C', 'BRA', 'HAI', '2026-06-20 00:30:00+00'::timestamptz, 'Philadelphia Stadium'),
        (30, 'C', 'SCO', 'MAR', '2026-06-19 22:00:00+00'::timestamptz, 'Boston Stadium'),
        (31, 'D', 'TUR', 'PAR', '2026-06-20 03:00:00+00'::timestamptz, 'San Francisco Bay Area Stadium'),
        (32, 'D', 'USA', 'AUS', '2026-06-19 19:00:00+00'::timestamptz, 'Seattle Stadium'),
        (33, 'E', 'GER', 'CIV', '2026-06-20 20:00:00+00'::timestamptz, 'Toronto Stadium'),
        (34, 'E', 'ECU', 'CUW', '2026-06-21 00:00:00+00'::timestamptz, 'Kansas City Stadium'),
        (35, 'F', 'NED', 'SWE', '2026-06-20 17:00:00+00'::timestamptz, 'Houston Stadium'),
        (36, 'F', 'TUN', 'JPN', '2026-06-20 04:00:00+00'::timestamptz, 'Estadio Monterrey'),
        (37, 'H', 'URU', 'CPV', '2026-06-21 22:00:00+00'::timestamptz, 'Miami Stadium'),
        (38, 'H', 'ESP', 'KSA', '2026-06-21 16:00:00+00'::timestamptz, 'Atlanta Stadium'),
        (39, 'G', 'BEL', 'IRN', '2026-06-21 19:00:00+00'::timestamptz, 'Los Angeles Stadium'),
        (40, 'G', 'NZL', 'EGY', '2026-06-22 01:00:00+00'::timestamptz, 'BC Place Vancouver'),
        (41, 'I', 'NOR', 'SEN', '2026-06-23 00:00:00+00'::timestamptz, 'New York New Jersey Stadium'),
        (42, 'I', 'FRA', 'IRQ', '2026-06-22 21:00:00+00'::timestamptz, 'Philadelphia Stadium'),
        (43, 'J', 'ARG', 'AUT', '2026-06-22 17:00:00+00'::timestamptz, 'Dallas Stadium'),
        (44, 'J', 'JOR', 'ALG', '2026-06-23 03:00:00+00'::timestamptz, 'San Francisco Bay Area Stadium'),
        (45, 'L', 'ENG', 'GHA', '2026-06-23 20:00:00+00'::timestamptz, 'Boston Stadium'),
        (46, 'L', 'PAN', 'CRO', '2026-06-23 23:00:00+00'::timestamptz, 'Toronto Stadium'),
        (47, 'K', 'POR', 'UZB', '2026-06-23 17:00:00+00'::timestamptz, 'Houston Stadium'),
        (48, 'K', 'COL', 'COD', '2026-06-24 02:00:00+00'::timestamptz, 'Estadio Guadalajara'),
        (49, 'C', 'SCO', 'BRA', '2026-06-24 22:00:00+00'::timestamptz, 'Miami Stadium'),
        (50, 'C', 'MAR', 'HAI', '2026-06-24 22:00:00+00'::timestamptz, 'Atlanta Stadium'),
        (51, 'B', 'SUI', 'CAN', '2026-06-24 19:00:00+00'::timestamptz, 'BC Place Vancouver'),
        (52, 'B', 'BIH', 'QAT', '2026-06-24 19:00:00+00'::timestamptz, 'Seattle Stadium'),
        (53, 'A', 'CZE', 'MEX', '2026-06-25 01:00:00+00'::timestamptz, 'Mexico City Stadium'),
        (54, 'A', 'RSA', 'KOR', '2026-06-25 01:00:00+00'::timestamptz, 'Estadio Monterrey'),
        (55, 'E', 'CUW', 'CIV', '2026-06-25 20:00:00+00'::timestamptz, 'Philadelphia Stadium'),
        (56, 'E', 'ECU', 'GER', '2026-06-25 20:00:00+00'::timestamptz, 'New York New Jersey Stadium'),
        (57, 'F', 'JPN', 'SWE', '2026-06-25 23:00:00+00'::timestamptz, 'Dallas Stadium'),
        (58, 'F', 'TUN', 'NED', '2026-06-25 23:00:00+00'::timestamptz, 'Kansas City Stadium'),
        (59, 'D', 'TUR', 'USA', '2026-06-26 02:00:00+00'::timestamptz, 'Los Angeles Stadium'),
        (60, 'D', 'PAR', 'AUS', '2026-06-26 02:00:00+00'::timestamptz, 'San Francisco Bay Area Stadium'),
        (61, 'I', 'NOR', 'FRA', '2026-06-26 19:00:00+00'::timestamptz, 'Boston Stadium'),
        (62, 'I', 'SEN', 'IRQ', '2026-06-26 19:00:00+00'::timestamptz, 'Toronto Stadium'),
        (63, 'G', 'EGY', 'IRN', '2026-06-27 03:00:00+00'::timestamptz, 'Seattle Stadium'),
        (64, 'G', 'NZL', 'BEL', '2026-06-27 03:00:00+00'::timestamptz, 'BC Place Vancouver'),
        (65, 'H', 'CPV', 'KSA', '2026-06-27 00:00:00+00'::timestamptz, 'Houston Stadium'),
        (66, 'H', 'URU', 'ESP', '2026-06-27 00:00:00+00'::timestamptz, 'Estadio Guadalajara'),
        (67, 'L', 'PAN', 'ENG', '2026-06-27 21:00:00+00'::timestamptz, 'New York New Jersey Stadium'),
        (68, 'L', 'CRO', 'GHA', '2026-06-27 21:00:00+00'::timestamptz, 'Philadelphia Stadium'),
        (69, 'J', 'ALG', 'AUT', '2026-06-28 02:00:00+00'::timestamptz, 'Kansas City Stadium'),
        (70, 'J', 'JOR', 'ARG', '2026-06-28 02:00:00+00'::timestamptz, 'Dallas Stadium'),
        (71, 'K', 'COL', 'POR', '2026-06-27 23:30:00+00'::timestamptz, 'Miami Stadium'),
        (72, 'K', 'COD', 'UZB', '2026-06-27 23:30:00+00'::timestamptz, 'Atlanta Stadium')
)
INSERT INTO matches (
    tournament_id,
    stage_id,
    group_id,
    match_number,
    home_team_id,
    away_team_id,
    home_slot,
    away_slot,
    home_slot_type,
    home_slot_source_id,
    away_slot_type,
    away_slot_source_id,
    starts_at,
    venue,
    status
)
SELECT
    tournament.id,
    group_stage.id,
    g.id,
    f.match_number,
    home_team.id,
    away_team.id,
    f.home_short_name,
    f.away_short_name,
    'team',
    home_team.id,
    'team',
    away_team.id,
    f.starts_at,
    f.venue,
    'scheduled'
FROM fixtures f
JOIN tournament ON true
JOIN group_stage ON group_stage.tournament_id = tournament.id
JOIN tournament_groups g ON g.tournament_id = tournament.id AND g.name = f.group_name
JOIN tournament_teams home_tournament_team ON home_tournament_team.tournament_id = tournament.id
JOIN teams home_team ON home_team.id = home_tournament_team.team_id AND home_team.short_name = f.home_short_name
JOIN tournament_teams away_tournament_team ON away_tournament_team.tournament_id = tournament.id
JOIN teams away_team ON away_team.id = away_tournament_team.team_id AND away_team.short_name = f.away_short_name
ON CONFLICT (tournament_id, match_number) DO UPDATE
SET
    stage_id = EXCLUDED.stage_id,
    group_id = EXCLUDED.group_id,
    home_team_id = EXCLUDED.home_team_id,
    away_team_id = EXCLUDED.away_team_id,
    home_slot = EXCLUDED.home_slot,
    away_slot = EXCLUDED.away_slot,
    home_slot_type = EXCLUDED.home_slot_type,
    home_slot_source_id = EXCLUDED.home_slot_source_id,
    away_slot_type = EXCLUDED.away_slot_type,
    away_slot_source_id = EXCLUDED.away_slot_source_id,
    starts_at = EXCLUDED.starts_at,
    venue = EXCLUDED.venue;

WITH tournament AS (
    SELECT id FROM tournaments WHERE slug = 'fifa-world-cup-2026'
),
group_stage AS (
    SELECT s.id, s.tournament_id
    FROM stages s
    JOIN tournament t ON t.id = s.tournament_id
    WHERE s.name = 'Group Stage'
),
rules(rule_type, source_rank, qualifiers, priority, label) AS (
    VALUES
        ('top_n_per_group', NULL::int, 2, 1, 'Clasifican los dos primeros de cada grupo'),
        ('best_group_rank', 3, 8, 2, 'Clasifican los ocho mejores terceros')
)
INSERT INTO advancement_rules (
    tournament_id,
    from_stage_id,
    rule_type,
    source_rank,
    qualifiers,
    priority,
    label
)
SELECT
    group_stage.tournament_id,
    group_stage.id,
    rules.rule_type,
    rules.source_rank,
    rules.qualifiers,
    rules.priority,
    rules.label
FROM group_stage
CROSS JOIN rules
WHERE NOT EXISTS (
    SELECT 1
    FROM advancement_rules ar
    WHERE ar.tournament_id = group_stage.tournament_id
      AND ar.from_stage_id = group_stage.id
      AND ar.rule_type = rules.rule_type
      AND COALESCE(ar.source_rank, 0) = COALESCE(rules.source_rank, 0)
);

WITH tournament AS (
    SELECT id FROM tournaments WHERE slug = 'fifa-world-cup-2026'
)
INSERT INTO stages (tournament_id, name, stage_type, round_size, sort_order, starts_at, ends_at)
SELECT id, 'Round of 32', 'knockout', 32, 2, '2026-06-28 00:00:00+00', '2026-07-03 23:59:59+00'
FROM tournament
WHERE NOT EXISTS (
    SELECT 1 FROM stages s WHERE s.tournament_id = tournament.id AND s.name = 'Round of 32'
);

WITH tournament AS (
    SELECT id FROM tournaments WHERE slug = 'fifa-world-cup-2026'
),
round_of_32 AS (
    SELECT s.id, s.tournament_id
    FROM stages s
    JOIN tournament t ON t.id = s.tournament_id
    WHERE s.name = 'Round of 32'
),
groups AS (
    SELECT g.id, g.name
    FROM tournament_groups g
    JOIN tournament t ON t.id = g.tournament_id
),
best_thirds_rule AS (
    SELECT ar.id::text AS id
    FROM advancement_rules ar
    JOIN tournament t ON t.id = ar.tournament_id
    WHERE ar.rule_type = 'best_group_rank'
      AND ar.source_rank = 3
      AND ar.qualifiers = 8
    ORDER BY ar.priority, ar.created_at
    LIMIT 1
),
fixtures(match_number, home_slot, home_slot_type, home_group_name, home_rank, home_best_rank, away_slot, away_slot_type, away_group_name, away_rank, away_best_rank, starts_at, venue) AS (
    VALUES
        (73, '1A', 'group_position', 'A', 1, NULL::int, 'Best 3rd #1', 'best_group_rank', NULL, NULL::int, 1, '2026-06-28 16:00:00+00'::timestamptz, 'Los Angeles Stadium'),
        (74, '1B', 'group_position', 'B', 1, NULL::int, '2A', 'group_position', 'A', 2, NULL::int, '2026-06-28 19:00:00+00'::timestamptz, 'Boston Stadium'),
        (75, '1C', 'group_position', 'C', 1, NULL::int, 'Best 3rd #2', 'best_group_rank', NULL, NULL::int, 2, '2026-06-28 22:00:00+00'::timestamptz, 'Mexico City Stadium'),
        (76, '1D', 'group_position', 'D', 1, NULL::int, '2B', 'group_position', 'B', 2, NULL::int, '2026-06-29 01:00:00+00'::timestamptz, 'Dallas Stadium'),
        (77, '1E', 'group_position', 'E', 1, NULL::int, 'Best 3rd #3', 'best_group_rank', NULL, NULL::int, 3, '2026-06-29 16:00:00+00'::timestamptz, 'Atlanta Stadium'),
        (78, '1F', 'group_position', 'F', 1, NULL::int, '2C', 'group_position', 'C', 2, NULL::int, '2026-06-29 19:00:00+00'::timestamptz, 'Houston Stadium'),
        (79, '1G', 'group_position', 'G', 1, NULL::int, 'Best 3rd #4', 'best_group_rank', NULL, NULL::int, 4, '2026-06-29 22:00:00+00'::timestamptz, 'New York New Jersey Stadium'),
        (80, '1H', 'group_position', 'H', 1, NULL::int, '2D', 'group_position', 'D', 2, NULL::int, '2026-06-30 01:00:00+00'::timestamptz, 'Miami Stadium'),
        (81, '1I', 'group_position', 'I', 1, NULL::int, 'Best 3rd #5', 'best_group_rank', NULL, NULL::int, 5, '2026-06-30 16:00:00+00'::timestamptz, 'Philadelphia Stadium'),
        (82, '1J', 'group_position', 'J', 1, NULL::int, '2E', 'group_position', 'E', 2, NULL::int, '2026-06-30 19:00:00+00'::timestamptz, 'Toronto Stadium'),
        (83, '1K', 'group_position', 'K', 1, NULL::int, 'Best 3rd #6', 'best_group_rank', NULL, NULL::int, 6, '2026-06-30 22:00:00+00'::timestamptz, 'Seattle Stadium'),
        (84, '1L', 'group_position', 'L', 1, NULL::int, '2F', 'group_position', 'F', 2, NULL::int, '2026-07-01 01:00:00+00'::timestamptz, 'San Francisco Bay Area Stadium'),
        (85, '2G', 'group_position', 'G', 2, NULL::int, 'Best 3rd #7', 'best_group_rank', NULL, NULL::int, 7, '2026-07-01 16:00:00+00'::timestamptz, 'Kansas City Stadium'),
        (86, '2H', 'group_position', 'H', 2, NULL::int, '2I', 'group_position', 'I', 2, NULL::int, '2026-07-01 19:00:00+00'::timestamptz, 'BC Place Vancouver'),
        (87, '2J', 'group_position', 'J', 2, NULL::int, 'Best 3rd #8', 'best_group_rank', NULL, NULL::int, 8, '2026-07-01 22:00:00+00'::timestamptz, 'Estadio Guadalajara'),
        (88, '2K', 'group_position', 'K', 2, NULL::int, '2L', 'group_position', 'L', 2, NULL::int, '2026-07-02 01:00:00+00'::timestamptz, 'Estadio Monterrey')
)
INSERT INTO matches (
    tournament_id,
    stage_id,
    match_number,
    home_slot,
    away_slot,
    home_slot_type,
    home_slot_source_id,
    home_slot_rank,
    away_slot_type,
    away_slot_source_id,
    away_slot_rank,
    starts_at,
    venue,
    status
)
SELECT
    tournament.id,
    round_of_32.id,
    f.match_number,
    f.home_slot,
    f.away_slot,
    f.home_slot_type,
    CASE
        WHEN f.home_slot_type = 'group_position' THEN home_group.id::text
        WHEN f.home_slot_type = 'best_group_rank' THEN best_thirds_rule.id
        ELSE NULL
    END,
    COALESCE(f.home_rank, f.home_best_rank),
    f.away_slot_type,
    CASE
        WHEN f.away_slot_type = 'group_position' THEN away_group.id::text
        WHEN f.away_slot_type = 'best_group_rank' THEN best_thirds_rule.id
        ELSE NULL
    END,
    COALESCE(f.away_rank, f.away_best_rank),
    f.starts_at,
    f.venue,
    'scheduled'
FROM fixtures f
JOIN tournament ON true
JOIN round_of_32 ON round_of_32.tournament_id = tournament.id
CROSS JOIN best_thirds_rule
LEFT JOIN groups home_group ON home_group.name = f.home_group_name
LEFT JOIN groups away_group ON away_group.name = f.away_group_name
ON CONFLICT (tournament_id, match_number) DO UPDATE
SET
    stage_id = EXCLUDED.stage_id,
    group_id = NULL,
    home_team_id = NULL,
    away_team_id = NULL,
    home_slot = EXCLUDED.home_slot,
    away_slot = EXCLUDED.away_slot,
    home_slot_type = EXCLUDED.home_slot_type,
    home_slot_source_id = EXCLUDED.home_slot_source_id,
    home_slot_rank = EXCLUDED.home_slot_rank,
    away_slot_type = EXCLUDED.away_slot_type,
    away_slot_source_id = EXCLUDED.away_slot_source_id,
    away_slot_rank = EXCLUDED.away_slot_rank,
    starts_at = EXCLUDED.starts_at,
    venue = EXCLUDED.venue,
    status = EXCLUDED.status;
