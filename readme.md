## how to run

Before triggering the server make sure you have docker and docker-compose installed. Add the next env variables to your
system

```
POSTGRES_USER=postgres
POSTGRES_PASSWORD=
POSTGRES_DB=postgres
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
```

Execute docker postgres with docker-compose up

```
docker-compose up db
```

Make sure the migration is executed manually for now, it will create the events table and add an index for it.
Automatic migration is not supported for now and can be added later.

Then execute ``go run main.go`` this will start the server running on port 8080.


### API

CREATE an event
```

curl -X POST http://localhost:8080/events -d '{
  "title": "event_test",
  "description": "my test event",
  "start_time": "2025-01-01T00:00:00Z",
  "end_time": "2025-01-02T00:00:00Z"
}'

```

List events

```
curl http://localhost:8080/events
```

GetEvent by id  
```
curl http://localhost:8080/events/<uuid>
```