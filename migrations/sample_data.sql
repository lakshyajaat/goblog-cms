-- Sample data for testing
-- Admin user (username: admin, password: admin123)
-- Password hash is bcrypt hash of "admin123" with cost 12
INSERT INTO users (username, email, password_hash, full_name, role) VALUES
    ('admin', 'admin@example.com', '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewY5GyYuP7OPyYHC', 'Admin User', 'admin'),
    ('editor', 'editor@example.com', '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewY5GyYuP7OPyYHC', 'Editor User', 'editor'),
    ('author', 'author@example.com', '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewY5GyYuP7OPyYHC', 'Author User', 'author');

-- Sample categories
INSERT INTO categories (name, slug, description) VALUES
    ('Technology', 'technology', 'Posts about technology and programming'),
    ('Lifestyle', 'lifestyle', 'Posts about lifestyle and wellness'),
    ('Travel', 'travel', 'Travel stories and guides'),
    ('Food', 'food', 'Recipes and food reviews');

-- Sample tags
INSERT INTO tags (name, slug) VALUES
    ('Go', 'go'),
    ('PostgreSQL', 'postgresql'),
    ('Performance', 'performance'),
    ('Tutorial', 'tutorial'),
    ('Tips', 'tips');

-- Sample posts
INSERT INTO posts (title, slug, content, excerpt, status, author_id, category_id, published_at) 
SELECT 
    'Getting Started with Go',
    'getting-started-with-go',
    '<h2>Introduction to Go</h2><p>Go is a statically typed, compiled programming language designed at Google. It is syntactically similar to C, but with memory safety, garbage collection, structural typing, and CSP-style concurrency.</p><h2>Why Choose Go?</h2><p>Go offers excellent performance, simplicity, and built-in concurrency support. It''s perfect for building web servers, APIs, and microservices.</p>',
    'Learn the basics of Go programming language and why it''s perfect for building high-performance web applications.',
    'published',
    u.id,
    c.id,
    NOW() - INTERVAL '7 days'
FROM users u, categories c
WHERE u.username = 'admin' AND c.slug = 'technology'
LIMIT 1;

INSERT INTO posts (title, slug, content, excerpt, status, author_id, category_id, published_at)
SELECT 
    'Building High-Performance APIs',
    'building-high-performance-apis',
    '<h2>Performance Matters</h2><p>When building APIs, performance is crucial. Here are some tips to optimize your API endpoints.</p><h2>Use Connection Pooling</h2><p>Database connection pooling can significantly improve your API performance by reusing existing connections.</p>',
    'Best practices for building fast and scalable APIs with Go and PostgreSQL.',
    'published',
    u.id,
    c.id,
    NOW() - INTERVAL '5 days'
FROM users u, categories c
WHERE u.username = 'admin' AND c.slug = 'technology'
LIMIT 1;

INSERT INTO posts (title, slug, content, excerpt, status, author_id, category_id, published_at)
SELECT 
    'Healthy Living Tips',
    'healthy-living-tips',
    '<h2>Start Your Day Right</h2><p>A healthy morning routine sets the tone for the entire day. Here are some tips to help you start your day on the right foot.</p>',
    'Simple tips to improve your daily routine and live a healthier life.',
    'published',
    u.id,
    c.id,
    NOW() - INTERVAL '3 days'
FROM users u, categories c
WHERE u.username = 'editor' AND c.slug = 'lifestyle'
LIMIT 1;

INSERT INTO posts (title, slug, content, excerpt, status, author_id, category_id, published_at)
SELECT 
    'Exploring Tokyo',
    'exploring-tokyo',
    '<h2>The City That Never Sleeps</h2><p>Tokyo is a vibrant metropolis that blends traditional culture with modern innovation. Here''s our guide to exploring this amazing city.</p>',
    'A comprehensive guide to exploring Tokyo, Japan''s bustling capital city.',
    'published',
    u.id,
    c.id,
    NOW() - INTERVAL '1 day'
FROM users u, categories c
WHERE u.username = 'author' AND c.slug = 'travel'
LIMIT 1;

INSERT INTO posts (title, slug, content, excerpt, status, author_id, category_id)
SELECT 
    'Draft Post Example',
    'draft-post-example',
    '<h2>This is a Draft</h2><p>This post is not yet published and should not appear on the public site.</p>',
    'An example of a draft post.',
    'draft',
    u.id,
    c.id
FROM users u, categories c
WHERE u.username = 'author' AND c.slug = 'technology'
LIMIT 1;

-- Link tags to posts
INSERT INTO post_tags (post_id, tag_id)
SELECT p.id, t.id
FROM posts p, tags t
WHERE p.slug = 'getting-started-with-go' AND t.slug IN ('go', 'tutorial');

INSERT INTO post_tags (post_id, tag_id)
SELECT p.id, t.id
FROM posts p, tags t
WHERE p.slug = 'building-high-performance-apis' AND t.slug IN ('go', 'postgresql', 'performance');

-- Sample page
INSERT INTO pages (title, slug, content, status, author_id, template)
SELECT 
    'About Us',
    'about',
    '<h1>About Us</h1><p>Welcome to our blog! We write about technology, lifestyle, travel, and more.</p><p>Our mission is to share knowledge and inspire our readers.</p>',
    'published',
    u.id,
    'default'
FROM users u
WHERE u.username = 'admin'
LIMIT 1;
