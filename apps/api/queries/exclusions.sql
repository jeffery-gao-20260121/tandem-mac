-- name: Exclusions :many
select x.id, x.organization, o.name as organization_name, x.selector, x.created
from exclusions x
left join organizations o on o.id = x.organization
order by x.created desc, x.id desc;

-- name: ApplicableExclusions :many
select selector from exclusions
where organization is null or organization = sqlc.arg(organization)::uuid;

-- name: CreateExclusion :one
insert into exclusions (organization, selector) values (sqlc.narg(organization)::uuid, sqlc.arg(selector)::jsonb)
returning id, created;

-- name: DeleteExclusion :one
delete from exclusions where id = $1
returning organization, selector;
