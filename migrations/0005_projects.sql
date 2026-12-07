CREATE TABLE radishforge.projects (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    workbench_issuer text NOT NULL CHECK (workbench_issuer <> ''),
    workbench_subject text NOT NULL CHECK (workbench_subject <> ''),
    name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100),
    UNIQUE (workbench_issuer, workbench_subject, name)
);

CREATE INDEX projects_by_owner ON radishforge.projects (workbench_issuer, workbench_subject, id);

CREATE TABLE radishforge.project_components (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id bigint NOT NULL REFERENCES radishforge.projects (id) ON DELETE CASCADE,
    name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100),
    instance_id text NOT NULL CHECK (instance_id <> ''),
    repository_id bigint NOT NULL CHECK (repository_id > 0),
    UNIQUE (project_id, name)
);

CREATE INDEX project_components_by_project ON radishforge.project_components (project_id, id);
