# Start DB

docker run -e POSTGRES_PASSWORD=password -p 5432:5432 --name employee-db --rm -d postgres

# List containers

docker ps

# Stop DB

docker stop employee-db

# SQL shell

docker exec -it employee-db psql -U postgres

Username: postgres
Password: password
DB: postgres
Port: 5432
Host 127.0.0.1

# migration commands

create migration: goose create create_employee_table sql
up: goose postgres "user=postgres password=password dbname=postgres sslmode=disable" up
down:goose postgres "user=postgres password=password dbname=postgres sslmode=disable" down
status :goose postgres "user=postgres password=password dbname=postgres sslmode=disable" status
