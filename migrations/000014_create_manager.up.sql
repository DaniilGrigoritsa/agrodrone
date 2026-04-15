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
    'manager@gmail.com',
    '+79999999999',
    'MANAGER',
    'Manager',
    'Manager',
    '',
    TRUE
WHERE NOT EXISTS (
    SELECT 1 FROM users WHERE email = 'manager@gmail.com' OR phone = '+79999999999'
);

INSERT INTO auth_secrets (
    user_id,
    password_hash
)
SELECT id, '$2a$10$yRR2bhUVwbzk8EPlG/aFnuSV0DQ4rQKfrG37LQnGOe38MHLwE8oty'
FROM users u
WHERE u.email = 'manager@gmail.com'
AND NOT EXISTS (
    SELECT 1 FROM auth_secrets a WHERE a.user_id = u.id
);

COMMIT;
