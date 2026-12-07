-- +goose Up
create type effort as enum ('low', 'medium', 'high', 'xhigh', 'max');
alter table turns add column effort effort;
