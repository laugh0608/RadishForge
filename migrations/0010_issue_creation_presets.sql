-- Existing plain Issue and comment receipts retain their original SHA-256.
ALTER TABLE radishforge.issue_write_requests
    ADD COLUMN preset_checks jsonb,
    ADD CONSTRAINT issue_creation_preset_checks CHECK (
        preset_checks IS NULL OR (
            target_issue_id = 0 AND jsonb_typeof(preset_checks) = 'object'
            AND preset_checks ? 'content'
            AND preset_checks ?| ARRAY['labels', 'assignees', 'milestone']
        )
    );
