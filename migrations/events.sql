create table if not exists events(
    id uuid primary key default gen_random_uuid(),
    type text not null,
    payload jsonb not null,
    created_at timestamptz default now()
);