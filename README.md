# Whalebone entry task

## Start with Docker Compose

Requirements: Docker & docker-compose.

1. Go to app folder and run ```go mod download``` to get dependencies.
2. Build and start services:
```bash docker-compose up --build```
3. Service will be available on http://localhost:8080.

## API Endpoints
### POST /devices

Request JSON example:
```
{
  "hostname": "work-laptop-1",
  "device_type": "laptop",
  "os_type": "win",
  "owner": {
    "first_name": "Alice",
    "last_name": "Novak"
  }
}
```

Valid `device_type` values: pc, laptop, mobil. 

Valid `os_type` values: win, lin, macOS, iOS, android.

Response: `201 Created` with created object.

### GET /devices

Returns JSON array of devices with owner information.

### GET /devices/:id

Returns JSON object of device with information about the owner. ID is specified in the URL path.


## Notes

- Owner rows are created automatically if not present (matching is done by first+last name).
- Hostname is unique.
- Simple validation is implemented. Validation can be possibly extended with more detailed checks.

## What could have been done better?

- More detailed validation (e.g. regex for hostname).
- More tests (e.g. integration tests).
- More advanced error handling and logging.
- Use of environment variables for configuration (e.g. DB connection string).
- Migrations for DB schema changes.
- Hashed IDs for better security.

## Task feedback
- Time taken: ~2.25 hours.
- I enjoyed the task, it was a good mix of API design, database interaction, and validation.
- It was my first time using Go lang for a web service, so I learned a lot about its ecosystem and best practices, but I do still think there are many things probably that could be improved.
- I found the task description clear and straightforward, which helped me focus on implementation.
- Overall, the task was quite easy to do.