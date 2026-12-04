-- name: Entitlements :many
select b.principal_type, b.role, b.scope_type, b.scope_id, u.path, p.slug as project, r.permissions as custom
from bindings b
left join units u on b.scope_type = 'unit' and u.id = b.scope_id
left join projects p on b.scope_type = 'project' and p.id = b.scope_id
left join roles r on r.organization = b.organization and r.slug = b.role
where b.organization = sqlc.arg(organization)::uuid
    and (b.principal_type = 'user' and b.principal_id = sqlc.arg(email)::text
        or b.principal_type = 'group' and b.principal_id in (
            select x."group"::text from memberships x where x.organization = sqlc.arg(organization)::uuid and x.email = sqlc.arg(email)::text
        ));

-- name: Bindings :many
select b.id, b.principal_type, b.principal_id, b.role, b.scope_type, b.scope_id,
    u.path,
    pu.path as owner,
    p.slug as project,
    coalesce(m.name, g.name) as name,
    g.slug as "group",
    (select count(*) from memberships x where x."group" = g.id) as size
from bindings b
left join units u on b.scope_type = 'unit' and u.id = b.scope_id
left join projects p on b.scope_type = 'project' and p.id = b.scope_id
left join units pu on pu.id = p.unit
left join members m on b.principal_type = 'user' and m.organization = b.organization and m.email = b.principal_id
left join groups g on b.principal_type = 'group' and g.id::text = b.principal_id
where b.organization = sqlc.arg(organization)::uuid
    and (sqlc.narg(id)::bigint is null or b.id = sqlc.narg(id)::bigint)
    and (sqlc.narg(principal_type)::text is null or b.principal_type = sqlc.narg(principal_type)::text and b.principal_id = sqlc.narg(principal_id)::text)
order by b.id;

-- name: CreateBinding :one
insert into bindings (organization, principal_type, principal_id, role, scope_type, scope_id)
values ($1, $2, $3, $4, $5, $6)
on conflict (organization, principal_type, principal_id, role, scope_type, scope_id) do nothing
returning id;

-- name: DeleteBinding :execrows
delete from bindings where organization = $1 and id = $2;

-- name: Unbind :one
delete from bindings
where organization = sqlc.arg(organization) and principal_type = sqlc.arg(principal_type) and principal_id = sqlc.arg(principal_id)
    and role = sqlc.arg(role) and scope_type = sqlc.arg(scope_type) and scope_id is not distinct from sqlc.narg(scope_id)::bigint
returning id;

-- name: DeleteScopeBindings :execrows
delete from bindings where organization = $1 and scope_type = $2 and scope_id = $3;

-- name: DeletePrincipalBindings :execrows
delete from bindings where organization = $1 and principal_type = $2 and principal_id = $3;

-- name: RoleUsage :many
select role, count(*) as bindings from bindings where organization = $1 group by role;

-- name: Administrators :many
select distinct m.email
from members m
join bindings b on b.organization = m.organization and b.role = sqlc.arg(role)::text and b.scope_type = 'organization'
where m.organization = sqlc.arg(organization)::uuid
    and (b.principal_type = 'user' and b.principal_id = m.email
        or b.principal_type = 'group' and b.principal_id in (
            select x."group"::text from memberships x where x.organization = m.organization and x.email = m.email
        ));
