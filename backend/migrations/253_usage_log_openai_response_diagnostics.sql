SET LOCAL lock_timeout = '5s';

ALTER TABLE usage_logs
    ADD COLUMN IF NOT EXISTS first_frame_ms INTEGER,
    ADD COLUMN IF NOT EXISTS first_answer_ms INTEGER,
    ADD COLUMN IF NOT EXISTS reasoning_tokens INTEGER;

COMMENT ON COLUMN usage_logs.first_frame_ms IS
    'Milliseconds to the first observed OpenAI stream frame for this attempt/turn; independent of first_token_ms';
COMMENT ON COLUMN usage_logs.first_answer_ms IS
    'Milliseconds to the first non-reasoning OpenAI answer delta; NULL when unobserved or safety-buffered';
COMMENT ON COLUMN usage_logs.reasoning_tokens IS
    'Explicit OpenAI reasoning tokens included in output_tokens; NULL when unreported';
