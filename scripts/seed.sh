#!/usr/bin/env bash
# seed.sh — Populate the Reddit Clone with demo communities, users, and posts.
# Usage: bash scripts/seed.sh
# Requires: running docker compose stack (docker compose up -d)

set -euo pipefail

POSTGRES_POSTS_PORT=5433
POSTGRES_AUTH_PORT=5436
PG_USER=postgres
PG_PASS=postgres

echo "==> Seeding auth_db (users)..."
PGPASSWORD=$PG_PASS psql -h localhost -p $POSTGRES_AUTH_PORT -U $PG_USER -d auth_db <<'SQL'
INSERT INTO users (id, email, username, password_hash, created_at, updated_at)
VALUES
  ('00000000-0000-0000-0000-000000000001', 'alice@example.com',   'alice',   '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', now(), now()),
  ('00000000-0000-0000-0000-000000000002', 'bob@example.com',     'bob',     '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', now(), now()),
  ('00000000-0000-0000-0000-000000000003', 'charlie@example.com', 'charlie', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', now(), now())
ON CONFLICT (email) DO NOTHING;
SQL

echo "==> Seeding posts_db (communities, members, posts)..."
PGPASSWORD=$PG_PASS psql -h localhost -p $POSTGRES_POSTS_PORT -U $PG_USER -d posts_db <<'SQL'
-- Communities
INSERT INTO communities (id, name, slug, description, creator_id, member_count, created_at, updated_at)
VALUES
  ('10000000-0000-0000-0000-000000000001', 'Technology',    'technology',    'News and discussion about technology, software, and the internet.',   '00000000-0000-0000-0000-000000000001', 3, now(), now()),
  ('10000000-0000-0000-0000-000000000002', 'Programming',   'programming',   'A community for programmers of all skill levels.',                    '00000000-0000-0000-0000-000000000002', 2, now(), now()),
  ('10000000-0000-0000-0000-000000000003', 'Design',        'design',        'Graphic design, UI/UX, typography, and visual arts.',                 '00000000-0000-0000-0000-000000000003', 2, now(), now()),
  ('10000000-0000-0000-0000-000000000004', 'Science',       'science',       'The latest in science, research, and discovery.',                     '00000000-0000-0000-0000-000000000001', 1, now(), now()),
  ('10000000-0000-0000-0000-000000000005', 'Ask Daily',     'askdaily',      'Ask questions, get answers. No question is too small.',               '00000000-0000-0000-0000-000000000002', 3, now(), now())
ON CONFLICT (slug) DO NOTHING;

-- Members
INSERT INTO community_members (community_id, user_id, joined_at)
VALUES
  ('10000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001', now()),
  ('10000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000002', now()),
  ('10000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000003', now()),
  ('10000000-0000-0000-0000-000000000002', '00000000-0000-0000-0000-000000000001', now()),
  ('10000000-0000-0000-0000-000000000002', '00000000-0000-0000-0000-000000000002', now()),
  ('10000000-0000-0000-0000-000000000003', '00000000-0000-0000-0000-000000000002', now()),
  ('10000000-0000-0000-0000-000000000003', '00000000-0000-0000-0000-000000000003', now()),
  ('10000000-0000-0000-0000-000000000005', '00000000-0000-0000-0000-000000000001', now()),
  ('10000000-0000-0000-0000-000000000005', '00000000-0000-0000-0000-000000000002', now()),
  ('10000000-0000-0000-0000-000000000005', '00000000-0000-0000-0000-000000000003', now())
ON CONFLICT DO NOTHING;

-- Posts (technology)
INSERT INTO posts (id, community_id, author_id, title, body, post_type, upvotes, score, hot_score, created_at, updated_at)
VALUES
  ('20000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000001',
   'The future of local-first software',
   'Local-first software gives users full ownership of their data while still enabling collaboration. Apps like Linear and Figma show this is possible at scale — your data lives on your device first, syncs second.',
   'text', 47, 47, 0.95, now() - interval '2 hours', now() - interval '2 hours'),

  ('20000000-0000-0000-0000-000000000002', '10000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000002',
   'Why Go is quietly winning backend development',
   'Five years ago Go was a niche systems language. Today it powers Kubernetes, Docker, and half of the cloud-native ecosystem. The simplicity tax pays off at scale.',
   'text', 83, 83, 0.98, now() - interval '5 hours', now() - interval '5 hours'),

  ('20000000-0000-0000-0000-000000000003', '10000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-000000000003',
   'I built a self-hosted alternative to Notion in a weekend',
   'Used PocketBase + a vanilla JS frontend. It''s not feature-complete but handles 90% of my daily notes. Sometimes boring tech is the right tech.',
   'text', 124, 124, 0.99, now() - interval '1 day', now() - interval '1 day'),

-- Posts (programming)
  ('20000000-0000-0000-0000-000000000004', '10000000-0000-0000-0000-000000000002', '00000000-0000-0000-0000-000000000001',
   'Ask me anything about writing compilers from scratch',
   'I''ve written three compilers — one in C, one in Rust, one in OCaml. Happy to answer questions about lexing, parsing, IR design, or anything else.',
   'text', 211, 211, 0.999, now() - interval '3 hours', now() - interval '3 hours'),

  ('20000000-0000-0000-0000-000000000005', '10000000-0000-0000-0000-000000000002', '00000000-0000-0000-0000-000000000002',
   'TIL: PostgreSQL EXPLAIN ANALYZE changed my life',
   'Spent 2 hours trying to optimize a slow query with indexes. Then I read the EXPLAIN ANALYZE output carefully and found I was joining in the wrong order. 10x speedup.',
   'text', 56, 56, 0.92, now() - interval '6 hours', now() - interval '6 hours'),

-- Posts (design)
  ('20000000-0000-0000-0000-000000000006', '10000000-0000-0000-0000-000000000003', '00000000-0000-0000-0000-000000000003',
   'Midcentury print design is making a comeback in digital UI',
   'Designers are rediscovering the editorial grid, generous whitespace, and serif type hierarchies of mid-century print. Feels like a backlash against the flat minimalism of the 2010s.',
   'text', 38, 38, 0.88, now() - interval '4 hours', now() - interval '4 hours'),

-- Posts (askdaily)
  ('20000000-0000-0000-0000-000000000007', '10000000-0000-0000-0000-000000000005', '00000000-0000-0000-0000-000000000001',
   'What''s the one book that changed how you think about software?',
   'For me it''s "A Philosophy of Software Design" by John Ousterhout. The concept of deep vs shallow modules rewired how I design APIs.',
   'text', 94, 94, 0.97, now() - interval '8 hours', now() - interval '8 hours'),

  ('20000000-0000-0000-0000-000000000008', '10000000-0000-0000-0000-000000000005', '00000000-0000-0000-0000-000000000002',
   'How do you handle burnout as a solo developer?',
   'Six months into building my SaaS and I''m running out of steam. Everything feels hard. Looking for strategies that actually worked for you.',
   'text', 67, 67, 0.94, now() - interval '12 hours', now() - interval '12 hours')
ON CONFLICT (id) DO NOTHING;

-- Upvotes for posts
INSERT INTO votes (user_id, post_id, direction, created_at, updated_at)
VALUES
  ('00000000-0000-0000-0000-000000000002', '20000000-0000-0000-0000-000000000001', 'up', now(), now()),
  ('00000000-0000-0000-0000-000000000003', '20000000-0000-0000-0000-000000000001', 'up', now(), now()),
  ('00000000-0000-0000-0000-000000000001', '20000000-0000-0000-0000-000000000002', 'up', now(), now()),
  ('00000000-0000-0000-0000-000000000003', '20000000-0000-0000-0000-000000000002', 'up', now(), now()),
  ('00000000-0000-0000-0000-000000000003', '20000000-0000-0000-0000-000000000007', 'up', now(), now())
ON CONFLICT DO NOTHING;
SQL

echo ""
echo "Seed complete!"
echo "Test users (password: password123):"
echo "  alice@example.com"
echo "  bob@example.com"
echo "  charlie@example.com"
echo ""
echo "Communities: /r/technology  /r/programming  /r/design  /r/science  /r/askdaily"
