-- name: Groups :many
select g.id, g.slug, g.name, g.source, g.external_id,
    (select count(*) from bindings b where b.organization = g.organization and b.principal_type = 'group' and b.principal_id = g.id::text) as bindings,
    count(*) over () as total
from groups g
where g.organization = sqlc.arg(organization)::uuid
    and (sqlc.narg(source)::text is null or g.source = sqlc.narg(source)::text)
    and (sqlc.narg(name)::text is null or lower(g.name) = lower(sqlc.narg(name)::text))
    and (sqlc.narg(external_id)::text is null or lower(g.external_id) = lower(sqlc.narg(external_id)::text))
order by g.name, g.slug
limit sqlc.narg(size)::bigint offset sqlc.arg(skip)::bigint;

-- name: Group :one
select id, slug, name, source, external_id
from groups
where organization = sqlc.arg(organization)::uuid
    and (sqlc.narg(id)::bigint is null or id = sqlc.narg(id)::bigint)
    and (sqlc.narg(slug)::text is null or slug = sqlc.narg(slug)::text);

-- name: Slugs :many
select slug from groups where organization = sqlc.arg(organization)::uuid and (slug = sqlc.arg(base)::text or slug like sqlc.arg(base)::text || '-%');

-- name: CreateGroup :one
insert into groups (organization, slug, name, source, external_id) values ($1, $2, $3, $4, $5) returning id;

-- name: UpdateGroup :exec
update groups set name = $3, external_id = $4 where organization = $1 and id = $2;

-- name: DeleteGroup :execrows
delete from groups where organization = $1 and id = $2;

-- name: Memberships :many
select x."group", x.email, x.source, m.name
from memberships x
join members m on m.organization = x.organization and m.email = x.email
where x.organization = sqlc.arg(organization)::uuid
    and (sqlc.narg(id)::bigint is null or x."group" = sqlc.narg(id)::bigint)
    and (sqlc.narg(source)::text is null or x.source = sqlc.narg(source)::text)
order by m.name, x.email;

-- name: AddMembership :execrows
insert into memberships (organization, "group", email, source) values ($1, $2, $3, $4)
on conflict ("group", email) do nothing;

-- name: RemoveMembership :execrows
delete from memberships where organization = $1 and "group" = $2 and email = $3 and source = $4;

-- name: PruneMemberships :execrows
delete from memberships
where organization = sqlc.arg(organization) and "group" = sqlc.arg(id) and source = sqlc.arg(source) and not (email = any(sqlc.arg(emails)::text[]));

-- name: ChangeGroupSources :execrows
update groups set source = sqlc.arg(target) where organization = sqlc.arg(organization) and source = sqlc.arg(current);

-- name: ChangeMembershipSources :execrows
update memberships set source = sqlc.arg(target) where organization = sqlc.arg(organization) and source = sqlc.arg(current);
