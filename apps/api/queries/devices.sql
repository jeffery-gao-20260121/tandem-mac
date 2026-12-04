-- name: CreateDevice :exec
insert into devices (hash, code, client, expires, "interval") values ($1, $2, $3, $4, $5);

-- name: Device :one
select d.expires, d."interval", d.polled, d.approved, d.organization, d.member, m.email, u.path, coalesce(m.status = 'active' and o.active, false)::boolean as usable
from devices d
left join members m on m.id = d.member
left join organizations o on o.id = d.organization
left join units u on u.id = m.unit
where d.hash = $1
for update of d;

-- name: PollDevice :exec
update devices set polled = $2, "interval" = $3 where hash = $1;

-- name: DeleteDevice :exec
delete from devices where hash = $1;

-- name: PendingDevice :one
select client, created, expires from devices where code = $1 and approved is null and expires > sqlc.arg(now)::timestamptz;

-- name: DecideDevice :execrows
update devices set approved = $2, organization = $3, member = $4
where code = $1 and approved is null and expires > sqlc.arg(now)::timestamptz;

-- name: PurgeDevices :execrows
delete from devices where expires < sqlc.arg(before)::timestamptz;
