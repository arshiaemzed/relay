create table if not exists endpoint_subscriptions(
    endpoint_id uuid references endpoints (id),
    event text not null
);