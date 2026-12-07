-- name: Holder :one
select t.id, t.organization, o.name as organization_name, o.external_id as organization_external_id,
    t.member, m.email, m.name, m.external_id, u.path
from tokens t
join members m on m.id = t.member
join organizations o on o.id = t.organization
left join units u on u.id = m.unit
where t.hash = $1 and t.revoked is null and m.status = 'active' and o.active;

-- name: TouchToken :exec
update tokens
set seen = now(), ip = sqlc.narg(ip), plugin = coalesce(sqlc.narg(plugin), plugin), client = coalesce(sqlc.narg(client), client)
where id = sqlc.arg(id);

-- name: CreateToken :one
insert into tokens (organization, member, hash, hint) values ($1, $2, $3, $4) returning id;

-- name: Tokens :many
select t.id, t.member, m.email, m.name, m.unit, u.path, t.hint, t.created, t.seen, t.ip, t.plugin, t.client, t.revoked, t.hash
from tokens t
join members m on m.id = t.member
left join units u on u.id = m.unit
where t.organization = sqlc.arg(organization)::uuid
    and (sqlc.narg(id)::uuid is null or t.id = sqlc.narg(id)::uuid)
    and (sqlc.narg(member)::uuid is null or t.member = sqlc.narg(member)::uuid)
    and (sqlc.arg(whole)::boolean or u.path <@ sqlc.arg(paths)::text[]::ltree[] or t.member = any(sqlc.arg(members)::uuid[]))
order by t.revoked is not null, m.name, t.created desc;

-- name: RevokeToken :execrows
update tokens set revoked = now() where id = $1 and revoked is null;

-- name: RevokeTokens :many
update tokens set revoked = now()
where organization = $1 and member = $2 and revoked is null
returning hash;

-- name: PurgeTokens :execrows
delete from tokens where revoked < sqlc.arg(before)::timestamptz;

-- name: Reporting :many
select width_bucket(t.started, sqlc.arg(bounds)::timestamptz[])::integer as bin,
    count(distinct t.token) as tokens,
    count(distinct s.member) as users
from turns t
join sessions s on s.organization = t.organization and s.id = t.session
join members m on m.id = s.member
left join units u on u.id = m.unit
where t.organization = sqlc.arg(organization)::uuid and t.token is not null
    and t.started >= (sqlc.arg(bounds)::timestamptz[])[1]
    and t.started < (sqlc.arg(bounds)::timestamptz[])[cardinality(sqlc.arg(bounds)::timestamptz[])]
    and (sqlc.arg(whole)::boolean or u.path <@ sqlc.arg(paths)::text[]::ltree[] or s.member = any(sqlc.arg(members)::uuid[]))
group by bin
order by bin;
