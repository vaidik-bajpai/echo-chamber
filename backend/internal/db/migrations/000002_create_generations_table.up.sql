CREATE TABLE generations (
    id TEXT PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id TEXT NOT NULL,
    voice_id TEXT,
    text TEXT NOT NULL,
    voice_name TEXT NOT NULL,
    r2_object_key TEXT,
    temperature DOUBLE PRECISION NOT NULL, 
    top_p DOUBLE PRECISION NOT NULL,
    top_k INTEGER NOT NULL,
    repetition_penalty DOUBLE PRECISION NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (voice_id) REFERENCES voices(id) ON DELETE SET NULL
);

CREATE INDEX idx_generations_org_id ON generations(org_id);
CREATE INDEX idx_generations_voice_id ON generations(voice_id);
