-- name: CreateAuthorization :exec
with expired as (
    delete from authorizations where expires < sqlc.arg(now)::timestamptz
)
insert into authorizations (hash, organization, member, client, redirect, challenge, expires)
values (sqlc.arg(hash), sqlc.arg(organization), sqlc.arg(member), sqlc.arg(client), sqlc.arg(redirect), sqlc.arg(challenge), sqlc.arg(expires));

-- name: Authorization :one
select a.client, a.redirect, a.challenge, a.expires, a.used, a.organization, a.member, m.email,
    (m.status = 'active' and o.active)::boolean as usable
from authorizations a
join members m on m.organization = a.organization and m.id = a.member
join organizations o on o.id = a.organization
where a.hash = $1
for update of a;

-- name: UseAuthorization :exec
update authorizations set used = sqlc.arg(used)::timestamptz where hash = sqlc.arg(hash);
