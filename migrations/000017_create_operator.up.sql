BEGIN;

INSERT INTO users (
    email,
    phone,
    user_role,
    first_name,
    last_name,
    surname,
    email_verified
)
SELECT
    'operator@gmail.com',
    '+78999999999',
    'OPERATOR',
    'Operator',
    'Operator',
    '',
    TRUE
WHERE NOT EXISTS (
    SELECT 1 FROM users WHERE email = 'operator@gmail.com' OR phone = '+78999999999'
);

INSERT INTO auth_secrets (
    user_id,
    password_hash
)
SELECT id, '$2a$10$ZhGkIUsPFbugv7b5ppbCR.MMfJtnwxlYpnOkzfSAOqGTLHpCxMr.q'
FROM users u
WHERE u.email = 'operator@gmail.com'
AND NOT EXISTS (
    SELECT 1 FROM auth_secrets a WHERE a.user_id = u.id
);

COMMIT;
