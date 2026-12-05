-- name: ModelUsage :many
select u.model, count(*) as turns,
    count(*) filter (where u.cost is null and u.input + u.output + u.cache_read + u.cache_write_5m + u.cache_write_1h > 0) as unpriced,
    max(t.started)::timestamptz as seen
from usage u
join turns t on t.organization = u.organization and t.session = u.session and t.number = u.turn
group by u.model;

-- name: Costs :many
select u.organization, u.session, u.turn, u.model, u.input, u.output, u.cache_read, u.cache_write_5m, u.cache_write_1h, u.cost
from usage u
join turns t on t.organization = u.organization and t.session = u.session and t.number = u.turn
where t.started >= sqlc.arg(since)::timestamptz and t.started < sqlc.arg(until)::timestamptz;

-- name: UnpricedModels :many
select distinct model from usage where cost is null;

-- name: UnpricedUsage :many
select organization, session, turn, model, input, output, cache_read, cache_write_5m, cache_write_1h, cost
from usage
where cost is null and model = any(sqlc.arg(models)::text[])
limit sqlc.arg(size)::bigint;

-- name: SetCosts :execrows
update usage u
set cost = nullif(x.cost, -1)
from (
    select unnest(sqlc.arg(organizations)::uuid[]) as organization,
        unnest(sqlc.arg(sessions)::text[]) as session,
        unnest(sqlc.arg(turns)::integer[]) as turn,
        unnest(sqlc.arg(models)::text[]) as model,
        unnest(sqlc.arg(costs)::float8[]) as cost
) as x
where u.organization = x.organization and u.session = x.session and u.turn = x.turn and u.model = x.model;
