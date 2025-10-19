create table if not exists accounts
(
    id           bigserial   not null primary key,
    email        text        not null unique,
    display_name text,
    created_at   timestamptz not null default now(),
    is_admin     boolean     not null default false,
    is_moderator boolean     not null default false
)