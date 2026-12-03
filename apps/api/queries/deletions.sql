-- name: RequestDeletion :execrows
insert into deletions (organization, email) values ($1, $2)
on conflict (organization, email) where status = 'pending' do nothing;

-- name: Deletions :many
select d.id, d.email, m.name, m.unit, u.path, d.status, d.requested, d.handled, d.handler, d.note
from deletions d
join members m on m.organization = d.organization and m.email = d.email
left join units u on u.id = m.unit
where d.organization = sqlc.arg(organization)::uuid
    and (sqlc.narg(id)::uuid is null or d.id = sqlc.narg(id)::uuid)
    and (sqlc.narg(email)::text is null or d.email = sqlc.narg(email)::text)
    and (sqlc.arg(whole)::boolean or u.path <@ sqlc.arg(paths)::text[]::ltree[] or d.email = any(sqlc.arg(emails)::text[]))
order by d.requested desc;

-- name: ResolveDeletion :execrows
update deletions set status = $3, handled = now(), handler = $4, note = $5
where organization = $1 and id = $2 and status = 'pending';
