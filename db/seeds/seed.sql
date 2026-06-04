INSERT INTO users (uuid, name, email, password_hash, status)
VALUES (
    '00000000-0000-0000-0000-000000000001',
    'Admin',
    'admin@example.com',
    '$2a$10$replace_this_hash_in_real_seed',
    'active'
)
ON DUPLICATE KEY UPDATE
    name = VALUES(name),
    status = VALUES(status),
    updated_at = CURRENT_TIMESTAMP(3);

