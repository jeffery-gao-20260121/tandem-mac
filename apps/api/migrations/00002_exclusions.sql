-- +goose Up
create table exclusions (
    id bigint generated always as identity primary key,
    organization uuid references organizations (id),
    selector jsonb not null,
    created timestamptz not null default now()
);
create index exclusions_organization_index on exclusions (organization);
