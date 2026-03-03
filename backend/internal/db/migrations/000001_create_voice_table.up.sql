CREATE TYPE voice_variant AS ENUM ('SYSTEM', 'CUSTOM');
CREATE TYPE voice_category AS ENUM (
  'AUDIOBOOK', 'CONVERSATIONAL', 'CUSTOMER_SERVICE', 'GENERAL', 
  'NARRATIVE', 'CHARACTERS', 'MEDITATION', 'MOTIVATIONAL', 
  'PODCAST', 'ADVERTISING', 'VOICEOVER', 'CORPORATE'
);

CREATE TABLE voices (
    id TEXT PRIMARY KEY DEFAULT gen_random_uuid(),  -- cuid() equivalent
    org_id TEXT,
    name TEXT NOT NULL,
    description TEXT,
    category voice_category NOT NULL DEFAULT 'GENERAL',
    language TEXT NOT NULL DEFAULT 'en-US',
    variant voice_variant NOT NULL,
    r2_object_key TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_voices_variant ON voices(variant);
CREATE INDEX idx_voices_org_id ON voices(org_id);
