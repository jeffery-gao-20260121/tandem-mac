-- name: CreateKey :one
insert into keys (level, organization, email, name, hash, hint, permissions, expires, parent, creator)
values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
returning id;

-- name: Caller :one
select k.id, k.level, k.organization, k.email, k.permissions, k.expires
from keys k
left join organizations o on o.id = k.organization
left join members m on m.organization = k.organization and m.email = k.email
where k.hash = $1 and k.revoked is null
    and (k.expires is null or k.expires > now())
    and (k.organization is null or o.active)
    and (k.email is null or m.status = 'active');

-- name: TouchKey :exec
update keys set seen = now(), ip = $2 where id = $1;

-- name: Key :one
select id, level, organization, email, hash, parent, permissions, revoked from keys where id = $1;

-- name: RevokeKey :exec
update keys set revoked = now() where id = $1 and revoked is null;

-- name: Keys :many
select id, level, organization, email, name, hint, permissions, expires, parent, creator, created, seen
from keys
where revoked is null
    and level::text = any(sqlc.arg(levels)::text[])
    and (sqlc.narg(organization)::uuid is null or organization = sqlc.narg(organization)::uuid)
    and (sqlc.narg(email)::text is null or email = sqlc.narg(email)::text)
    and (sqlc.narg(permission)::text is null or sqlc.narg(permission)::text = any(permissions))
order by created desc, id;

-- name: RevokePermissionKeys :many
update keys set revoked = now()
where organization = sqlc.arg(organization) and sqlc.arg(permission)::text = any(permissions) and revoked is null
returning hash;

-- name: PurgeKeys :execrows
delete from keys where revoked < sqlc.arg(before)::timestamptz or expires < sqlc.arg(before)::timestamptz;
