-- name: RequestDeletion :execrows
insert into deletions (organization, member) values ($1, $2)
on conflict (organization, member) where status = 'pending' do nothing;

-- name: Deletions :many
select d.id, d.member, m.email, m.name, m.unit, u.path, d.status, d.requested, d.handled, d.handler, d.note
from deletions d
join members m on m.id = d.member
left join units u on u.id = m.unit
where d.organization = sqlc.arg(organization)::uuid
    and (sqlc.narg(id)::uuid is null or d.id = sqlc.narg(id)::uuid)
    and (sqlc.narg(member)::uuid is null or d.member = sqlc.narg(member)::uuid)
    and (sqlc.arg(whole)::boolean or u.path <@ sqlc.arg(paths)::text[]::ltree[] or d.member = any(sqlc.arg(members)::uuid[]))
order by d.requested desc;

-- name: ResolveDeletion :execrows
update deletions set status = $3, handled = now(), handler = $4, note = $5
where organization = $1 and id = $2 and status = 'pending';
