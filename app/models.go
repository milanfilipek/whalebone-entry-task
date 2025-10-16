package main

import "time"

type Owner struct {
    ID int `json:"id" db:"id"`
    FirstName string `json:"first_name" db:"first_name"`
    LastName string `json:"last_name" db:"last_name"`
}

type Device struct {
    ID int `json:"id" db:"id"`
    Hostname string `json:"hostname" db:"hostname"`
    DeviceType string `json:"device_type" db:"device_type"`
    OSType string `json:"os_type" db:"os_type"`
    Owner Owner `json:"owner"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type CreateDevicePayload struct {
    Hostname string `json:"hostname"`
    DeviceType string `json:"device_type"`
    OSType string `json:"os_type"`
    Owner struct {
        FirstName string `json:"first_name"`
        LastName string `json:"last_name"`
    } `json:"owner"`
}