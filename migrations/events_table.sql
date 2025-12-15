
CREATE TABLE IF NOT EXISTS events
(
    id          varchar PRIMARY KEY,
    title       varchar(100),
    description varchar,
    start_time  timestamptz,
    end_time    timestamptz,
    created_at  timestamptz default now()
);

CREATE INDEX events_start_date_idx ON events (start_time);
