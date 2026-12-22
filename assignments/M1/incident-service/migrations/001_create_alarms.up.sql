CREATE TABLE alarms (
    id TEXT PRIMARY KEY,
    network TEXT NOT NULL,
    severity TEXT NOT NULL,
    status TEXT NOT NULL
);