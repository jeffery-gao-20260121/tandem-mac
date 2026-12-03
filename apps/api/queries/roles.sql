-- name: Roles :many
select slug, name, description, base, permissions from roles where organization = $1 order by slug;

-- name: CreateRole :exec
insert into roles (organization, slug, name, description, base, permissions) values ($1, $2, $3, $4, $5, $6);

-- name: UpdateRole :execrows
update roles set name = $3, description = $4, permissions = $5 where organization = $1 and slug = $2;

-- name: DeleteRole :execrows
delete from roles where organization = $1 and slug = $2;
