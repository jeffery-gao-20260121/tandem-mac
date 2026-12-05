-- name: SaveSession :execrows
insert into sessions (organization, id, member, labels, started)
values ($1, $2, $3, $4, $5)
on conflict (organization, id) do update
set labels = case when sessions.labels = '{}'::jsonb then excluded.labels else sessions.labels end,
    started = least(sessions.started, excluded.started)
where sessions.member = excluded.member;

-- name: CreateSessionEvent :execrows
insert into session_events (organization, id) values ($1, $2)
on conflict (organization, id) do nothing;

-- name: EndSession :exec
update sessions set ended = sqlc.arg(ended)::timestamptz
where organization = sqlc.arg(organization) and id = sqlc.arg(id)
    and (ended is null or ended < sqlc.arg(ended)::timestamptz);

-- name: DeleteSessionEvents :execrows
delete from session_events e
using sessions s
where s.organization = sqlc.arg(organization) and s.member = sqlc.arg(member)
    and (sqlc.narg(session)::text is null or s.id = sqlc.narg(session)::text)
    and e.organization = s.organization and regexp_replace(e.id, ':(start|end):[0-9]+$', '') = s.id;

-- name: DeleteSessions :execrows
delete from sessions
where organization = sqlc.arg(organization) and member = sqlc.arg(member)
    and (sqlc.narg(session)::text is null or id = sqlc.narg(session)::text);

-- name: PurgeSessions :execrows
delete from sessions s
where coalesce(s.started, s.ended) < sqlc.arg(before)::timestamptz
    and not exists (select 1 from turns t where t.organization = s.organization and t.session = s.id);

-- name: PurgeSessionEvents :execrows
delete from session_events e
where not exists (
    select 1 from sessions s
    where s.organization = e.organization and s.id = regexp_replace(e.id, ':(start|end):[0-9]+$', '')
);

-- name: SessionLabels :many
select id, labels from sessions
where organization = sqlc.arg(organization)::uuid and member = sqlc.arg(member)::uuid and id = any(sqlc.arg(sessions)::text[]);
