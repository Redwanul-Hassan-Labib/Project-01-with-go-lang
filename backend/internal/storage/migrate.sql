create table if not exists users(
id bigserial primary key,
email text unique not null,
password text not null,
created_at timestamptz default now()
);


create table if not exists sessions(
id bigserial primary key,
room_id text unique not null,
title text default 'Untitled',
data jsonb not null,
owner_id bigint references users(id) on delete set null,
created_at timestamptz default now(),
updated_at timestamptz default now()
);