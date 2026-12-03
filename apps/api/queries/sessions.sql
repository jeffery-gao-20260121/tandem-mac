-- name: SaveSession :execrows
insert into sessions (organization, id, email, labels, source, started)
values ($1, $2, $3, $4, $5, $6)
on conflict (organization, id) do update
set labels = case when sessions.labels = '{}'::jsonb then excluded.labels else sessions.labels end,
    source = coalesce(sessions.source, excluded.source),
    started = least(sessions.started, excluded.started)
where sessions.email = excluded.email;

-- name: CreateSessionEvent :execrows
insert into session_events (organization, id) values ($1, $2)
on conflict (organization, id) do nothing;

-- name: EndSession :exec
update sessions set ended = sqlc.arg(ended)::timestamptz, reason = sqlc.narg(reason)
where organization = sqlc.arg(organization) and id = sqlc.arg(id)
    and (ended is null or ended < sqlc.arg(ended)::timestamptz);

-- name: DeleteSessionEvents :execrows
delete from session_events e
using sessions s
where s.organization = $1 and s.email = $2
    and e.organization = s.organization and regexp_replace(e.id, ':(start|end):[0-9]+$', '') = s.id;

-- name: DeleteSessions :execrows
delete from sessions where organization = $1 and email = $2;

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
