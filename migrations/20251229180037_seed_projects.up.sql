INSERT INTO projects (id, name, description, technical_frameworks)
VALUES
    (gen_random_uuid(), 'Project Alpha', 'First sample project', ARRAY['Gin', 'PGX']),
    (gen_random_uuid(), 'Project Beta', 'Second sample project', ARRAY['React', 'Node']),
    (gen_random_uuid(), 'Project Gamma', 'Third sample project', ARRAY['Go', 'Postgres']),
    (gen_random_uuid(), 'Project Delta', 'Fourth sample project', ARRAY['Docker', 'Kubernetes']),
    (gen_random_uuid(), 'Project Epsilon', 'Fifth sample project', ARRAY['GraphQL', 'SQL']);