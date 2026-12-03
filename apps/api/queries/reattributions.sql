-- name: RequestReattribution :exec
insert into reattributions (organization) values ($1)
on conflict (organization) do update set requested = now();

-- name: Reattributions :many
select organization from reattributions order by requested;

-- name: ClaimReattribution :execrows
delete from reattributions where organization = $1;

-- name: Reattribute :execrows
update turns t
set project = x.project
from (
    select session, number, attribute(organization, labels, started) as project
    from turns
    where organization = sqlc.arg(organization)::uuid and labels <> '{}'::jsonb
) as x
where t.organization = sqlc.arg(organization)::uuid and t.session = x.session and t.number = x.number and t.project is distinct from x.project;
