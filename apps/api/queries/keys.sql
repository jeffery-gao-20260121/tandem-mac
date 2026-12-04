-- name: CreateKey :one
insert into keys (level, organization, member, name, hash, hint, permissions, expires, issuer, creator)
values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
returning id;

-- name: Caller :one
select k.id, k.name, k.level, k.organization, k.member, m.email, k.permissions, k.expires, coalesce(i.level::text, '')::text as issuer
from keys k
left join keys i on i.id = k.issuer
left join organizations o on o.id = k.organization
left join members m on m.id = k.member
where k.hash = $1 and k.revoked is null
    and (k.expires is null or k.expires > now())
    and (k.organization is null or o.active)
    and (k.member is null or m.status = 'active');

-- name: TouchKey :exec
update keys set seen = now(), ip = $2 where id = $1;

-- name: Key :one
select id, level, organization, member, hash, creator, revoked from keys where id = $1;

-- name: RevokeKey :exec
update keys set revoked = now() where id = $1 and revoked is null;

-- name: RevokeMemberKeys :many
update keys set revoked = now() where organization = $1 and member = $2 and revoked is null
returning hash;

-- name: Keys :many
select k.id, k.level, k.organization, k.member, m.email, k.name, k.hint, k.permissions, k.expires, k.issuer, i.name as issuer_name, k.creator, c.name as creator_name, k.created, k.seen
from keys k
left join members m on m.id = k.member
left join keys i on i.id = k.issuer
left join members c on 'user:' || c.id::text = k.creator
where k.revoked is null
    and k.level::text = any(sqlc.arg(levels)::text[])
    and (sqlc.narg(organization)::uuid is null or k.organization = sqlc.narg(organization)::uuid)
    and (sqlc.narg(member)::uuid is null or k.member = sqlc.narg(member)::uuid)
    and (sqlc.narg(permission)::text is null or sqlc.narg(permission)::text = any(k.permissions))
order by k.created desc, k.id;

-- name: RevokePermissionKeys :many
update keys set revoked = now()
where organization = sqlc.arg(organization) and sqlc.arg(permission)::text = any(permissions) and revoked is null
returning hash;

-- name: PurgeKeys :execrows
delete from keys
where revoked < sqlc.arg(before)::timestamptz or expires < sqlc.arg(before)::timestamptz
    or creator is null and (revoked is not null or expires < sqlc.arg(now)::timestamptz);
