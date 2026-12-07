create table if not exists endpoints(
    id uuid primary key default gen_random_uuid(),
    url text not null,
    enabled boolean not null
)