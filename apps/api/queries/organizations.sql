-- name: CreateOrganization :one
insert into organizations (name, external_id) values ($1, $2)
on conflict (external_id) do nothing
returning id, name, external_id, active;

-- name: Organization :one
select id, name, external_id, active from organizations where id = $1;

-- name: OrganizationByExternalID :one
select id, name, external_id, active from organizations where external_id = $1;

-- name: UpdateOrganization :one
update organizations
set name = coalesce(sqlc.narg(name), name), active = coalesce(sqlc.narg(active), active)
where id = sqlc.arg(id)
returning id, name, external_id, active;

-- name: Organizations :many
select o.id, o.name, o.external_id, o.active,
    (select count(*) from members m where m.organization = o.id and m.status = 'active') as members,
    l.started as seen
from organizations o
left join turns l on l.organization = o.id and (l.session, l.number) = (
    select t.session, t.number from turns t where t.organization = o.id order by t.started desc limit 1
)
order by o.name, o.id;

-- name: Admissions :many
select o.id, o.name, o.external_id, o.active, m.id as member
from members m
join organizations o on o.id = m.organization
where m.email = $1 and m.status = 'active' and o.active
order by o.name, o.id;

-- name: OrganizationMembers :many
select id from members where organization = $1;

-- name: EraseLinks :execrows
delete from links where organization = $1;

-- name: EraseDevices :execrows
delete from devices where organization = sqlc.arg(organization)::uuid;

-- name: EraseSessions :execrows
delete from sessions where organization = $1;

-- name: EraseSessionEvents :execrows
delete from session_events where organization = $1;

-- name: EraseShares :execrows
delete from shares where organization = $1;

-- name: EraseDeletions :execrows
delete from deletions where organization = $1;

-- name: EraseSilences :execrows
delete from silences where organization = $1;

-- name: EraseTokens :many
delete from tokens where organization = $1 returning hash;

-- name: EraseKeys :many
delete from keys where organization = sqlc.arg(organization)::uuid returning hash;

-- name: EraseBindings :execrows
delete from bindings where organization = $1;

-- name: EraseSettings :execrows
delete from settings where organization = $1;

-- name: EraseRoles :execrows
delete from roles where organization = $1;

-- name: EraseReattributions :execrows
delete from reattributions where organization = $1;

-- name: EraseRules :execrows
delete from rules where organization = $1;

-- name: EraseProjects :execrows
delete from projects where organization = $1;

-- name: EraseMemberships :execrows
delete from memberships where organization = $1;

-- name: EraseGroups :execrows
delete from groups where organization = $1;

-- name: EraseMembers :execrows
delete from members where organization = $1;

-- name: EraseExclusions :execrows
delete from exclusions where organization = sqlc.arg(organization)::uuid;

-- name: EraseUnits :execrows
delete from units where organization = $1;

-- name: RetireOrganization :exec
update organizations set active = false, external_id = null where id = $1;
