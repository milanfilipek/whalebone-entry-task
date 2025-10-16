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

## Notes

- Owner rows are created automatically if not present (matching is done by first+last name).
- Hostname is unique.
- Simple validation is implemented. Validation can be possibly extended with more detailed checks.