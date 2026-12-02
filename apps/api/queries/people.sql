-- name: Person :one
select email, name, namespace, active from people where email = $1;
