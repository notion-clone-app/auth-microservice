-- This performance-only index is not required for application correctness.
CREATE INDEX users_created_at_idx ON users(created_at);
