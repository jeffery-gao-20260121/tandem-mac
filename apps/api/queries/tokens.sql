-- name: Holder :one
select t.id, t.organization, t.email, u.path
from tokens t
join members m on m.organization = t.organization and m.email = t.email
join organizations o on o.id = t.organization
left join units u on u.id = m.unit
where t.hash = $1 and t.revoked is null and m.status = 'active' and o.active;

-- name: TouchToken :exec
update tokens
set seen = now(), ip = sqlc.narg(ip), plugin = coalesce(sqlc.narg(plugin), plugin), client = coalesce(sqlc.narg(client), client)
where id = sqlc.arg(id);

-- name: CreateToken :one
insert into tokens (organization, email, hash, hint) values ($1, $2, $3, $4) returning id;

-- name: Tokens :many
select t.id, t.email, m.name, m.unit, u.path, t.hint, t.created, t.seen, t.ip, t.plugin, t.client, t.revoked, t.hash
from tokens t
join members m on m.organization = t.organization and m.email = t.email
left join units u on u.id = m.unit
where t.organization = sqlc.arg(organization)::uuid
    and (sqlc.narg(id)::uuid is null or t.id = sqlc.narg(id)::uuid)
    and (sqlc.narg(email)::text is null or t.email = sqlc.narg(email)::text)
    and (sqlc.arg(whole)::boolean or u.path <@ sqlc.arg(paths)::text[]::ltree[] or t.email = any(sqlc.arg(emails)::text[]))
order by t.revoked is not null, m.name, t.created desc;

-- name: RevokeToken :execrows
update tokens set revoked = now() where id = $1 and revoked is null;

-- name: RevokeTokens :many
update tokens set revoked = now()
where organization = $1 and email = $2 and revoked is null
returning hash;

-- name: PurgeTokens :execrows
delete from tokens where revoked < sqlc.arg(before)::timestamptz;

-- name: Reporting :many
select width_bucket(t.started, sqlc.arg(bounds)::timestamptz[])::integer as bin,
    count(distinct t.token) as tokens,
    count(distinct s.email) as users
from turns t
join sessions s on s.organization = t.organization and s.id = t.session
join members m on m.organization = s.organization and m.email = s.email
left join units u on u.id = m.unit
where t.organization = sqlc.arg(organization)::uuid and t.token is not null
    and t.started >= (sqlc.arg(bounds)::timestamptz[])[1]
    and t.started < (sqlc.arg(bounds)::timestamptz[])[cardinality(sqlc.arg(bounds)::timestamptz[])]
    and (sqlc.arg(whole)::boolean or u.path <@ sqlc.arg(paths)::text[]::ltree[] or s.email = any(sqlc.arg(emails)::text[]))
group by bin
order by bin;
