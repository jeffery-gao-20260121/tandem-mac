-- name: Projects :many
select sqlc.embed(p), u.path,
    (select count(*) from rules r where r.organization = p.organization and r.project = p.id) as rules
from projects p
left join units u on u.id = p.unit
where p.organization = sqlc.arg(organization)::uuid
    and (sqlc.arg(whole)::boolean or u.path <@ sqlc.arg(paths)::text[]::ltree[] or p.id = any(sqlc.arg(projects)::bigint[]))
    and (sqlc.narg(unit)::bigint is null or p.unit = sqlc.narg(unit)::bigint)
    and (sqlc.narg(archived)::boolean is null or (p.archived is not null) = sqlc.narg(archived)::boolean)
order by p.archived is not null, p.slug;

-- name: Project :one
select sqlc.embed(p), u.path
from projects p
left join units u on u.id = p.unit
where p.organization = $1 and p.slug = $2;

-- name: CreateProject :one
insert into projects (organization, slug, name, kind, unit, budget) values ($1, $2, $3, $4, $5, $6) returning id;

-- name: UpdateProject :exec
update projects set name = $3, kind = $4, unit = $5, budget = $6, archived = $7 where organization = $1 and id = $2;

-- name: Rules :many
select id, project, priority, selector
from rules
where organization = sqlc.arg(organization)::uuid and (sqlc.narg(project)::bigint is null or project = sqlc.narg(project)::bigint)
order by project, priority, id;

-- name: ClearRules :execrows
delete from rules where organization = $1 and project = $2;

-- name: AddRules :exec
insert into rules (organization, project, priority, selector)
select sqlc.arg(organization)::uuid, sqlc.arg(project)::bigint, unnest(sqlc.arg(priorities)::integer[]), unnest(sqlc.arg(selectors)::text[])::jsonb;

-- name: Spent :many
with x as (
    select unnest(sqlc.arg(projects)::bigint[]) as project,
        unnest(sqlc.arg(sinces)::timestamptz[]) as since,
        unnest(sqlc.arg(untils)::timestamptz[]) as until
)
select x.project::bigint as project, coalesce(sum(u.cost), 0)::float8 as cost
from x
join turns t on t.organization = sqlc.arg(organization)::uuid and t.project = x.project and t.started >= x.since and t.started < x.until
join usage u on u.organization = t.organization and u.session = t.session and u.turn = t.number
group by x.project;
