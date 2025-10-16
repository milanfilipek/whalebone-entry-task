package main

import (
    "database/sql"
    "errors"
)

var (
    ErrInvalidDeviceType = errors.New("invalid device_type")
    ErrInvalidOSType = errors.New("invalid os_type")
)

var validDeviceTypes = map[string]bool{"pc": true, "laptop": true, "mobil": true}
var validOSTypes = map[string]bool{"win": true, "lin": true, "macOS": true, "iOS": true, "android": true}

type Store struct {
    db *sql.DB
}

func NewStore(db *sql.DB) *Store {
    return &Store{db: db}
}

func (s *Store) CreateOwnerIfNotExists(first, last string) (int, error) {
    var id int
    err := s.db.QueryRow("SELECT id FROM owners WHERE first_name=$1 AND last_name=$2", first, last).Scan(&id)
    if err == sql.ErrNoRows {
        err = s.db.QueryRow("INSERT INTO owners(first_name, last_name) VALUES($1,$2) RETURNING id", first, last).Scan(&id)

        if err != nil {
            return 0, err
        }

        return id, nil
    } else if err != nil {
        return 0, err
    }

    return id, nil
}


func (s *Store) CreateDevice(p CreateDevicePayload) (Device, error) {
    if !validDeviceTypes[p.DeviceType] {
        return Device{}, ErrInvalidDeviceType
    }

    if !validOSTypes[p.OSType] {
        return Device{}, ErrInvalidOSType
    }

    ownerID, err := s.CreateOwnerIfNotExists(p.Owner.FirstName, p.Owner.LastName)
    if err != nil {
        return Device{}, err
    }

    var id int
    var createdAt string

    err = s.db.QueryRow(
    `INSERT INTO devices (hostname, device_type, os_type, owner_id) VALUES ($1,$2,$3,$4) RETURNING id, created_at`,
    p.Hostname, p.DeviceType, p.OSType, ownerID,
    ).Scan(&id, &createdAt)
    if err != nil {
        return Device{}, err
    }

    owner := Owner{ID: ownerID, FirstName: p.Owner.FirstName, LastName: p.Owner.LastName}
    d := Device{ID: id, Hostname: p.Hostname, DeviceType: p.DeviceType, OSType: p.OSType, Owner: owner}
    return d, nil
}


func (s *Store) ListDevices() ([]Device, error) {
    rows, err := s.db.Query(`
        SELECT d.id, d.hostname, d.device_type, d.os_type, d.created_at, o.id, o.first_name, o.last_name
        FROM devices d
        JOIN owners o ON o.id = d.owner_id
        ORDER BY d.id
    `)
    if err != nil {
        return nil, err
    }
    defer rows.Close()


    var out []Device
    for rows.Next() {
        var (
            d Device
            o Owner
        )
        if err := rows.Scan(&d.ID, &d.Hostname, &d.DeviceType, &d.OSType, &d.CreatedAt, &o.ID, &o.FirstName, &o.LastName); err != nil {
            return nil, err
        }

        d.Owner = o
        out = append(out, d)
    }

    return out, nil
}

func (s *Store) ListDeviceById(id string) (*Device, error) {
    query := `
        SELECT d.id, d.hostname, d.device_type, d.os_type,
               o.id, o.first_name, o.last_name
        FROM devices d
        JOIN owners o ON o.id = d.owner_id
        WHERE d.id = $1
    `
    row := s.db.QueryRow(query, id)

    var device Device
    var owner Owner

    err := row.Scan(
        &device.ID, &device.Hostname, &device.DeviceType, &device.OSType,
        &owner.ID, &owner.FirstName, &owner.LastName,
    )
    if err != nil {
        return nil, err
    }

    device.Owner = owner
    return &device, nil
}