-- name: Units :many
select id, parent, slug, name, kind, path from units where organization = $1 order by path;

-- name: UnitCounts :many
select u.id,
    (select count(*) from members m where m.organization = u.organization and m.unit = u.id and m.status = 'active') as members,
    (select count(*) from bindings b where b.organization = u.organization and b.scope_type = 'unit' and b.scope_id = u.id) as bindings
from units u
where u.organization = $1;

-- name: CreateUnit :one
insert into units (id, organization, parent, slug, name, kind, path)
overriding system value
select n.id, sqlc.arg(organization)::uuid, sqlc.narg(parent)::bigint, sqlc.arg(slug)::text, sqlc.arg(name)::text, sqlc.arg(kind)::text,
    coalesce((select p.path from units p where p.organization = sqlc.arg(organization)::uuid and p.id = sqlc.narg(parent)::bigint), ''::ltree)
        || n.id::text
from (select nextval(pg_get_serial_sequence('units', 'id')) as id) as n
returning id;

-- name: UpdateUnit :exec
update units set parent = $3, slug = $4, name = $5, kind = $6 where organization = $1 and id = $2;

-- name: Reroot :execrows
update units
set path = sqlc.arg(target)::text::ltree || subpath(path, nlevel(sqlc.arg(source)::text::ltree) - 1)
where organization = sqlc.arg(organization)::uuid and path <@ sqlc.arg(source)::text::ltree;

-- name: Occupancy :one
select exists (select 1 from members m where m.organization = sqlc.arg(organization)::uuid and m.unit = sqlc.arg(id)::bigint) as members,
    exists (select 1 from units c where c.organization = sqlc.arg(organization)::uuid and c.parent = sqlc.arg(id)::bigint) as children;

-- name: DeleteUnit :execrows
delete from units where organization = $1 and id = $2;
