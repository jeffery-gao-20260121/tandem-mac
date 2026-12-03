-- name: Prices :many
select model, effective, input, output, cache_read, cache_write_5m, cache_write_1h
from prices
order by model, effective desc;

-- name: Price :one
select model, effective, input, output, cache_read, cache_write_5m, cache_write_1h
from prices
where model = $1 and effective = $2;

-- name: SavePrice :exec
insert into prices (model, effective, input, output, cache_read, cache_write_5m, cache_write_1h)
values ($1, $2, $3, $4, $5, $6, $7)
on conflict (model, effective) do update
set input = excluded.input, output = excluded.output, cache_read = excluded.cache_read,
    cache_write_5m = excluded.cache_write_5m, cache_write_1h = excluded.cache_write_1h;

-- name: DeletePrice :execrows
delete from prices where model = $1 and effective = $2;

-- name: Unpriced :many
select u.model, count(*) as turns, max(t.started)::timestamptz as seen
from usage u
join turns t on t.organization = u.organization and t.session = u.session and t.number = u.turn
where u.cost is null and u.input + u.output + u.cache_read + u.cache_write_5m + u.cache_write_1h > 0
group by u.model
order by turns desc, u.model;

-- name: Recompute :execrows
update usage u
set cost = estimate(u.model, (t.started at time zone 'UTC')::date, u.input, u.output, u.cache_read, u.cache_write_5m, u.cache_write_1h)
from turns t
where t.organization = u.organization and t.session = u.session and t.number = u.turn
    and t.started >= sqlc.arg(since)::timestamptz and t.started < sqlc.arg(until)::timestamptz;
