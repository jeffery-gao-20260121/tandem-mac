-- +goose Up
create type role as enum ('read', 'write', 'admin');
create type account as enum ('none', 'team', 'api');
create type resolution as enum ('pending', 'done', 'rejected');
create type category as enum ('read', 'edit', 'shell', 'web', 'mcp', 'skill', 'agent', 'other');

create table namespaces (
    path text primary key,
    name text not null
);

create table people (
    email text primary key,
    name text not null,
    namespace text not null references namespaces (path),
    manager text references people (email),
    timezone text not null default 'Asia/Shanghai',
    account account not null default 'none',
    active boolean not null default true
);
create index people_namespace_index on people (namespace text_pattern_ops);

create table grants (
    prefix text not null,
    principal text not null,
    role role not null,
    primary key (prefix, principal)
);

create table policies (
    prefix text not null,
    key text not null,
    value jsonb not null,
    primary key (prefix, key)
);

create table tokens (
    id uuid primary key default gen_random_uuid(),
    email text not null references people (email),
    hash bytea not null unique,
    hint text not null,
    created timestamptz not null default now(),
    seen timestamptz,
    ip inet,
    plugin text,
    client text,
    revoked timestamptz
);
create index tokens_email_index on tokens (email);

create table codes (
    hash bytea primary key,
    email text not null references people (email),
    expires timestamptz not null,
    used timestamptz
);

create table sessions (
    id text primary key,
    email text not null references people (email),
    project text,
    source text,
    started timestamptz,
    ended timestamptz,
    reason text,
    client text
);
create index sessions_email_started_index on sessions (email, started);

create table turns (
    id text primary key,
    session text not null references sessions (id) on delete cascade,
    seq integer not null,
    started timestamptz not null,
    ended timestamptz not null,
    prompt integer not null default 0,
    interrupted boolean not null default false,
    subagents integer not null default 0,
    token uuid references tokens (id)
);
create index turns_session_index on turns (session);
create index turns_started_index on turns (started);

create table usage (
    turn text not null references turns (id) on delete cascade,
    model text not null,
    input bigint not null default 0,
    output bigint not null default 0,
    cache_read bigint not null default 0,
    cache_write_5m bigint not null default 0,
    cache_write_1h bigint not null default 0,
    cost numeric(12, 6),
    primary key (turn, model)
);

create table tools (
    turn text not null references turns (id) on delete cascade,
    seq integer not null,
    category category not null,
    name text not null,
    target text,
    ok boolean not null,
    ms integer,
    primary key (turn, seq)
);
create index tools_target_index on tools (target) where target is not null;

create table prices (
    model text not null,
    effective date not null,
    input numeric(10, 4) not null,
    output numeric(10, 4) not null,
    cache_read numeric(10, 4) not null,
    cache_write_5m numeric(10, 4) not null,
    cache_write_1h numeric(10, 4) not null,
    primary key (model, effective)
);

create table shares (
    id uuid primary key default gen_random_uuid(),
    email text not null references people (email),
    manager text not null references people (email),
    week date not null,
    content text not null,
    created timestamptz not null default now(),
    read timestamptz
);

create table deletions (
    id uuid primary key default gen_random_uuid(),
    email text not null references people (email),
    status resolution not null default 'pending',
    requested timestamptz not null default now(),
    handled timestamptz,
    handler text,
    note text
);

create table audits (
    id bigserial primary key,
    at timestamptz not null default now(),
    actor text not null,
    action text not null,
    target text,
    detail jsonb
);
