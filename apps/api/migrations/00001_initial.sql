-- +goose Up
create extension if not exists ltree;

create type account as enum ('none', 'team', 'api');
create type status as enum ('active', 'inactive');
create type resolution as enum ('pending', 'done', 'rejected');
create type category as enum ('read', 'edit', 'shell', 'web', 'mcp', 'skill', 'agent', 'other');
create type level as enum ('system', 'organization', 'user');

create table organizations (
    id uuid primary key default gen_random_uuid(),
    name text not null,
    external_id text unique,
    active boolean not null default true
);

create table units (
    id bigint generated always as identity primary key,
    organization uuid not null references organizations (id),
    parent bigint,
    slug text not null check (slug ~ '^[a-z0-9-]{1,64}$'),
    name text not null,
    kind text not null default '',
    path ltree not null,
    unique (organization, id),
    unique nulls not distinct (organization, parent, slug),
    foreign key (organization, parent) references units (organization, id)
);
create index units_path_index on units using gist (path);

create table members (
    id uuid primary key default gen_random_uuid(),
    organization uuid not null references organizations (id),
    email text not null check (email = lower(email)),
    name text not null,
    unit bigint,
    manager uuid,
    timezone text not null,
    account account not null default 'none',
    status status not null default 'active',
    source text not null default 'manual',
    external_id text,
    attributes jsonb not null default '{}',
    unique (organization, id),
    unique (organization, email),
    unique (organization, external_id),
    foreign key (organization, unit) references units (organization, id),
    foreign key (organization, manager) references members (organization, id)
);
create index members_email_index on members (email);
create index members_unit_index on members (unit);
create index members_manager_index on members (organization, manager);

create table groups (
    id bigint generated always as identity primary key,
    organization uuid not null references organizations (id),
    slug text not null check (slug ~ '^[a-z0-9-]{1,64}$'),
    name text not null,
    source text not null default 'manual',
    external_id text,
    unique (organization, id),
    unique (organization, slug)
);

create table memberships (
    organization uuid not null,
    "group" bigint not null,
    member uuid not null,
    source text not null default 'manual',
    primary key ("group", member),
    foreign key (organization, "group") references groups (organization, id) on delete cascade,
    foreign key (organization, member) references members (organization, id)
);
create index memberships_member_index on memberships (organization, member);

create table projects (
    id bigint generated always as identity primary key,
    organization uuid not null references organizations (id),
    slug text not null check (slug ~ '^[a-z0-9-]{1,64}$'),
    name text not null,
    kind text not null default '',
    unit bigint,
    archived timestamptz,
    budget numeric(12, 2) check (budget >= 0),
    unique (organization, id),
    unique (organization, slug),
    foreign key (organization, unit) references units (organization, id) on delete set null (unit)
);

create table rules (
    id bigint generated always as identity primary key,
    organization uuid not null,
    project bigint not null,
    priority integer not null default 100,
    selector jsonb not null,
    foreign key (organization, project) references projects (organization, id)
);
create index rules_project_index on rules (organization, project);

create table roles (
    organization uuid not null references organizations (id),
    slug text not null check (slug ~ '^[a-z0-9-]{1,64}$'),
    name text not null,
    description text not null default '',
    base text,
    permissions text[] not null,
    primary key (organization, slug)
);

create table bindings (
    id bigint generated always as identity primary key,
    organization uuid not null references organizations (id),
    principal_type text not null,
    principal_id text not null,
    role text not null,
    scope_type text not null,
    scope_id bigint,
    source text not null default 'manual',
    unique nulls not distinct (organization, principal_type, principal_id, role, scope_type, scope_id, source)
);
create index bindings_scope_index on bindings (organization, scope_type, scope_id);

create table settings (
    organization uuid not null references organizations (id),
    node_type text not null,
    node_id bigint,
    key text not null,
    value jsonb not null,
    unique nulls not distinct (organization, node_type, node_id, key)
);

create table reattributions (
    organization uuid primary key references organizations (id),
    requested timestamptz not null default now()
);

create table keys (
    id uuid primary key default gen_random_uuid(),
    level level not null,
    organization uuid references organizations (id),
    member uuid,
    name text not null,
    hash bytea not null unique,
    hint text not null,
    permissions text[] not null,
    expires timestamptz,
    issuer uuid references keys (id) on delete set null,
    creator text,
    created timestamptz not null default now(),
    seen timestamptz,
    ip inet,
    revoked timestamptz,
    foreign key (organization, member) references members (organization, id),
    check ((level = 'system') = (organization is null)),
    check ((level = 'user') = (member is not null)),
    check (level = 'system' or expires is not null)
);
create index keys_organization_index on keys (organization, member);

create table links (
    hash bytea primary key,
    organization uuid not null,
    member uuid not null,
    key uuid not null references keys (id) on delete cascade,
    expires timestamptz not null,
    used timestamptz,
    foreign key (organization, member) references members (organization, id)
);

create table tokens (
    id uuid primary key default gen_random_uuid(),
    organization uuid not null,
    member uuid not null,
    hash bytea not null unique,
    hint text not null,
    created timestamptz not null default now(),
    seen timestamptz,
    ip inet,
    plugin text,
    client text,
    revoked timestamptz,
    foreign key (organization, member) references members (organization, id)
);
create index tokens_member_index on tokens (organization, member);

create table devices (
    hash bytea primary key,
    code bytea not null unique,
    client text not null,
    created timestamptz not null default now(),
    expires timestamptz not null,
    "interval" integer not null,
    polled timestamptz,
    approved boolean,
    organization uuid,
    member uuid,
    foreign key (organization, member) references members (organization, id)
);

create table sessions (
    organization uuid not null,
    id text not null,
    member uuid not null,
    labels jsonb not null default '{}',
    started timestamptz,
    ended timestamptz,
    content boolean not null default false,
    primary key (organization, id),
    foreign key (organization, member) references members (organization, id)
);
create index sessions_member_index on sessions (organization, member);

create table session_events (
    organization uuid not null references organizations (id),
    id text not null,
    primary key (organization, id)
);

create table turns (
    organization uuid not null,
    session text not null,
    number integer not null check (number >= 1),
    started timestamptz not null,
    interrupted boolean not null default false,
    subagents integer not null default 0,
    labels jsonb not null default '{}',
    project bigint,
    token uuid references tokens (id) on delete set null,
    primary key (organization, session, number),
    foreign key (organization, session) references sessions (organization, id) on delete cascade,
    foreign key (organization, project) references projects (organization, id)
);
create index turns_started_index on turns (organization, started);
create index turns_time_index on turns (started);
create index turns_project_index on turns (organization, project, started);

create table usage (
    organization uuid not null,
    session text not null,
    turn integer not null,
    model text not null,
    input bigint not null default 0,
    output bigint not null default 0,
    cache_read bigint not null default 0,
    cache_write_5m bigint not null default 0,
    cache_write_1h bigint not null default 0,
    cost numeric,
    primary key (organization, session, turn, model),
    foreign key (organization, session, turn) references turns (organization, session, number) on delete cascade
);
create index usage_unpriced_index on usage (model) where cost is null;

create table tools (
    organization uuid not null,
    session text not null,
    turn integer not null,
    number integer not null,
    category category not null,
    name text not null,
    target text,
    ok boolean not null,
    duration integer,
    primary key (organization, session, turn, number),
    foreign key (organization, session, turn) references turns (organization, session, number) on delete cascade
);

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

create function estimate(model text, day date, input bigint, output bigint, cache_read bigint, cache_write_5m bigint, cache_write_1h bigint)
returns numeric
language sql
stable
return (
    select round((p.input * estimate.input + p.output * estimate.output + p.cache_read * estimate.cache_read
        + p.cache_write_5m * estimate.cache_write_5m + p.cache_write_1h * estimate.cache_write_1h) / 1000000, 6)
    from prices p
    where p.model = estimate.model and p.effective <= estimate.day
    order by p.effective desc
    limit 1
);

create function attribute(organization uuid, labels jsonb, started timestamptz)
returns bigint
language sql
stable
return coalesce(
    (
        select p.id
        from projects p
        where p.organization = attribute.organization and p.slug = lower(attribute.labels ->> 'project')
            and (p.archived is null or attribute.started < p.archived)
    ),
    (
        select r.project
        from rules r
        join projects p on p.organization = r.organization and p.id = r.project
        where r.organization = attribute.organization and (p.archived is null or attribute.started < p.archived)
            and not exists (
                select 1
                from jsonb_each_text(r.selector) as s (key, pattern)
                where not coalesce((attribute.labels ->> s.key) ilike
                    replace(replace(replace(replace(s.pattern, '\', '\\'), '%', '\%'), '_', '\_'), '*', '%'), false)
            )
        order by r.priority, r.id
        limit 1
    )
);

create table shares (
    id uuid primary key default gen_random_uuid(),
    organization uuid not null,
    member uuid not null,
    manager uuid not null,
    week date not null,
    content text not null,
    created timestamptz not null default now(),
    read timestamptz,
    unique (organization, member, week),
    foreign key (organization, member) references members (organization, id),
    foreign key (organization, manager) references members (organization, id)
);
create index shares_manager_index on shares (organization, manager);

create table deletions (
    id uuid primary key default gen_random_uuid(),
    organization uuid not null,
    member uuid not null,
    status resolution not null default 'pending',
    requested timestamptz not null default now(),
    handled timestamptz,
    handler text,
    note text,
    foreign key (organization, member) references members (organization, id)
);
create index deletions_organization_index on deletions (organization, requested);
create unique index deletions_pending_index on deletions (organization, member) where status = 'pending';

create table silences (
    organization uuid not null,
    member uuid not null,
    detected timestamptz not null default now(),
    primary key (organization, member),
    foreign key (organization, member) references members (organization, id)
);

create table audits (
    id bigint generated always as identity primary key,
    at timestamptz not null default now(),
    organization uuid references organizations (id),
    actor text not null,
    action text not null,
    target_type text,
    target_id text,
    details jsonb
);
create index audits_organization_index on audits (organization, at);
