-- name: SaveShare :one
insert into shares (organization, member, manager, week, content)
values ($1, $2, $3, $4, $5)
on conflict (organization, member, week) do update
set manager = excluded.manager, content = excluded.content, created = now(), read = null
returning id;

-- name: Shares :many
select s.id, s.member, a.email, a.name, s.manager, m.name as manager_name, s.week, s.created, s.read
from shares s
join members a on a.id = s.member
join members m on m.id = s.manager
where s.organization = sqlc.arg(organization)::uuid
    and (sqlc.narg(id)::uuid is null or s.id = sqlc.narg(id)::uuid)
    and (sqlc.narg(member)::uuid is null or s.member = sqlc.narg(member)::uuid)
    and (sqlc.narg(manager)::uuid is null or s.manager = sqlc.narg(manager)::uuid)
order by s.week desc, s.created desc;

-- name: OpenShare :one
update shares set read = case when sqlc.arg(mark)::boolean then coalesce(read, now()) else read end
where organization = sqlc.arg(organization) and id = sqlc.arg(id) and manager = sqlc.arg(manager)
returning content;

-- name: WithdrawShare :execrows
delete from shares where organization = $1 and id = $2 and member = $3;

-- name: DeleteShares :execrows
delete from shares where organization = $1 and member = $2;

-- name: PurgeShares :execrows
delete from shares where created < sqlc.arg(before)::timestamptz;
