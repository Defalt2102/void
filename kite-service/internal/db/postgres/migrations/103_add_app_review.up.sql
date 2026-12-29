-- Whether the admins let an app run: pending, approved or blocked. Only approved
-- apps can be enabled. Apps from before this stay approved.
ALTER TABLE apps ADD COLUMN IF NOT EXISTS review_status TEXT NOT NULL DEFAULT 'approved'
    CHECK (review_status IN ('pending', 'approved', 'blocked'));
