create table if not exists deliveries (
    id uuid primary key default gen_random_uuid(),
    event_id uuid not null references events(id),
    endpoint_id uuid not null references endpoints(id),
    status text not null,
    created_at timestamptz default now()
);