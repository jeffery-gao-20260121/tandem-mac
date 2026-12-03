-- name: SaveShare :one
insert into shares (organization, email, manager, week, content)
values ($1, $2, $3, $4, $5)
on conflict (organization, email, week) do update
set manager = excluded.manager, content = excluded.content, created = now(), read = null
returning id;

-- name: Shares :many
select s.id, s.email, a.name, s.manager, coalesce(m.name, s.manager)::text as manager_name, s.week, s.created, s.read
from shares s
join members a on a.organization = s.organization and a.email = s.email
left join members m on m.organization = s.organization and m.email = s.manager
where s.organization = sqlc.arg(organization)::uuid
    and (sqlc.narg(id)::uuid is null or s.id = sqlc.narg(id)::uuid)
    and (sqlc.narg(email)::text is null or s.email = sqlc.narg(email)::text)
    and (sqlc.narg(manager)::text is null or s.manager = sqlc.narg(manager)::text)
order by s.week desc, s.created desc;

-- name: OpenShare :one
update shares set read = case when sqlc.arg(mark)::boolean then coalesce(read, now()) else read end
where organization = sqlc.arg(organization) and id = sqlc.arg(id) and manager = sqlc.arg(manager)
returning content;

-- name: WithdrawShare :execrows
delete from shares where organization = $1 and id = $2 and email = $3;

-- name: DeleteShares :execrows
delete from shares where organization = $1 and email = $2;

-- name: PurgeShares :execrows
delete from shares where created < sqlc.arg(before)::timestamptz;
