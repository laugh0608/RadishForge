ALTER TABLE radishforge.identity_bindings
    ADD COLUMN binding_id uuid NOT NULL DEFAULT gen_random_uuid();
