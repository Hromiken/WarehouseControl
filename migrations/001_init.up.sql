-- =========================
-- SCHEMA & EXTENSIONS
-- =========================
CREATE SCHEMA IF NOT EXISTS wb;
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- =========================
-- USERS
-- =========================
CREATE TABLE IF NOT EXISTS wb.users
(
    id            UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    username      TEXT UNIQUE NOT NULL,
    password_hash TEXT        NOT NULL,
    role          TEXT        NOT NULL CHECK (role IN ('admin', 'manager', 'viewer')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- =========================
-- ITEMS
-- =========================
CREATE TABLE IF NOT EXISTS wb.items
(
    id          UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    name        TEXT        NOT NULL,
    description TEXT,
    quantity    BIGINT      NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- =========================
-- ITEM HISTORY (NO FK!)
-- =========================
DROP TABLE IF EXISTS wb.item_history;

CREATE TABLE wb.item_history
(
    id         UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    item_id    UUID        NOT NULL, -- без FK
    action     TEXT        NOT NULL CHECK (action IN ('INSERT', 'UPDATE', 'DELETE')),
    old_value  JSONB,
    new_value  JSONB,
    user_id    UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- =========================
-- UPDATED_AT TRIGGER
-- =========================
CREATE OR REPLACE FUNCTION wb.trg_set_updated_at()
    RETURNS TRIGGER AS
$$
BEGIN
    NEW.updated_at := now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_items_updated_at ON wb.items;

CREATE TRIGGER trg_items_updated_at
    BEFORE UPDATE ON wb.items
    FOR EACH ROW
EXECUTE FUNCTION wb.trg_set_updated_at();

-- =========================
-- ITEM HISTORY TRIGGER
-- =========================
CREATE OR REPLACE FUNCTION wb.trg_log_item_history()
    RETURNS TRIGGER AS
$$
DECLARE
    v_user_id UUID;
BEGIN
    BEGIN
        v_user_id := current_setting('app.current_user_id', true)::UUID;
    EXCEPTION
        WHEN OTHERS THEN
            v_user_id := NULL;
    END;

    IF TG_OP = 'INSERT' THEN
        INSERT INTO wb.item_history(item_id, action, old_value, new_value, user_id)
        VALUES (NEW.id, 'INSERT', '{}'::jsonb, to_jsonb(NEW), v_user_id);
        RETURN NEW;

    ELSIF TG_OP = 'UPDATE' THEN
        INSERT INTO wb.item_history(item_id, action, old_value, new_value, user_id)
        VALUES (NEW.id, 'UPDATE', to_jsonb(OLD), to_jsonb(NEW), v_user_id);
        RETURN NEW;

    ELSIF TG_OP = 'DELETE' THEN
        INSERT INTO wb.item_history(item_id, action, old_value, new_value, user_id)
        VALUES (OLD.id, 'DELETE', to_jsonb(OLD), NULL, v_user_id);
        RETURN OLD;
    END IF;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_items_history ON wb.items;

CREATE TRIGGER trg_items_history
    AFTER INSERT OR UPDATE OR DELETE ON wb.items
    FOR EACH ROW
EXECUTE FUNCTION wb.trg_log_item_history();

-- =========================
-- INDEXES
-- =========================
CREATE INDEX IF NOT EXISTS idx_items_name
    ON wb.items (name);

CREATE INDEX IF NOT EXISTS idx_item_history_item_id
    ON wb.item_history (item_id);

CREATE INDEX IF NOT EXISTS idx_item_history_created_at
    ON wb.item_history (created_at);

-- =========================
-- DEV SEED USERS
-- =========================
INSERT INTO wb.users (username, password_hash, role)
VALUES
    ('admin', '$2a$10$XkE4GRQdCnGl3IsYMG46SOmoYxE/LUC4ndDlDXzdsq3yNoshYzlWm', 'admin'),
    ('manager', '$2a$10$XkE4GRQdCnGl3IsYMG46SOmoYxE/LUC4ndDlDXzdsq3yNoshYzlWm', 'manager'),
    ('viewer', '$2a$10$XkE4GRQdCnGl3IsYMG46SOmoYxE/LUC4ndDlDXzdsq3yNoshYzlWm', 'viewer')
ON CONFLICT (username) DO NOTHING;
