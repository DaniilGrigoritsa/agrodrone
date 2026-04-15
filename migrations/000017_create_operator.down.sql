BEGIN;

DELETE FROM auth_secrets
WHERE user_id = (SELECT id FROM users WHERE email = 'operator@gmail.com');

DELETE FROM users
WHERE email = 'operator@gmail.com';

COMMIT;
