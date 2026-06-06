-- Seed inicial para el primer superadministrador.
-- Usuario: superadmin
-- Contrasena temporal: Superadmin123!
-- Cambiar la contrasena inmediatamente despues del primer ingreso.

INSERT INTO users (
    name,
    username,
    email,
    password_hash,
    role,
    must_change_password
)
VALUES (
    'Super Admin',
    'superadmin',
    'superadmin@pollavar.local',
    'pbkdf2_sha256$210000$cG9sbGF2YXItc3VwZXItMQ$ZzsOS-z3hFHYiwF-f4TeDrsUArxsqoHGiaSZSFGS17Q',
    'superadmin',
    true
)
ON CONFLICT (username) DO UPDATE
SET
    role = 'superadmin',
    must_change_password = true,
    updated_at = now()
WHERE users.username = 'superadmin';
