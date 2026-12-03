-- name: CreateCode :exec
insert into codes (hash, organization, email, expires) values ($1, $2, $3, $4);

-- name: Code :one
select c.organization, c.email, c.expires, c.used, u.path, (m.status = 'active' and o.active)::boolean as usable
from codes c
join members m on m.organization = c.organization and m.email = c.email
join organizations o on o.id = c.organization
left join units u on u.id = m.unit
where c.hash = $1
for update of c;

-- name: UseCode :exec
update codes set used = now() where hash = $1;

-- name: PurgeCodes :execrows
delete from codes where expires < sqlc.arg(before)::timestamptz;
