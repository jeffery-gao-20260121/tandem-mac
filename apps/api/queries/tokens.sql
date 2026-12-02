-- name: Holder :one
select t.id, t.email, p.namespace
from tokens t
join people p on p.email = t.email
where t.hash = $1 and t.revoked is null and p.active;

-- name: Touch :exec
update tokens set seen = now(), ip = $2 where id = $1;
